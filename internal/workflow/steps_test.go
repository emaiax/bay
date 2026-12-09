package workflow

import (
	"strings"
	"testing"
	"unicode"

	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/cargo"
	"github.com/emaiax/bay/internal/workflow/step/container"
	"github.com/emaiax/bay/internal/workflow/step/dock"
	"github.com/emaiax/bay/internal/workflow/step/network"
	"github.com/emaiax/bay/internal/workflow/step/worktree"
)

// steps names every step by its package and its variable: the label of each is both, as words, so cargo.ConfirmDrop
// logs as cargo confirm drop
var steps = map[string]run.WorkflowStep{
	"cargo.BringFiles":           cargo.BringFiles,
	"cargo.CheckSharedVolumes":   cargo.CheckSharedVolumes,
	"cargo.CheckStoppedServices": cargo.CheckStoppedServices,
	"cargo.ConfirmDrop":          cargo.ConfirmDrop,
	"cargo.ConnectServices":      cargo.ConnectServices,
	"cargo.CopyVolumes":          cargo.CopyVolumes,
	"cargo.DropFiles":            cargo.DropFiles,
	"cargo.DropVolumes":          cargo.DropVolumes,
	"cargo.KeepModes":            cargo.KeepModes,
	"cargo.ResolveModes":         cargo.ResolveModes,
	"cargo.ResolveSources":       cargo.ResolveSources,
	"cargo.RewriteFiles":         cargo.RewriteFiles,
	"cargo.RunAfter":             cargo.RunAfter,
	"cargo.RunAfterUndock":       cargo.RunAfterUndock,
	"cargo.RunBefore":            cargo.RunBefore,
	"cargo.RunBeforeUndock":      cargo.RunBeforeUndock,
	"cargo.StartServices":        cargo.StartServices,
	"container.ReadStates":       container.ReadStates,
	"container.Remove":           container.Remove,
	"container.Start":            container.Start,
	"container.Stop":             container.Stop,
	"dock.Build":                 dock.Build,
	"dock.CheckOverride":         dock.CheckOverride,
	"dock.PickSlot":              dock.PickSlot,
	"dock.Read":                  dock.Read,
	"dock.FindPrunable":          dock.FindPrunable,
	"dock.ListPrunable":          dock.ListPrunable,
	"dock.Release":               dock.Release,
	"dock.RemovePrunable":        dock.RemovePrunable(run.Workflow{}),
	"dock.WarnBroken":            dock.WarnBroken,
	"dock.WarnOrphans":           dock.WarnOrphans,
	"dock.WriteState":            dock.WriteState,
	"dock.WriteOverride":         dock.WriteOverride,
	"network.CheckLinkable":      network.CheckLinkable,
	"network.Create":             network.Create,
	"network.DisconnectMissing":  network.DisconnectMissing,
	"network.ReconnectDocks":     network.ReconnectDocks,
	"network.Remove":             network.Remove,
	"worktree.CheckBranch":       worktree.CheckBranch,
	"worktree.CheckConsumers":    worktree.CheckConsumers,
	"worktree.CheckRef":          worktree.CheckRef,
	"worktree.CheckReset":        worktree.CheckReset,
	"worktree.CheckSafe":         worktree.CheckSafe,
	"worktree.Create":            worktree.Create,
	"worktree.FetchOrigin":       worktree.FetchOrigin,
	"worktree.FindTarget":        worktree.FindTarget,
	"worktree.PickRef":           worktree.PickRef,
	"worktree.Remove":            worktree.Remove,
}

// words splits a Go name into its words in lowercase: ConfirmDrop gives confirm drop
func words(name string) string {
	var builder strings.Builder
	for i, char := range name {
		if unicode.IsUpper(char) && i > 0 {
			builder.WriteByte(' ')
		}
		builder.WriteRune(unicode.ToLower(char))
	}
	return builder.String()
}

func TestStepLabelsMatchTheirNames(t *testing.T) {
	labels := map[string]bool{}
	for name, workflowStep := range steps {
		pkg, variable, _ := strings.Cut(name, ".")
		if want := pkg + " " + words(variable); workflowStep.Label != want {
			t.Errorf("%s has the label %q, want %q", name, workflowStep.Label, want)
		}
		labels[workflowStep.Label] = true
	}

	// Every step a workflow runs is in the table, so none escapes the check above
	var walk func([]run.Step)
	walk = func(workflowSteps []run.Step) {
		for _, workflowStep := range workflowSteps {
			cfg, ok := workflowStep.(pipeline.StepConfig[run.State])
			if !ok {
				continue
			}
			if !labels[cfg.Label] {
				t.Errorf("step %q is not in steps of steps_test.go", cfg.Label)
			}
			walk(cfg.Runs)
		}
	}
	for _, flow := range flows() {
		walk(flow.Steps)
	}
}

// The name of each workflow is its variable as words, as the label of a step is, so DockCreate traces as dock create
func TestWorkflowNamesMatchTheirVariables(t *testing.T) {
	for name, flow := range flows() {
		if want := words(name); flow.Name != want {
			t.Errorf("%s has the name %q, want %q", name, flow.Name, want)
		}
	}
}

// flows are the workflows of the package by Go name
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
