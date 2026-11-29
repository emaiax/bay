package step

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/bay"
)

// WorktreeCheckOverride checks that a plain docker compose in the worktree reads the override: a config with no
// project shows what a docker compose typed there gets.
type WorktreeCheckOverride struct{}

func (WorktreeCheckOverride) Label() string { return "worktree check override" }

func (WorktreeCheckOverride) Run(ctx context.Context, st *bay.State) error {
	o, err := override(ctx, st)
	if err != nil {
		return err
	}
	after, err := st.Workspace.Engine.PlainComposeConfig(ctx, st.Stack.Path())
	if err != nil {
		return err
	}
	if problems := o.Problems(after); len(problems) > 0 {
		return bay.Error{Message: "Compose does not read " + st.Workspace.ComposeFiles().Override() + ":\n" +
			strings.Join(problems, "\n")}
	}
	return nil
}

// DryRun does nothing: --dry-run wrote no override, so there is nothing to check.
func (WorktreeCheckOverride) DryRun(context.Context, *bay.State) error { return nil }
