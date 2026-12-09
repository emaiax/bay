package bay

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine"
)

// What bay init writes: the first config of the repo, a draft from docker compose config in main

// Draft is the first config of a repo, with what bay init says it holds
type Draft struct {
	Text     string
	Services int
	Volumes  int // the volumes in mode fresh: a volume with a fixed name is left out of the count
}

// InitPath gives the file bay init writes: .bay.yaml in main, or with global ~/.config/bay/<repo>.yaml. It refuses
// when the repo has a config already, since bay init writes only the first one
func (repo Repo) InitPath(home string, global bool) (string, error) {
	if path, err := config.Locate(repo.MainPath, home); err == nil {
		return "", Error{Message: "a config exists already: " + path + ". bay init writes only the first one"}
	}
	if !global {
		return filepath.Join(repo.MainPath, ".bay.yaml"), nil
	}
	if home == "" {
		return "", Error{Message: "--global needs HOME"}
	}
	return config.GlobalPath(repo.MainPath, home), nil
}

// DraftConfig drafts the config of the repo from the Compose config of main. Its project is the name Compose gives
// main, since bay runs main with -p project, and its base the default branch, left out with no origin/HEAD
func (repo Repo) DraftConfig(ctx context.Context, eng engine.Engine) (Draft, error) {
	compose, err := eng.PlainComposeConfig(ctx, repo.MainPath)
	if err != nil {
		return Draft{}, err
	}
	if !config.ValidProject(compose.Name) {
		return Draft{}, Error{Message: "the Compose project of main is " + strconv.Quote(compose.Name) + ", and project must be a DNS " +
			"label. Set name: in the Compose file to one, such as " + strings.ReplaceAll(compose.Name, "_", "-") + ", then run bay init"}
	}
	var volumes, fixed []string
	for _, volume := range compose.Volumes() {
		if compose.FixedName(volume) {
			fixed = append(fixed, volume)
		} else {
			volumes = append(volumes, volume)
		}
	}
	base := ""
	if ref, err := repo.DefaultRef(ctx, ""); err == nil {
		base = strings.TrimPrefix(ref, "origin/")
	}
	text := config.Draft(compose.Name, base, compose.Services(), volumes, fixed)
	return Draft{Text: text, Services: len(compose.Services()), Volumes: len(volumes)}, nil
}

// WriteDraft writes draft to path, a file that must not exist yet: O_EXCL keeps a config written since InitPath, or a
// link where one goes. A draft cut short would pass for a config, so a failed write takes the file away
func WriteDraft(path string, draft Draft) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return Error{Message: "cannot write " + path + ": " + err.Error()}
	}
	_, err = file.WriteString(draft.Text)
	if err = errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
