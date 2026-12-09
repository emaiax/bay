package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/worktree"
)

// runInit writes the first config of the repo, a draft from docker compose config in main: .bay.yaml, or with
// --global ~/.config/bay/<repo>.yaml. It refuses when a config exists, and --dry-run prints the draft instead.
func runInit(r *runner, ctx context.Context, opts *options, _ []string) error {
	r.log.Level = LogLevel(opts.bools["verbose"], opts.bools["debug"], opts.bools["quiet"], "info")
	repo, err := worktree.FindRepo(ctx, r.deps.Cwd)
	if err != nil {
		return bay.Error{Message: err.Error()}
	}
	if path, err := config.Locate(repo.Main, r.deps.Home); err == nil {
		return bay.Error{Message: "a config exists already: " + path + ". bay init writes only the first one"}
	}
	path := filepath.Join(repo.Main, ".bay.yaml")
	if opts.bools["global"] {
		if r.deps.Home == "" {
			return bay.Error{Message: "--global needs HOME"}
		}
		path = config.GlobalPath(repo.Main, r.deps.Home)
	}
	eng := r.deps.Engine
	if eng == nil {
		if eng, err = engine.For("docker", r.log, r.deps.Cwd, r.deps.Groups); err != nil {
			return err
		}
	}
	c, err := eng.PlainComposeConfig(ctx, repo.Main)
	if err != nil {
		return err
	}
	// bay runs main with -p project, so project is the name Compose gives it, never one made from it.
	if !config.ValidProject(c.Name) {
		return bay.Error{Message: "the Compose project of main is " + strconv.Quote(c.Name) + ", and project must be a DNS " +
			"label. Set name: in the Compose file to one, such as " + strings.ReplaceAll(c.Name, "_", "-") + ", then run bay init"}
	}
	var volumes, fixed []string
	for _, v := range c.Volumes() {
		if c.FixedName(v) {
			fixed = append(fixed, v)
		} else {
			volumes = append(volumes, v)
		}
	}
	// With no origin/HEAD the draft leaves base out, and bay dock says how to set it.
	base := ""
	if ref, err := repo.DefaultRef(ctx, ""); err == nil {
		base = strings.TrimPrefix(ref, "origin/")
	}
	draft := config.Draft(c.Name, base, c.Services(), volumes, fixed)
	if opts.bools["dry-run"] {
		_, err := fmt.Fprint(r.deps.Out, draft)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// O_EXCL keeps a config written since Locate, or a link where one goes.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return bay.Error{Message: "cannot write " + path + ": " + err.Error()}
	}
	// A draft cut short would pass for a config, so a failed write takes the file away.
	_, err = f.WriteString(draft)
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	_, err = fmt.Fprintf(r.deps.Out, "wrote %s: %d services and %d volumes in mode fresh. Set the mode of each one, "+
		"then run bay dock <branch>\n", path, len(c.Services()), len(volumes))
	return err
}
