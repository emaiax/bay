// Package workflow holds the order of the steps of each bay command: every workflow lives in this file as one
// run.Workflow value
package workflow

import (
	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/cargo"
	"github.com/emaiax/bay/internal/workflow/step/container"
	"github.com/emaiax/bay/internal/workflow/step/dock"
	"github.com/emaiax/bay/internal/workflow/step/network"
	"github.com/emaiax/bay/internal/workflow/step/worktree"
)

// CargoCopy copies the volumes in mode copy, then runs the after commands.
var CargoCopy = run.Workflow{
	Name: "cargo copy",
	Steps: []run.Step{
		cargo.CopyVolumes,
		cargo.RunAfter,
	},
}

// CargoDrop removes the volumes of the stack, by name prefix and by Compose label.
var CargoDrop = run.Workflow{
	Name: "cargo drop",
	Steps: []run.Step{
		cargo.DropVolumes,
	},
}

// ContainerUp takes the containers of the stack off the bay networks that are gone, starts them, then puts them
// back on the network of each dock that shares them.
var ContainerUp = run.Workflow{
	Name: "container up",
	Steps: []run.Step{
		network.DisconnectMissing,
		container.Start,
		network.ReconnectDocks,
	},
}

// ContainerRemove removes the containers of the stack with Compose, for bay undock.
var ContainerRemove = run.Workflow{
	Name: "container remove",
	Steps: []run.Step{
		container.Remove,
	},
}

// ContainerStop stops the containers of the worktree and keeps them.
var ContainerStop = run.Workflow{
	Name: "container stop",
	Steps: []run.Step{
		container.Stop,
	},
}

// ContainerList reads the containers of bay ps for cli.containerTable.
var ContainerList = run.Workflow{
	Name: "container list",
	Steps: []run.Step{
		container.ReadStates,
	},
}

// NetworkUp makes the network, and puts the services in mode share on it, of main or of the dock each comes from. It
// starts first a service that stopped since the check of the command, which bay dock runs well before
var NetworkUp = run.Workflow{
	Name: "network up",
	Steps: []run.Step{
		cargo.CheckStoppedServices,
		cargo.StartServices,
		network.Create,
		cargo.ConnectServices,
	},
}

// NetworkDown disconnects every container left on the network of the stack, then removes it.
var NetworkDown = run.Workflow{
	Name: "network down",
	Steps: []run.Step{
		network.Remove,
	},
}

// DockCreate is bay dock.
var DockCreate = run.Workflow{
	Name: "dock create",
	Steps: []run.Step{
		WorktreePrepare,
		WorktreeBuild,
		NetworkUp,
		CargoCopy,
	},
	Around: previewed,
}

// DockRun is bay dock, then the containers.
var DockRun = run.Workflow{
	Name: "dock run",
	Steps: []run.Step{
		DockCreate,
		ContainerUp,
	},
	Around: DockCleanupHint,
}

// DockStart checks the volumes of main in mode share and the services in mode share, connects those services and
// starts the containers of the worktree.
var DockStart = run.Workflow{
	Name: "dock start",
	Steps: []run.Step{
		cargo.CheckSharedVolumes,
		NetworkUp,
		ContainerUp,
	},
}

// DockLink connects the containers in mode share, of main or of the dock each comes from, to the network of a
// worktree.
var DockLink = run.Workflow{
	Name: "dock link",
	Steps: []run.Step{
		network.CheckLinkable,
		NetworkUp,
	},
}

// DockReset is bay reset. It runs the checks of bay dock but the fetch, since it keeps the commit of the worktree, and
// asks every mode first, then asks before it takes the
// stack down as bay undock does, keeping the worktree, so a failed check or a no leaves the worktree as it was. Then it
// makes the stack again as bay dock does, on the same worktree, dock, offset and project.
var DockReset = run.Workflow{
	Name: "dock reset",
	Steps: []run.Step{
		worktree.CheckReset,
		worktree.CheckConsumers,
		worktree.FindTarget,
		cargo.ResolveModes,
		cargo.ResolveSources,
		worktree.PickRef,
		worktree.CheckRef,
		cargo.CheckSharedVolumes,
		cargo.CheckStoppedServices,
		cargo.StartServices,
		cargo.ConfirmDrop,
		cargo.RunBeforeUndock,
		ContainerRemove,
		CargoDrop,
		NetworkDown,
		cargo.RunAfterUndock,
		cargo.DropFiles,
		dock.Release,
		dock.PickSlot,
		dock.Build,
		WorktreeBuild,
		NetworkUp,
		CargoCopy,
	},
	Around: previewed,
}

// DockResetKeepVolumes is bay reset --keep-volumes: it rewrites the modes, the files, the override and the state file
// of a worktree from the current config, then connects the dock to main. It copies no volume, runs no command and
// starts no container: bay start applies the override.
var DockResetKeepVolumes = run.Workflow{
	Name: "dock reset keep volumes",
	Steps: []run.Step{
		cargo.KeepModes,
		worktree.CheckConsumers,
		cargo.ResolveSources,
		cargo.CheckSharedVolumes,
		cargo.CheckStoppedServices,
		cargo.StartServices,
		cargo.BringFiles,
		cargo.RewriteFiles,
		dock.WriteOverride,
		dock.CheckOverride,
		dock.WriteState,
		NetworkUp,
	},
}

// DockRemove is bay undock: the checks, the docks that share from it first, then the stack down in the reverse order of
// DockCreate, between the before and the after commands of undock.
var DockRemove = run.Workflow{
	Name: "dock remove",
	Steps: []run.Step{
		worktree.CheckConsumers,
		worktree.CheckSafe,
		cargo.RunBeforeUndock,
		ContainerRemove,
		CargoDrop,
		NetworkDown,
		cargo.RunAfterUndock,
		WorktreeRemove,
	},
}

// DockRemoveReleased is bay undock --remove-worktree on a worktree that bay undock left: only the checks and the
// worktree remain.
var DockRemoveReleased = run.Workflow{
	Name: "dock remove released",
	Steps: []run.Step{
		worktree.CheckSafe,
		worktree.Remove,
	},
}

// DockPrune lists the worktrees whose branch is merged and, with --yes, removes each one through DockRemove.
var DockPrune = run.Workflow{
	Name: "dock prune",
	Steps: []run.Step{
		dock.FindPrunable,
		dock.ListPrunable,
		dock.RemovePrunable(DockRemove),
	},
}

// DockList reads main and the worktrees for cli.dockTable, then warns of each worktree it skipped and of each
// Compose project of a worktree with no state file.
var DockList = run.Workflow{
	Name: "dock list",
	Steps: []run.Step{
		dock.Read,
		dock.WarnBroken,
		dock.WarnOrphans,
	},
}

// WorktreePrepare decides what bay dock makes: the target, the modes, the ref, the slot, then the dock.
var WorktreePrepare = run.Workflow{
	Name: "worktree prepare",
	Steps: []run.Step{
		worktree.FindTarget,
		worktree.CheckBranch,
		worktree.FetchOrigin,
		cargo.ResolveModes,
		cargo.ResolveSources,
		worktree.PickRef,
		worktree.CheckRef,
		cargo.CheckSharedVolumes,
		cargo.CheckStoppedServices,
		cargo.StartServices,
		dock.PickSlot,
		dock.Build,
	},
}

// WorktreeBuild makes the worktree, runs the before commands, and brings its files and its override.
var WorktreeBuild = run.Workflow{
	Name: "worktree build",
	Steps: []run.Step{
		worktree.Create,
		dock.WriteState,
		cargo.RunBefore,
		cargo.BringFiles,
		cargo.RewriteFiles,
		dock.WriteOverride,
		dock.CheckOverride,
	},
}

// WorktreeRemove releases the worktree from bay, then removes it and its branch, under --remove-worktree or when bay
// dock created them.
var WorktreeRemove = run.Workflow{
	Name: "worktree remove",
	Steps: []run.Step{
		dock.Release,
		worktree.Remove,
	},
}
