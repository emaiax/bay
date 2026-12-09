package bay

import (
	"context"
	"fmt"
	"slices"

	"github.com/emaiax/bay/internal/bay/dock"
	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// The volumes in mode copy, copied from main, and the volumes compose up creates

// VolumeCopy is a volume key in mode copy and its Docker names, in main and in the dock. Missing says main has none
type VolumeCopy struct {
	Key, From, To string
	Missing       bool
}

// VolumeCopies gives each volume in mode copy with its names, and the services of main that use one, or nil when no
// volume is in mode copy. A volume that is the same in main and in the dock cannot be copied
func (loaded Cargo) VolumeCopies(ctx context.Context) ([]VolumeCopy, []string, error) {
	var keys []string
	for _, item := range loaded.Cargo("volumes") {
		if item.Mode == "copy" {
			keys = append(keys, item.Names...)
		}
	}
	if len(keys) == 0 {
		return nil, nil, nil
	}

	main, err := loaded.Hangar.MainCompose(ctx)
	if err != nil {
		return nil, nil, err
	}

	var own *parser.Compose
	copies := make([]VolumeCopy, 0, len(keys))
	for _, key := range keys {
		from, err := dock.VolumeName(main, key)
		if err != nil {
			return nil, nil, err
		}
		if own == nil {
			compose, err := loaded.Compose(ctx)
			if err != nil {
				return nil, nil, err
			}
			own = &compose
		}
		target, err := dock.VolumeName(*own, key)
		if err != nil {
			return nil, nil, err
		}
		if from == target {
			return nil, nil, Error{Message: fmt.Sprintf(
				"volume %s is %s in main and in the worktree, so it cannot be copied. Use share or fresh", key, from)}
		}
		copies = append(copies, VolumeCopy{Key: key, From: from, To: target})
	}

	existing, err := loaded.Hangar.Engine.Volumes(ctx)
	if err != nil {
		return nil, nil, err
	}

	var users []string
	volumeUsers := main.VolumeUsers()
	for i, volume := range copies {
		if copies[i].Missing = !slices.Contains(existing, volume.From); copies[i].Missing {
			continue
		}
		for _, service := range volumeUsers[volume.Key] {
			if !slices.Contains(users, service) {
				users = append(users, service)
			}
		}
	}

	return copies, users, nil
}

// FreshVolumes gives the volumes of the dock that docker compose up creates empty: neither external, nor in mode
// share, which the override makes external, nor in copies, nor there already. A volume in mode skip counts
func (loaded Cargo) FreshVolumes(ctx context.Context, copies []VolumeCopy) ([]string, error) {
	var shared []string
	for _, item := range loaded.Cargo("volumes") {
		if item.Mode == "share" {
			shared = append(shared, item.Names...)
		}
	}

	own, err := loaded.Compose(ctx)
	if err != nil {
		return nil, err
	}

	existing, err := loaded.Hangar.Engine.Volumes(ctx)
	if err != nil {
		return nil, err
	}

	var fresh []string
	for _, key := range own.Volumes() {
		copied := slices.ContainsFunc(copies, func(volume VolumeCopy) bool { return volume.Key == key })
		if own.External(key) || slices.Contains(shared, key) || copied {
			continue
		}
		name, err := dock.VolumeName(own, key)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(existing, name) {
			fresh = append(fresh, key)
		}
	}

	return fresh, nil
}

// CopyEvents hears what CopyVolumes does, as it happens: the containers of main it stopped, each volume it
// copied, and the containers it started again
type CopyEvents struct {
	Stopped, Started func(containers []string)
	Copied           func(key string)
}

// CopyVolumes copies the volumes of copies that main has, with the containers of main that run users stopped. They
// start again even when the copy fails
func (loaded Cargo) CopyVolumes(ctx context.Context, copies []VolumeCopy, users []string, events CopyEvents) error {
	if len(users) == 0 {
		return loaded.copyEach(ctx, copies, events)
	}

	hangar := loaded.Hangar
	byService, err := hangar.Engine.RunningServices(ctx, hangar.Config.Project)
	if err != nil {
		return err
	}
	var running []string
	for _, service := range users {
		running = append(running, byService[service]...)
	}

	err = hangar.Engine.Stop(ctx, running)
	if err == nil {
		if len(running) > 0 {
			events.Stopped(running)
		}
		err = loaded.copyEach(ctx, copies, events)
	}
	if startErr := hangar.Engine.Start(context.WithoutCancel(ctx), running); startErr != nil {
		return startErr
	}
	if len(running) > 0 {
		events.Started(running)
	}

	return err
}

// copyEach creates each volume of the dock and copies the one of main into it
func (loaded Cargo) copyEach(ctx context.Context, copies []VolumeCopy, events CopyEvents) error {
	docker, project := loaded.Hangar.Engine, loaded.Project()
	for _, volume := range copies {
		if volume.Missing {
			continue
		}
		if err := docker.CreateVolume(ctx, volume.To, project, volume.Key); err != nil {
			return err
		}
		if err := docker.CopyVolume(ctx, volume.From, volume.To); err != nil {
			return err
		}
		events.Copied(volume.Key)
	}

	return nil
}
