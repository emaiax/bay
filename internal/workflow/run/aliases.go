package run

import (
	"github.com/emaiax/bay/internal/pipeline"
)

// WorkflowStep is a step of a bay workflow as a value: its label, its question, what it does and what it plans
type WorkflowStep = pipeline.StepConfig[State]

// Workflow is a workflow of bay as a value: its name and the steps and workflows it runs in order
type Workflow = pipeline.WorkflowConfig[State]

// Step is what a Workflow runs: a WorkflowStep or another Workflow
type Step = pipeline.Step[State]
