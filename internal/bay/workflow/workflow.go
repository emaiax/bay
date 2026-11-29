// Package workflow holds the order of the steps of each bay command, one pipeline each.
package workflow

import (
	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/step"
	"github.com/emaiax/bay/internal/pipeline"
)

// BaysList reads main and the worktrees for cli.CheckoutTable, then warns of each worktree it skipped and of each
// Compose project of a worktree with no state file.
func BaysList() pipeline.Pipeline[bay.State] {
	return pipeline.Pipeline[bay.State]{Name: "bays list", Steps: []pipeline.Step[bay.State]{
		step.ListReadCheckouts{}, step.ListWarnBroken{}, step.ListWarnOrphans{},
	}}
}

// ContainersList reads the containers of bay ps for cli.ContainerTable.
func ContainersList() pipeline.Pipeline[bay.State] {
	return pipeline.Pipeline[bay.State]{Name: "containers list", Steps: []pipeline.Step[bay.State]{
		step.ContainersReadStates{},
	}}
}
