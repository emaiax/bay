package bay

import (
	"encoding/json"
	"os"
)

// broughtPath keeps the hashes of a worktree bay undock released, next to the state file it removed.
func (stateFile StateFile) broughtPath() string { return stateFile.Path + "-brought" }

// KeepBrought keeps the hashes of the copies of the cargo once the state file goes, so bay undock --remove-worktree
// tells them from work later. No hashes remove the file.
func (stateFile StateFile) KeepBrought(brought map[string]string) error {
	if len(brought) == 0 {
		if err := os.Remove(stateFile.broughtPath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	data, err := json.MarshalIndent(brought, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile.broughtPath(), append(data, '\n'), 0o666)
}

// keptBrought reads what KeepBrought kept: nil when there is none or it cannot be read, which compares with main.
func (stateFile StateFile) keptBrought() map[string]string {
	data, err := os.ReadFile(stateFile.broughtPath())
	if err != nil {
		return nil
	}
	var brought map[string]string
	if json.Unmarshal(data, &brought) != nil {
		return nil
	}
	return brought
}
