package step

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/compose"
)

// CargoCopyVolumes copies each volume in mode copy from main, with the containers of main that use it stopped. The
// names are checked first, so a copy that cannot happen never stops main. A volume main does not have is not copied:
// docker run would make it empty in main.
type CargoCopyVolumes struct{}

func (CargoCopyVolumes) Label() string { return "cargo copy volumes" }

// copyPair is a volume key and its Docker names, in main and in the worktree. missing says main has no such volume.
type copyPair struct {
	key, from, to string
	missing       bool
}

func (s CargoCopyVolumes) Run(ctx context.Context, st *bay.State) error {
	pairs, users, err := copies(ctx, st)
	if err != nil || pairs == nil {
		if pairs == nil && err == nil {
			st.Skip(s, "no volume in mode copy")
		}
		return err
	}
	if len(users) == 0 {
		return copyVolumes(ctx, st, s, pairs)
	}
	ws := st.Workspace
	var running []string
	for _, service := range users {
		ids, err := ws.Engine.Running(ctx, ws.Config.Project, service)
		if err != nil {
			return err
		}
		running = append(running, ids...)
	}
	// The containers of main start again even when the copy fails.
	err = ws.Engine.Stop(ctx, running)
	if err == nil {
		err = copyVolumes(ctx, st, s, pairs)
	}
	if startErr := ws.Engine.Start(context.WithoutCancel(ctx), running); startErr != nil {
		return startErr
	}
	return err
}

func (s CargoCopyVolumes) DryRun(ctx context.Context, st *bay.State) error {
	pairs, users, err := copies(ctx, st)
	if err != nil || pairs == nil {
		if pairs == nil && err == nil {
			st.Skip(s, "no volume in mode copy")
		}
		return err
	}
	log := st.Workspace.Log
	if len(users) > 0 {
		log.Plan("would stop " + strings.Join(users, ", ") + " in main during the copy, if running")
	}
	lines := make([]string, len(pairs))
	for i, p := range pairs {
		lines[i] = "would copy volume " + p.from + " to " + p.to
		if p.missing {
			lines[i] = "would skip volume " + p.from + ": not in main, " + p.to + " starts empty"
		}
	}
	log.Plan(lines...)
	return nil
}

func copyVolumes(ctx context.Context, st *bay.State, step CargoCopyVolumes, pairs []copyPair) error {
	ws, project := st.Workspace, st.Stack.Project()
	for _, p := range pairs {
		if p.missing {
			st.Say(step, p.from+" not in main, "+p.to+" starts empty")
			continue
		}
		if err := ws.Engine.CreateVolume(ctx, p.to, project, p.key); err != nil {
			return err
		}
		if err := ws.Engine.CopyVolume(ctx, p.from, p.to); err != nil {
			return err
		}
		st.Say(step, p.from+" to "+p.to)
	}
	return nil
}

// copies gives each volume in mode copy with its names, and the services of main that use one, or nil when no volume
// is in mode copy. A volume that is the same in main and in the worktree cannot be copied.
func copies(ctx context.Context, st *bay.State) ([]copyPair, []string, error) {
	var keys []string
	for _, item := range st.Stack.Cargo("volumes") {
		if item.Mode == "copy" {
			keys = append(keys, item.Names...)
		}
	}
	if len(keys) == 0 {
		return nil, nil, nil
	}
	main, err := st.Workspace.MainCompose(ctx)
	if err != nil {
		return nil, nil, err
	}
	var own *compose.Compose
	pairs := make([]copyPair, 0, len(keys))
	for _, key := range keys {
		from, err := main.VolumeName(key)
		if err != nil {
			return nil, nil, err
		}
		if own == nil {
			c, err := st.Stack.Compose(ctx)
			if err != nil {
				return nil, nil, err
			}
			own = &c
		}
		to, err := own.VolumeName(key)
		if err != nil {
			return nil, nil, err
		}
		if from == to {
			return nil, nil, bay.Error{Message: fmt.Sprintf(
				"volume %s is %s in main and in the worktree, so it cannot be copied. Use share or fresh", key, from)}
		}
		pairs = append(pairs, copyPair{key: key, from: from, to: to})
	}
	existing, err := st.Workspace.Engine.Volumes(ctx)
	if err != nil {
		return nil, nil, err
	}
	var users []string
	volumeUsers := main.VolumeUsers()
	for i, p := range pairs {
		if pairs[i].missing = !slices.Contains(existing, p.from); pairs[i].missing {
			continue
		}
		for _, service := range volumeUsers[p.key] {
			if !slices.Contains(users, service) {
				users = append(users, service)
			}
		}
	}
	return pairs, users, nil
}
