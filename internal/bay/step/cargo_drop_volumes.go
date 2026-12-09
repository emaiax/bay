package step

import (
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
)

// CargoDropVolumes removes every volume of the project, by name prefix and by Compose label. A volume in mode share
// has the name of main, so it never matches.
type CargoDropVolumes struct{}

func (CargoDropVolumes) Label() string { return "cargo drop volumes" }

func (s CargoDropVolumes) Run(ctx context.Context, st *bay.State) error {
	volumes, err := dropVolumes(ctx, st)
	if err != nil || len(volumes) == 0 {
		if err == nil {
			st.Skip(s, "no volume")
		}
		return err
	}
	for _, v := range volumes {
		if err := st.Workspace.Engine.RemoveVolume(ctx, v); err != nil {
			return err
		}
	}
	// Each volume shows as its own line of volume rm.
	st.Say(s, "drop "+bay.Counted(len(volumes), "volume")+" of the dock")
	return nil
}

func (s CargoDropVolumes) DryRun(ctx context.Context, st *bay.State) error {
	volumes, err := projectVolumes(ctx, st)
	if err != nil || len(volumes) == 0 {
		if err == nil {
			st.Skip(s, "no volume")
		}
		return err
	}
	for _, v := range volumes {
		st.Workspace.Log.Plan("would remove volume " + v)
	}
	return nil
}

// dropVolumes gives the volumes that bay reset named in its question, or else those of the project.
func dropVolumes(ctx context.Context, st *bay.State) ([]string, error) {
	if st.DropVolumes != nil {
		return *st.DropVolumes, nil
	}
	return projectVolumes(ctx, st)
}

// projectVolumes gives the volumes named <project>_..., then those with its label, each once.
func projectVolumes(ctx context.Context, st *bay.State) ([]string, error) {
	project := st.Stack.Project()
	all, err := st.Workspace.Engine.Volumes(ctx)
	if err != nil {
		return nil, err
	}
	labeled, err := st.Workspace.Engine.ProjectVolumes(ctx, project)
	if err != nil {
		return nil, err
	}
	var volumes []string
	for _, v := range all {
		if strings.HasPrefix(v, project+"_") && !slices.Contains(volumes, v) {
			volumes = append(volumes, v)
		}
	}
	for _, v := range labeled {
		if !slices.Contains(volumes, v) {
			volumes = append(volumes, v)
		}
	}
	return volumes, nil
}
