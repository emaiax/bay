package network

import (
	"errors"
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/steptest"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
)

// A container that still names a removed network cannot start, so each bay network that is gone comes off the
// containers of the project before an up. A network bay did not name stays
func TestDisconnectMissing(t *testing.T) {
	gone := map[string][]string{"shop-feat-x_bay": {"shop-db-1"}, "shop-feat-y_bay": {"shop-db-1", "shop-s3-1"},
		"vpn": {"shop-db-1"}}
	cases := []struct {
		name    string
		missing map[string][]string
		dryRun  bool
		fail    error
		calls   []string
		log     []string
		err     string
	}{
		{"none", nil, false, nil, []string{"MissingNetworks shop"}, nil, "unchanged"},
		{"gone", gone, false, nil, []string{"MissingNetworks shop", "Disconnect shop-feat-x_bay shop-db-1",
			"Disconnect shop-feat-y_bay shop-db-1", "Disconnect shop-feat-y_bay shop-s3-1"},
			[]string{"[network disconnect missing] 1 container from shop-feat-x_bay, which no longer exists",
				"[network disconnect missing] 2 containers from shop-feat-y_bay, which no longer exists"}, ""},
		{"dry run", gone, true, nil, []string{"MissingNetworks shop"}, []string{
			"would disconnect shop-db-1 from shop-feat-x_bay, which no longer exists",
			"would disconnect shop-db-1 from shop-feat-y_bay, which no longer exists",
			"would disconnect shop-s3-1 from shop-feat-y_bay, which no longer exists"}, ""},
		{"disconnect fails", gone, false, errors.New("daemon down"), []string{"MissingNetworks shop",
			"Disconnect shop-feat-x_bay shop-db-1"}, nil, "daemon down"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fake := &enginetest.Fake{Missing: map[string]map[string][]string{"shop": test.missing},
				Fail: map[string]error{"Disconnect": test.fail}}
			log := &steptest.Lines{}
			hangar := &bay.Hangar{Config: config.Config{Project: "shop"}, Engine: fake}
			state := &run.State{Hangar: hangar, Console: log, Cargo: bay.Cargo{Hangar: hangar, Dock: bay.Dock{}}}
			state.DryRun, state.Label = test.dryRun, DisconnectMissing.Label
			call := DisconnectMissing.Run
			if test.dryRun {
				call = DisconnectMissing.Plan
			}
			got := ""
			if err := call(t.Context(), state); err != nil {
				got = err.Error()
			}
			if got != test.err || !slices.Equal(fake.Calls, test.calls) || !slices.Equal(*log, test.log) {
				t.Errorf("err = %q, want %q\ncalls = %q, want %q\nlog = %q, want %q", got, test.err, fake.Calls, test.calls,
					*log, test.log)
			}
		})
	}
}
