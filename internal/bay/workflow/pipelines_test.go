package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// repoRoot is the root of the repo, from this package.
const repoRoot = "../../.."

// run is one entry of a runs list of the page: a step or a workflow, by its Go name.
type run struct {
	Step     string `json:"step"`
	Workflow string `json:"workflow"`
}

// pageData is the JSON block of docs/pipelines.html, which draws the map of the commands, workflows and steps.
type pageData struct {
	Commands []struct {
		Name, File string
		Runs       []run
	}
	Workflows []struct {
		Name, Label, File string
		Command           bool
		Runs              []run
	}
	Steps []struct {
		Name, File string
		Mutating   bool
		Runs       []run
	}
}

// flows are the workflows of the package by Go name. A new workflow goes here and on the page.
func flows() map[string]func() workflow {
	return map[string]func() workflow{
		"BaysDock": BaysDock, "BaysRun": BaysRun, "BaysStart": BaysStart, "ContainersStop": ContainersStop,
		"BaysLink": BaysLink, "BaysReset": BaysReset, "BaysResetKeepVolumes": BaysResetKeepVolumes,
		"BaysUndock": BaysUndock, "BaysUndockReleased": BaysUndockReleased, "BaysPrune": BaysPrune,
		"BaysList": BaysList, "ContainersList": ContainersList, "WorktreePrepare": WorktreePrepare,
		"WorktreeBuild": WorktreeBuild, "NetworkUp": NetworkUp, "CargoCopy": CargoCopy,
		"ContainersRemove": ContainersRemove, "CargoDrop": CargoDrop, "NetworkDown": NetworkDown,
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

// stepName is the Go type name of a step, through a pointer if the workflow holds one.
func stepName(s pipeline.Step[bay.State]) string {
	return reflect.Indirect(reflect.ValueOf(s)).Type().Name()
}

// runsOf gives the steps of a list as the page writes them: a nested workflow by its Go name, a step by its type.
func runsOf(t *testing.T, steps []pipeline.Step[bay.State], names map[string]string) []run {
	t.Helper()
	runs := make([]run, 0, len(steps))
	for _, s := range steps {
		if w, ok := s.(workflow); ok {
			name, known := names[w.Name]
			if !known {
				t.Errorf("workflow %q is not in flows of pipelines_test.go", w.Name)
			}
			runs = append(runs, run{Workflow: name})
			continue
		}
		runs = append(runs, run{Step: stepName(s)})
	}
	return runs
}

// nested gives the workflows a step holds in its fields, as step.PruneRemoveCandidates holds BaysUndock.
func nested(s pipeline.Step[bay.State]) []pipeline.Step[bay.State] {
	v := reflect.Indirect(reflect.ValueOf(s))
	if v.Kind() != reflect.Struct {
		return nil
	}
	var out []pipeline.Step[bay.State]
	for i := range v.NumField() {
		if !v.Type().Field(i).IsExported() {
			continue
		}
		if w, ok := v.Field(i).Interface().(workflow); ok {
			out = append(out, w)
		}
	}
	return out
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
		label := flow().Name
		if other, ok := names[label]; ok {
			t.Errorf("%s and %s share the label %q", name, other, label)
		}
		names[label] = name
	}

	called := map[string]bool{}
	commands := map[string]bool{}
	for _, c := range data.Commands {
		once(t, commands, "command", c.Name)
		checkFile(t, "bay "+c.Name, c.File)
		for _, r := range c.Runs {
			if _, ok := flows()[r.Workflow]; !ok {
				t.Errorf("bay %s runs %q on the page, which is no workflow", c.Name, r.Workflow+r.Step)
			}
			called[r.Workflow] = true
		}
	}

	onPage := map[string]bool{}
	steps := map[string]pipeline.Step[bay.State]{}
	for _, w := range data.Workflows {
		once(t, onPage, "workflow", w.Name)
		checkFile(t, w.Name, w.File)
		flow, ok := flows()[w.Name]
		if !ok {
			t.Errorf("the page has workflow %s, which the code does not", w.Name)
			continue
		}
		if w.Command != called[w.Name] {
			t.Errorf("%s: command %v on the page, but a command of the page runs it: %v", w.Name, w.Command, called[w.Name])
		}
		got := flow()
		if got.Name != w.Label {
			t.Errorf("%s: label %q on the page, %q in the code", w.Name, w.Label, got.Name)
		}
		if want := runsOf(t, got.Steps, names); !slices.Equal(w.Runs, want) {
			t.Errorf("%s runs\n  on the page: %v\n  in the code: %v", w.Name, w.Runs, want)
		}
		for _, s := range got.Steps {
			if _, ok := s.(workflow); !ok {
				steps[stepName(s)] = s
			}
		}
	}
	for name := range flows() {
		if !onPage[name] {
			t.Errorf("workflow %s is not on the page", name)
		}
	}

	seen := map[string]bool{}
	for _, p := range data.Steps {
		once(t, seen, "step", p.Name)
		checkFile(t, p.Name, p.File)
		s, ok := steps[p.Name]
		if !ok {
			t.Errorf("the page has step %s, which no workflow runs", p.Name)
			continue
		}
		_, mutating := s.(pipeline.Mutating[bay.State])
		if p.Mutating != mutating {
			t.Errorf("%s: mutating %v on the page, %v in the code", p.Name, p.Mutating, mutating)
		}
		if want := runsOf(t, nested(s), names); !slices.Equal(p.Runs, want) {
			t.Errorf("%s runs\n  on the page: %v\n  in the code: %v", p.Name, p.Runs, want)
		}
	}
	for name := range steps {
		if !seen[name] {
			t.Errorf("step %s is not on the page", name)
		}
	}
}
