// Package cargo holds what a worktree inherits from main: files, volumes and services, and the rules of their modes.
package cargo

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

// Kind is one list of the config: files, volumes or services, with the modes and the names it accepts.
type Kind struct {
	List  string
	Modes []string
	// Problem says what is wrong with a name, or "" when it is valid.
	Problem func(name string) string
	// Clean gives the form two names are compared in: a and ./a name the same file.
	Clean func(name string) string
}

// composeName is a Compose service or volume name.
var composeName = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

func nameProblem(name string) string {
	if !composeName.MatchString(name) {
		return `must match \A[a-zA-Z0-9._-]+\z`
	}
	return ""
}

func same(name string) string { return name }

var (
	// FileCargo is a path of the repo or a glob, which the worktree shares or copies.
	FileCargo = &Kind{List: "files", Modes: []string{"share", "copy"}, Problem: PathProblem, Clean: cleanPath}
	// VolumeCargo is a Compose volume of main, which the worktree shares, copies or starts empty.
	VolumeCargo = &Kind{List: "volumes", Modes: []string{"share", "copy", "fresh"}, Problem: nameProblem, Clean: same}
	// ServiceCargo is a Compose service of main, which the worktree shares, runs on its own, or does not run.
	ServiceCargo = &Kind{List: "services", Modes: []string{"share", "fresh", "skip"}, Problem: nameProblem, Clean: same}
)

// Kinds gives the kinds in the order of the config and of every list of cargo.
func Kinds() []*Kind { return []*Kind{FileCargo, VolumeCargo, ServiceCargo} }

// Events are the keys of before and after that are not modes: the commands of dock run on bay dock in any mode, those
// of undock on bay undock.
var Events = []string{"dock", "undock"}

// Hook is the commands of before or after for one key: a mode of the item, or an event of Events.
type Hook struct {
	On       string
	Commands []string
}

// Var is one variable that a dotenv file gets, in the order of the config.
type Var struct {
	Name  string
	Value string
}

// Item is one entry of files, volumes or services. Ask is nil for a fixed mode. Names are what the worktree gets, and
// Sources, at the same index, what each one reads: a file of a pair source, target reads another name.
type Item struct {
	Kind    *Kind
	ID      string
	Names   []string
	Sources []string
	Mode    string
	Ask     []string
	Before  []Hook
	After   []Hook
	Vars    []Var
	Dotenv  bool
	// Host moves the host of each http URL of a dotenv file too, with its port.
	Host bool
}

// Paired says whether the name at index reads a file of another name.
func (item Item) Paired(index int) bool {
	return index < len(item.Sources) && item.Sources[index] != item.Names[index]
}

// Modes gives the modes the item can get: the ones of ask, or its fixed mode.
func (item Item) Modes() []string {
	if item.Ask != nil {
		return item.Ask
	}
	return []string{item.Mode}
}

var (
	glob     = regexp.MustCompile(`[*?\[{]`)
	override = regexp.MustCompile(`^(docker-)?compose\.override\.ya?ml$`)
)

// cleanPath is the path as Pathname#cleanpath gives it.
func cleanPath(name string) string { return path.Clean(name) }

// IsGlob says whether a name of files is a glob.
func IsGlob(name string) bool { return glob.MatchString(name) }

// PathProblem says why a name of files is not valid, or "". A directory of main is checked on bay dock, which reads main.
func PathProblem(name string) string {
	cleaned := cleanPath(name)
	switch {
	case name == "" || strings.HasPrefix(name, "/") || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../"):
		return "must be a relative path inside the repo"
	case strings.HasSuffix(name, "/") || strings.HasSuffix(name, "/."):
		return "is a directory: name its files, such as " + cleaned + "/**/*"
	case slices.Contains(strings.Split(cleaned, "/"), ".git"):
		return "is inside .git"
	case override.MatchString(cleaned):
		return "is the Compose override that bay writes"
	}
	return ""
}

// KeepBlocker says why bay reset --keep-volumes cannot move the item from was to now, or "". had is false for an item the state
// file lacks, which takes any mode but copy. Each kind says which other moves copy nothing.
func (item Item) KeepBlocker(was string, had bool, now string) string {
	docked := had && was != "skip"
	if docked && (hooked(item.Before, "undock") || hooked(item.After, "undock")) {
		return "runs undock commands"
	}
	if !docked && now != "skip" && (hooked(item.Before, "dock") || hooked(item.After, "dock")) {
		return "runs dock commands"
	}
	if hooked(item.Before, now) {
		return "runs before commands"
	}
	if hooked(item.After, now) {
		return "runs after commands"
	}
	if (!had && now != "copy") || item.keepable(now) {
		return ""
	}
	return "moves data"
}

func hooked(hooks []Hook, mode string) bool { return len(HooksOn(hooks, mode)) > 0 }

// HooksOn gives the hooks of key, a mode or an event, that have commands
func HooksOn(hooks []Hook, key string) []Hook {
	var found []Hook
	for _, hook := range hooks {
		if hook.On == key && len(hook.Commands) > 0 {
			found = append(found, hook)
		}
	}
	return found
}

// keepable says whether a move to now of an item the worktree has copies nothing: a dotenv file is written again,
// a volume in share or skip copies nothing, and a service holds no data.
func (item Item) keepable(now string) bool {
	switch item.Kind {
	case FileCargo:
		return item.Dotenv
	case VolumeCargo:
		return now == "share" || now == "skip"
	case ServiceCargo:
		return true
	}
	return false
}
