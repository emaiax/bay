package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// CargoResolveModes sets the mode of each cargo: --inherit and --inherits, then the question, then the config.
type CargoResolveModes struct{ pipeline.ReadOnly }

func (CargoResolveModes) Label() string { return "cargo resolve modes" }

func (CargoResolveModes) Run(ctx context.Context, st *bay.State) error {
	main, err := st.Workspace.MainCompose(ctx)
	if err != nil {
		return err
	}
	st.Modes, err = st.Answers.Modes(main.VolumeUsers())
	return err
}
