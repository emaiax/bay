package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/pipeline"
)

// repoRoot is the root of the repo, from this package.
const repoRoot = "../.."

// pageRun is one entry of a runs list of the page: a step or a workflow, by its Go name.
type pageRun struct {
	Step     string `json:"step"`
	Workflow string `json:"workflow"`
}

// pageData is the JSON block of docs/pipelines.html, which draws the map of the commands, workflows and steps.
type pageData struct {
	Commands []struct {
		Name, File string
		Runs       []pageRun
	}
	Workflows []struct {
		Name, Label, File string
		Command           bool
		Runs              []pageRun
	}
	Steps []struct {
		Name, File string
		Mutating   bool
		Runs       []pageRun
	}
}

// flows are the workflows of the package by Go name. A new workflow goes here and on the page.
func flows() map[string]run.Workflow {
	return map[string]run.Workflow{
		"DockCreate": DockCreate, "DockRun": DockRun, "DockStart": DockStart, "ContainerStop": ContainerStop, "ContainerUp": ContainerUp,
		"DockLink": DockLink, "DockReset": DockReset, "DockResetKeepVolumes": DockResetKeepVolumes,
		"DockRemove": DockRemove, "DockRemoveReleased": DockRemoveReleased, "DockPrune": DockPrune,
		"DockList": DockList, "ContainerList": ContainerList, "WorktreePrepare": WorktreePrepare,
		"WorktreeBuild": WorktreeBuild, "NetworkUp": NetworkUp, "CargoCopy": CargoCopy,
		"ContainerRemove": ContainerRemove, "CargoDrop": CargoDrop, "NetworkDown": NetworkDown,
		"WorktreeRemove": WorktreeRemove,
	}
}

func readPage(t *testing.T) pageData {
	t.Helper()
	html, err := os.ReadFile(filepath.Join(repoRoot, "docs/pipelines.html"))
	if err != nil {
		t.Fatal(err)
	}
	_, block, ok := strings.Cut(string(html), `<script type="application/json" id="pipelines">`)
	block, _, closed := strings.Cut(block, "</script>")
	if !ok || !closed {
		t.Fatal(`docs/pipelines.html has no <script type="application/json" id="pipelines"> block`)
	}
	var data pageData
	if err := json.Unmarshal([]byte(block), &data); err != nil {
		t.Fatalf("the JSON block of docs/pipelines.html: %v", err)
	}
	return data
}

// stepName is the name of the variable of a step, from its label
func stepName(workflowStep pipeline.Step[run.State]) string {
	if cfg, ok := workflowStep.(pipeline.StepConfig[run.State]); ok {
		return qualified(cfg.Label)
	}
	return ""
}

// qualified is the package and the variable of a StepConfig from its label: "cargo confirm drop" gives
// cargo.ConfirmDrop
func qualified(label string) string {
	pkg, rest, _ := strings.Cut(label, " ")
	var builder strings.Builder
	builder.WriteString(pkg + ".")
	for _, word := range strings.Fields(rest) {
		builder.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}
	return builder.String()
}

// isMutating says whether a step changes something, as Done: counts it
func isMutating(workflowStep pipeline.Step[run.State]) bool {
	cfg, ok := workflowStep.(pipeline.StepConfig[run.State])
	return ok && cfg.Mutating()
}

// runsOf gives the steps of a list as the page writes them: a nested workflow by its Go name, a step by its type.
func runsOf(t *testing.T, steps []pipeline.Step[run.State], names map[string]string) []pageRun {
	t.Helper()
	runs := make([]pageRun, 0, len(steps))
	for _, workflowStep := range steps {
		if nested, ok := workflowStep.(run.Workflow); ok {
			name, known := names[nested.Name]
			if !known {
				t.Errorf("workflow %q is not in flows of pipelines_test.go", nested.Name)
			}
			runs = append(runs, pageRun{Workflow: name})
			continue
		}
		runs = append(runs, pageRun{Step: stepName(workflowStep)})
	}
	return runs
}

// nested gives the workflows a step runs inside it, as dock.RemovePrunable runs DockRemove
func nested(workflowStep pipeline.Step[run.State]) []pipeline.Step[run.State] {
	if cfg, ok := workflowStep.(pipeline.StepConfig[run.State]); ok {
		return cfg.Runs
	}
	return nil
}

// checkFile fails when a path the page names does not exist.
func checkFile(t *testing.T, owner, path string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(repoRoot, path)); err != nil {
		t.Errorf("%s: file %s on the page does not exist", owner, path)
	}
}

// once fails when the page has a name twice: the page draws both boxes but selects only the last.
func once(t *testing.T, seen map[string]bool, kind, name string) {
	t.Helper()
	if seen[name] {
		t.Errorf("the page has %s %s twice", kind, name)
	}
	seen[name] = true
}

// TestPipelinesPage checks the map of docs/pipelines.html against the code: every workflow, the order of what it
// runs, whether a command calls it, and for every step whether it changes something and what workflow it runs. It
// cannot see which workflow each command of internal/cli calls, only that the page names a real one. A change to a
// workflow or a step fails here until the page follows it.
func TestPipelinesPage(t *testing.T) {
	data := readPage(t)
	names := map[string]string{}
	for name, flow := range flows() {
		label := flow.Name
		if other, ok := names[label]; ok {
			t.Errorf("%s and %s share the label %q", name, other, label)
		}
		names[label] = name
	}

	called := map[string]bool{}
	commands := map[string]bool{}
	for _, command := range data.Commands {
		once(t, commands, "command", command.Name)
		checkFile(t, "bay "+command.Name, command.File)
		for _, entry := range command.Runs {
			if _, ok := flows()[entry.Workflow]; !ok {
				t.Errorf("bay %s runs %q on the page, which is no workflow", command.Name, entry.Workflow+entry.Step)
			}
			called[entry.Workflow] = true
		}
	}

	onPage := map[string]bool{}
	steps := map[string]pipeline.Step[run.State]{}
	for _, workflowEntry := range data.Workflows {
		once(t, onPage, "workflow", workflowEntry.Name)
		checkFile(t, workflowEntry.Name, workflowEntry.File)
		flow, ok := flows()[workflowEntry.Name]
		if !ok {
			t.Errorf("the page has workflow %s, which the code does not", workflowEntry.Name)
			continue
		}
		if workflowEntry.Command != called[workflowEntry.Name] {
			t.Errorf("%s: command %v on the page, but a command of the page runs it: %v", workflowEntry.Name, workflowEntry.Command, called[workflowEntry.Name])
		}
		got := flow
		if got.Name != workflowEntry.Label {
			t.Errorf("%s: label %q on the page, %q in the code", workflowEntry.Name, workflowEntry.Label, got.Name)
		}
		if want := runsOf(t, got.Steps, names); !slices.Equal(workflowEntry.Runs, want) {
			t.Errorf("%s runs\n  on the page: %v\n  in the code: %v", workflowEntry.Name, workflowEntry.Runs, want)
		}
		for _, workflowStep := range got.Steps {
			if _, ok := workflowStep.(run.Workflow); !ok {
				steps[stepName(workflowStep)] = workflowStep
			}
		}
	}
	for name := range flows() {
		if !onPage[name] {
			t.Errorf("workflow %s is not on the page", name)
		}
	}

	seen := map[string]bool{}
	for _, stepEntry := range data.Steps {
		once(t, seen, "step", stepEntry.Name)
		checkFile(t, stepEntry.Name, stepEntry.File)
		workflowStep, ok := steps[stepEntry.Name]
		if !ok {
			t.Errorf("the page has step %s, which no workflow runs", stepEntry.Name)
			continue
		}
		if cfg, ok := workflowStep.(pipeline.StepConfig[run.State]); ok {
			if err := cfg.Check(); err != nil {
				t.Errorf("%s: %v", stepEntry.Name, err)
			}
		}
		if mutating := isMutating(workflowStep); stepEntry.Mutating != mutating {
			t.Errorf("%s: mutating %v on the page, %v in the code", stepEntry.Name, stepEntry.Mutating, mutating)
		}
		if want := runsOf(t, nested(workflowStep), names); !slices.Equal(stepEntry.Runs, want) {
			t.Errorf("%s runs\n  on the page: %v\n  in the code: %v", stepEntry.Name, stepEntry.Runs, want)
		}
	}
	for name := range steps {
		if !seen[name] {
			t.Errorf("step %s is not on the page", name)
		}
	}
}
