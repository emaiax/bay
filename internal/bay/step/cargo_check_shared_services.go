package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// CargoCheckSharedServices checks that each service in mode share runs in main or in the dock it comes from, or starts
// there once confirmed, before anything is made. Under --dry-run it starts nothing. Without state.Modes, as for bay
// start and bay link, it reads the modes and the sources of the checkout.
type CargoCheckSharedServices struct{ pipeline.ReadOnly }

func (CargoCheckSharedServices) Label() string { return "cargo check shared services" }

func (s CargoCheckSharedServices) Run(ctx context.Context, st *bay.State) error {
	modes, sources, retry := st.ModeMap(), st.Sources, "bay dock"
	if st.Modes == nil {
		modes, sources, retry = st.Stack.Modes(), st.Stack.Checkout.Sources, "bay link"
	}
	list, err := providers(ctx, st.Workspace, modes, sources)
	if err != nil {
		return err
	}
	for _, p := range list {
		if _, err := runningIn(ctx, st, s, p, retry); err != nil {
			return err
		}
	}
	return nil
}
