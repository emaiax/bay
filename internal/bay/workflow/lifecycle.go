package workflow

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/step"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

type workflow = pipeline.Pipeline[bay.State]

// WorktreePrepare decides what bay dock makes: the target, the modes, the ref, the dock, then the stack.
func WorktreePrepare() workflow {
	return workflow{Name: "worktree prepare", Steps: []pipeline.Step[bay.State]{
		step.WorktreeFindTarget{}, step.WorktreeCheckBranch{}, step.WorktreeFetchOrigin{}, step.CargoResolveModes{},
		step.CargoResolveSources{}, step.WorktreePickRef{}, step.WorktreeCheckRef{}, step.CargoCheckSharedVolumes{}, step.CargoCheckSharedServices{},
		step.StackPickDock{}, step.StackBuild{},
	}}
}

// WorktreeBuild makes the worktree, runs the before commands, and brings its files and its override.
func WorktreeBuild() workflow {
	return workflow{Name: "worktree build", Steps: []pipeline.Step[bay.State]{
		step.WorktreeCreate{}, step.CargoRunBefore{}, step.CargoBringFiles{}, step.CargoRewriteFiles{},
		step.WorktreeWriteOverride{}, step.WorktreeCheckOverride{},
	}}
}

// NetworkUp makes the network, and puts the services in mode share on it, of main or of the dock each comes from.
func NetworkUp() workflow {
	return workflow{Name: "network up", Steps: []pipeline.Step[bay.State]{
		step.NetworkCreate{}, step.CargoConnectServices{},
	}}
}

// CargoCopy copies the volumes in mode copy, then runs the after commands.
func CargoCopy() workflow {
	return workflow{Name: "cargo copy", Steps: []pipeline.Step[bay.State]{step.CargoCopyVolumes{}, step.CargoRunAfter{}}}
}

// BaysDock is bay dock.
func BaysDock() workflow {
	return workflow{Name: "bays dock", Steps: []pipeline.Step[bay.State]{
		WorktreePrepare(), WorktreeBuild(), NetworkUp(), CargoCopy(),
	}, Around: exported}
}

// exported runs bay dock or bay reset under BaysCleanupHint. Under --dry-run the ref goes to a temporary directory,
// which Compose reads.
func exported(ctx context.Context, st *bay.State, run func() error) error {
	return BaysCleanupHint(ctx, st, func() error {
		if !st.DryRun {
			return run()
		}
		dir, err := os.MkdirTemp("", "bay-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir) //nolint:errcheck // a temporary directory the system cleans anyway
		st.Export = dir
		return run()
	})
}

// BaysRun is bay dock, then the containers.
func BaysRun() workflow {
	return workflow{Name: "bays run", Steps: []pipeline.Step[bay.State]{BaysDock(), step.ContainersStart{}},
		Around: BaysCleanupHint}
}

// BaysStart checks the volumes of main in mode share and the services in mode share, connects those services and
// starts the containers of the checkout.
func BaysStart() workflow {
	return workflow{Name: "bays start", Steps: []pipeline.Step[bay.State]{
		step.CargoCheckSharedVolumes{}, step.CargoCheckSharedServices{}, NetworkUp(), step.ContainersStart{},
	}}
}

// ContainersStop stops the containers of the checkout and keeps them.
func ContainersStop() workflow {
	return workflow{Name: "containers stop", Steps: []pipeline.Step[bay.State]{step.ContainersStop{}}}
}

// BaysLink connects the containers in mode share, of main or of the dock each comes from, to the network of a
// worktree.
func BaysLink() workflow {
	return workflow{Name: "bays link", Steps: []pipeline.Step[bay.State]{
		step.NetworkCheckLinkable{}, step.CargoCheckSharedServices{}, NetworkUp(),
	}}
}

// hint and releasedHint are the lines BaysCleanupHint adds.
const (
	hint         = "The worktree stays for diagnosis. Clean up with:"
	releasedHint = "The stack is gone and the checkout stays. Make the stack again with:"
)

// BaysCleanupHint runs bay dock, bay run or bay reset. Once the worktree exists, an error gets the command that removes
// it, once, and keeps its type: bay keeps a failed worktree for diagnosis. A bay reset that failed after it removed the
// state file gets the bay dock that makes the stack again instead, since bay no longer sees the worktree.
func BaysCleanupHint(ctx context.Context, st *bay.State, run func() error) error {
	err := run()
	if err == nil || errors.Is(err, context.Canceled) || strings.Contains(err.Error(), hint) {
		return err
	}
	var message string
	switch {
	case kept(ctx, st):
		rm := "bay undock " + st.Branch + " --worktree --force"
		if st.Adopt {
			rm = "bay undock " + st.Branch
		}
		message = err.Error() + "\n" + hint + " " + rm
	case st.Reset != nil && st.Released:
		message = err.Error() + "\n" + releasedHint + " bay dock " + st.Branch
		// bay dock adopts a checkout by the branch it has checked out.
		if _, detached := worktree.NewGit(st.Reset.Path).Run(ctx, "symbolic-ref", "-q", "HEAD"); detached != nil {
			message = err.Error() + "\n" + releasedHint + " git switch <branch> in " + st.Reset.Path +
				", then bay dock <branch>"
		}
	default:
		return err
	}
	if _, ok := errors.AsType[config.Error](err); ok {
		return config.Error{Message: message}
	}
	return bay.Error{Message: message}
}

// kept says whether the worktree exists, and for an adopted one, whether bay wrote its state file.
func kept(ctx context.Context, st *bay.State) bool {
	path := st.Stack.Path()
	if st.Stack.Workspace == nil || path == "" {
		return false
	}
	if _, err := os.Stat(path); err != nil {
		return false
	}
	// bay reset keeps the worktree until it removed the state file.
	if !st.Adopt || st.Reset != nil && !st.Released {
		return st.Reset == nil
	}
	state, err := worktree.StateOf(ctx, path)
	if err != nil {
		return false
	}
	data, err := state.Read()
	return err == nil && data != nil
}
