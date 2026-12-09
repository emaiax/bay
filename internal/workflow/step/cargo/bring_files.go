package cargo

import (
	"cmp"
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// BringFiles links (share) or copies (copy) each entry of files from main into the worktree, and a pair from its
// source. RewriteFiles writes the dotenv files.
var BringFiles = run.WorkflowStep{
	Label: "cargo bring files",
	Run:   runBringFiles,
	Plan:  planBringFiles,
}

var past = map[string]string{"skip": "skipped", "keep": "kept", "share": "linked", "copy": "copied"}

// runBringFiles lists each file under the step, tagged with what it got: [linked] or [copied] from main, [kept], or [skipped] with
// the reason. A copied pair that reads its source from the worktree says so.
func runBringFiles(ctx context.Context, state *run.State) error {
	defer state.Hangar.ForgetCompose()
	var lines []string
	fromMain := false
	hashes := map[string]string{}
	files, err := state.Cargo.Files(ctx)
	for _, file := range files {
		line := "[" + past[file.Verb] + "] " + file.Label()
		if file.Reason == "" {
			var hash string
			if hash, err = state.Cargo.Bring(file); err != nil {
				break
			}
			if hash != "" {
				hashes[file.Name] = hash
			}
			if state.Cargo.FromDock(file) {
				line += " from the worktree"
			} else if file.Verb != "keep" {
				fromMain = true
			}
		} else if file.Verb != "keep" {
			line += ": " + file.Reason
		}
		lines = append(lines, line)
	}
	if len(lines) > 0 {
		// The summary says where the files came from, by the branch of the main worktree, when one came from there.
		summary := ""
		if fromMain {
			branch := "main"
			if main, err := state.Hangar.Repo.MainDock(ctx); err == nil {
				branch = cmp.Or(main.Branch, main.DetachedAt(), branch)
			}
			summary = "from " + run.Name(branch) + " to dock " + run.Name(state.Cargo.Dock.Name())
		}
		state.Console.List(state.Label, summary, "", lines)
	}
	// The copies placed before a failure keep their hash too.
	brought, recordErr := state.Cargo.RecordBrought(ctx, hashes, state.Worktree.Reset)
	if brought != nil {
		state.Cargo.Dock.Brought = brought
	}
	if err == nil {
		err = recordErr
	}
	return err
}

func planBringFiles(ctx context.Context, state *run.State) error {
	files, err := state.Cargo.Files(ctx)
	if err != nil {
		return err
	}
	copies := 0
	for _, file := range files {
		reason := file.Reason
		if reason != "" {
			reason = ": " + reason
		} else if file.Verb == "copy" {
			copies++
		}
		state.Console.Plan("would " + file.Verb + " " + file.Label() + reason)
	}
	if copies > 0 {
		state.Console.Plan("would record the hash of " + run.Plain(run.Counted(copies, "copied file")) + " in the state file")
	}
	return err
}
