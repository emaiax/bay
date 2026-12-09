package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// CargoCheckSharedServices checks that each service in mode share runs in main or in the dock it comes from, or starts
// there, before anything is made. Under --dry-run it starts nothing. Without state.Modes, as for bay start and bay
// link, it reads the modes and the sources of the checkout.
type CargoCheckSharedServices struct{ pipeline.ReadOnly }

func (CargoCheckSharedServices) Label() string { return "cargo check shared services" }

func (s CargoCheckSharedServices) Run(ctx context.Context, st *bay.State) error {
	modes, sources := st.ModeMap(), st.Sources
	if st.Modes == nil {
		modes, sources = st.Stack.Modes(), st.Stack.Checkout.Sources
	}
	list, err := providers(ctx, st.Workspace, modes, sources)
	if err != nil {
		return err
	}
	for _, p := range list {
		if _, err := runningIn(ctx, st, s, p); err != nil {
			return err
		}
	}
	return nil
}
