package step

import (
	"errors"
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/worktree"
)

// A container that still names a removed network cannot start, so each bay network that is gone comes off the
// containers of the project before an up. A network bay did not name stays.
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
		{"none", nil, false, nil, []string{"MissingNetworks shop"}, nil, ""},
		{"gone", gone, false, nil, []string{"MissingNetworks shop", "Disconnect shop-feat-x_bay shop-db-1",
			"Disconnect shop-feat-y_bay shop-db-1", "Disconnect shop-feat-y_bay shop-s3-1"},
			[]string{"[containers start] disconnect 1 container from shop-feat-x_bay, which no longer exists",
				"[containers start] disconnect 2 containers from shop-feat-y_bay, which no longer exists"}, ""},
		{"dry run", gone, true, nil, []string{"MissingNetworks shop"}, []string{
			"would disconnect shop-db-1 from shop-feat-x_bay, which no longer exists",
			"would disconnect shop-db-1 from shop-feat-y_bay, which no longer exists",
			"would disconnect shop-s3-1 from shop-feat-y_bay, which no longer exists"}, ""},
		{"disconnect fails", gone, false, errors.New("daemon down"), []string{"MissingNetworks shop",
			"Disconnect shop-feat-x_bay shop-db-1"}, nil, "daemon down"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &enginetest.Fake{Missing: map[string]map[string][]string{"shop": tc.missing},
				Fail: map[string]error{"Disconnect": tc.fail}}
			log := &lines{}
			ws := &bay.Workspace{Config: config.Config{Project: "shop"}, Engine: fake, Log: log}
			st := &bay.State{Workspace: ws, Stack: bay.Stack{Workspace: ws, Checkout: worktree.Checkout{}}}
			st.DryRun = tc.dryRun
			err := disconnectMissing(t.Context(), st, ContainersStart{}, "shop")
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.err || !slices.Equal(fake.Calls, tc.calls) || !slices.Equal(*log, tc.log) {
				t.Errorf("err = %q, want %q\ncalls = %q, want %q\nlog = %q, want %q", got, tc.err, fake.Calls, tc.calls,
					*log, tc.log)
			}
		})
	}
}
