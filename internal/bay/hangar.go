package bay

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// Hangar is what every dock of the repo shares. cli builds one per command.
type Hangar struct {
	Repo   Repo
	Config config.Config
	Engine engine.Engine
	Env    map[string]string

	mainCompose *parser.Compose
	composes    map[composeKey]parser.Compose
}

// composeKey is what docker compose config reads in a dock that a step of bay can change: the Compose file, which a
// step can bring, and the .env, which a step can rewrite. The .env also decides the names Compose unsets
type composeKey struct {
	project, dir, file string
	compose, dotenv    string
}

// composeConfig runs docker compose config once for the same project, directory and files, and gives the same
// config while the Compose file and the .env stay the same
func (hangar *Hangar) composeConfig(ctx context.Context, project, dir, file string, unset []string) (parser.Compose, error) {
	key := composeKey{project: project, dir: dir, file: file, compose: textOf(dir, file), dotenv: textOf(dir, ".env")}
	if composed, ok := hangar.composes[key]; ok {
		return composed, nil
	}

	composed, err := hangar.Engine.ComposeConfig(ctx, project, dir, file, unset)
	if err != nil {
		return composed, err
	}

	if hangar.composes == nil {
		hangar.composes = map[composeKey]parser.Compose{}
	}
	hangar.composes[key] = composed

	return composed, nil
}

// ForgetCompose drops every config composeConfig kept. A step that writes files in a dock or runs a hook calls it:
// a file that an include or an extends of the Compose file names is not in the key
func (hangar *Hangar) ForgetCompose() {
	if hangar != nil {
		hangar.composes = nil
	}
}

// textOf gives the text of the file name in dir, or "" when there is no name or bay cannot read it
func textOf(dir, name string) string {
	if name == "" {
		return ""
	}

	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}

	return string(data)
}

// Dock returns the dock of branch, or of cwd when branch is "".
func (hangar *Hangar) Dock(ctx context.Context, branch, cwd string) (Dock, error) {
	dock, err := hangar.Repo.Find(ctx, branch, cwd)

	if ambiguous := (AmbiguousError{}); errors.As(err, &ambiguous) {
		// A usage error: exits 2, not 1.
		return Dock{}, ambiguous
	}
	if err != nil {
		return Dock{}, Error{Message: err.Error()}
	}

	return dock, nil
}

// Load returns the cargo of a dock, whose files Compose reads in the dock. No dock, as on an error, gives no cargo.
func (hangar *Hangar) Load(dock Dock) Cargo {
	if dock.Path == "" {
		return Cargo{}
	}

	// A dock built by a step, such as the one bay dock builds, runs git with the environment of the repo too
	dock.Worktree = hangar.Repo.Own(dock.Worktree)

	return Cargo{Hangar: hangar, Dock: dock}
}

// StillRuns returns why the dock of from no longer serves item itemID, or "" when it still does.
func (hangar *Hangar) StillRuns(ctx context.Context, itemID, from string) (string, error) {
	docks, err := hangar.Repo.Docks(ctx)
	if err != nil {
		return "", err
	}

	return stillRuns(docks, itemID, from), nil
}

// stillRuns is StillRuns with the docks read already
func stillRuns(docks []Dock, itemID, from string) string {
	dock, ok := dockIn(docks, from)
	if !ok {
		return "is no longer docked"
	}

	if mode, _ := dock.Modes.Get(itemID); mode != "fresh" {
		return "no longer runs it fresh"
	}

	return ""
}

// MainCompose returns the Compose config of main, read once and only when asked.
func (hangar *Hangar) MainCompose(ctx context.Context) (parser.Compose, error) {
	if hangar.mainCompose == nil {
		compose, err := hangar.Engine.ComposeConfig(ctx, hangar.Config.Project, hangar.Repo.MainPath, "", nil)
		if err != nil {
			return parser.Compose{}, err
		}

		hangar.mainCompose = &compose
	}

	return *hangar.mainCompose, nil
}

// DebugValue names the hangar in .bay.env by main.
func (hangar *Hangar) DebugValue() string { return hangar.Repo.MainPath }

// ProjectOf is the Compose project that bay gives a worktree of branch, docked or not
func (hangar *Hangar) ProjectOf(branch string) string {
	return projectOf(hangar.Config.Project, nameOf(branch))
}

// SlotKey is what ports.offset hash hashes for a worktree of branch: the project of the config and the name of the
// worktree, the same on every machine
func (hangar *Hangar) SlotKey(branch string) string {
	return hangar.Config.Project + "/" + nameOf(branch)
}
