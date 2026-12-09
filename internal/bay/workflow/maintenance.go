package workflow

import (
	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/step"
	"github.com/emaiax/bay/internal/pipeline"
)

// BaysReset is bay reset. It runs the checks of bay dock but the fetch, since it keeps the commit of the checkout, and
// asks every mode first, then asks before it takes the
// stack down as bay undock does, keeping the checkout, so a failed check or a no leaves the worktree as it was. Then it
// makes the stack again as bay dock does, on the same checkout, dock, offset and project.
func BaysReset() workflow {
	return workflow{Name: "bays reset", Steps: []pipeline.Step[bay.State]{
		step.WorktreeCheckReset{}, step.WorktreeCheckConsumers{}, step.WorktreeFindTarget{}, step.CargoResolveModes{}, step.CargoResolveSources{},
		step.WorktreePickRef{},
		step.WorktreeCheckRef{}, step.CargoCheckSharedVolumes{}, step.CargoCheckSharedServices{}, step.CargoConfirmDrop{},
		step.CargoRunBeforeUndock{}, ContainersRemove(), CargoDrop(), NetworkDown(), step.CargoRunAfterUndock{},
		step.CargoDropFiles{}, step.WorktreeRelease{},
		step.StackPickDock{}, step.StackBuild{}, WorktreeBuild(), NetworkUp(), CargoCopy(),
	}, Around: exported}
}

// BaysResetKeepVolumes is bay reset --keep-volumes: it rewrites the modes, the files, the override and the state file
// of a worktree from the current config, then connects the dock to main. It copies no volume, runs no command and
// starts no container: bay start applies the override.
func BaysResetKeepVolumes() workflow {
	return workflow{Name: "bays reset keep volumes", Steps: []pipeline.Step[bay.State]{
		step.CargoKeepModes{}, step.WorktreeCheckConsumers{Kept: true}, step.CargoResolveSources{}, step.CargoCheckSharedVolumes{}, step.CargoCheckSharedServices{}, step.CargoBringFiles{},
		step.CargoRewriteFiles{}, step.WorktreeWriteOverride{}, step.WorktreeCheckOverride{}, step.WorktreeWriteState{},
		NetworkUp(),
	}}
}

// ContainersRemove removes the containers of the stack with Compose, for bay undock.
func ContainersRemove() workflow {
	return workflow{Name: "containers remove", Steps: []pipeline.Step[bay.State]{step.ContainersRemove{}}}
}

// CargoDrop removes the volumes of the stack, by name prefix and by Compose label.
func CargoDrop() workflow {
	return workflow{Name: "cargo drop", Steps: []pipeline.Step[bay.State]{step.CargoDropVolumes{}}}
}

// NetworkDown disconnects every container left on the network of the stack, then removes it.
func NetworkDown() workflow {
	return workflow{Name: "network down", Steps: []pipeline.Step[bay.State]{step.NetworkRemove{}}}
}

// WorktreeRemove releases the checkout from bay, then removes it and its branch, under --remove-worktree or when bay
// dock created them.
func WorktreeRemove() workflow {
	return workflow{Name: "worktree remove", Steps: []pipeline.Step[bay.State]{
		step.WorktreeRelease{}, step.WorktreeRemove{},
	}}
}

// BaysUndock is bay undock: the checks, the docks that share from it first, then the stack down in the reverse order of
// BaysDock, between the before and the after commands of undock.
func BaysUndock() workflow {
	return workflow{Name: "bays undock", Steps: []pipeline.Step[bay.State]{
		step.WorktreeCheckConsumers{}, step.WorktreeCheckSafe{}, step.CargoRunBeforeUndock{}, ContainersRemove(), CargoDrop(), NetworkDown(),
		step.CargoRunAfterUndock{}, WorktreeRemove(),
	}}
}

// BaysUndockReleased is bay undock --remove-worktree on a worktree that bay undock left: only the checks and the
// worktree remain.
func BaysUndockReleased() workflow {
	return workflow{Name: "bays undock released", Steps: []pipeline.Step[bay.State]{
		step.WorktreeCheckSafe{}, step.WorktreeRemove{},
	}}
}

// BaysPrune lists the worktrees whose branch is merged and, with --yes, removes each one through BaysUndock.
func BaysPrune() workflow {
	return workflow{Name: "bays prune", Steps: []pipeline.Step[bay.State]{
		step.PruneFindCandidates{}, step.PruneListCandidates{}, step.PruneRemoveCandidates{Remove: BaysUndock()},
	}}
}
