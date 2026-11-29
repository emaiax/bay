package step

import (
	"context"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/compose"
	"github.com/emaiax/bay/internal/config"
)

// override builds the Compose override of the stack: the project name, the ports of the dock, scale 0 on services in
// share or skip, the bay network and the share volumes.
func override(ctx context.Context, st *bay.State) (compose.Override, error) {
	stack := st.Stack
	c, err := stack.Compose(ctx)
	if err != nil {
		return compose.Override{}, err
	}
	main, err := st.Workspace.MainCompose(ctx)
	if err != nil {
		return compose.Override{}, err
	}
	volumes, err := shareVolumes(main, st.Workspace.Config.Cargo, stack.Modes())
	if err != nil {
		return compose.Override{}, err
	}
	share := make([]compose.Volume, len(volumes))
	for i, v := range volumes {
		share[i] = v.Volume
	}
	plan := compose.Plan{Project: stack.Project(), Offset: stack.Offset(), Main: stack.ShareServices(),
		Skip: stack.SkipServices(), Share: share, Network: stack.Network()}
	o := compose.NewOverride(c, plan)
	return o, o.CheckPorts()
}

// sharedVolume is a volume in mode share, with the id of its item and its name in main.
type sharedVolume struct {
	id string
	compose.Volume
}

// shareVolumes gives each volume in mode share with its name in main, the one the override marks external.
func shareVolumes(main compose.Compose, cargo config.Manifest, modes map[string]string) ([]sharedVolume, error) {
	var share []sharedVolume
	for _, item := range cargo.Of("volumes") {
		if modes[item.ID] != "share" {
			continue
		}
		for _, key := range item.Names {
			name, err := main.VolumeName(key)
			if err != nil {
				return nil, err
			}
			share = append(share, sharedVolume{item.ID, compose.Volume{Key: key, Name: name}})
		}
	}
	return share, nil
}

// WorktreeWriteOverride writes the Compose override. WorktreeCheckOverride checks it next.
type WorktreeWriteOverride struct{}

func (WorktreeWriteOverride) Label() string { return "worktree write override" }

func (s WorktreeWriteOverride) Run(ctx context.Context, st *bay.State) error {
	o, err := override(ctx, st)
	if err != nil {
		return err
	}
	name := st.Workspace.ComposeFiles().Override()
	if err := os.WriteFile(filepath.Join(st.Stack.Path(), name), []byte(o.YAML()), 0o666); err != nil {
		return err
	}
	st.Say(s, name)
	return nil
}

func (WorktreeWriteOverride) DryRun(ctx context.Context, st *bay.State) error {
	o, err := override(ctx, st)
	if err != nil {
		return err
	}
	st.Workspace.Log.Plan("would write "+st.Workspace.ComposeFiles().Override()+":", o.YAML())
	return nil
}
