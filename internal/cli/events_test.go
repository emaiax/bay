package cli

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emaiax/bay/internal/engine"
)

// bay events prints the events of the project of the worktree only, one line each in local time, and passes --since
// and --until to the engine. main is the project shop: shop-feat-x and its volumes are not.
func TestEvents(t *testing.T) {
	// time.Local is loaded once per process, so TZ would come too late.
	local := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = local })
	main, worktreePath := shop(t)
	now := time.Date(2026, 11, 25, 0, 26, 32, 0, time.UTC)
	fake := shopFake()
	fake.EventList = []engine.Event{
		{Time: now, Type: "volume", Action: "destroy", Name: "shop_db_data"},
		{Time: now, Type: "volume", Action: "destroy", Name: "shop-feat-x_db_data"},
		{Time: now, Type: "container", Action: "die", Name: "shop-db-1",
			Attributes: map[string]string{"com.docker.compose.project": "shop", "exitCode": "137"}},
		{Time: now, Type: "container", Action: "kill", Name: "shop-feat-x-web-1",
			Attributes: map[string]string{"com.docker.compose.project": "shop-feat-x", "signal": "15"}},
		{Time: now, Type: "network", Action: "disconnect", Name: "shop-feat-x_bay"},
		{Time: now, Type: "container", Action: "exec_start: /bin/sh -c true", Name: "shop-web-1",
			Attributes: map[string]string{"com.docker.compose.project": "shop"}},
		{Time: now, Type: "container", Action: "health_status: unhealthy", Name: "shop-web-1",
			Attributes: map[string]string{"com.docker.compose.project": "shop"}},
	}
	code, out, errOut := runShop(t, main, fake, "events", "--since", "1h", "--until", "0s")
	want := "2026-11-25 00:26:32  volume     destroy        shop_db_data\n" +
		"2026-11-25 00:26:32  container  die            shop-db-1  exit 137\n" +
		"2026-11-25 00:26:32  container  health_status: unhealthy  shop-web-1\n"
	if code != 0 || out != want {
		t.Errorf("main: code %d, stderr %q, out:\n%s\nwant:\n%s", code, errOut, out, want)
	}
	if !slices.Contains(fake.Calls, "Events 1h 0s") {
		t.Errorf("calls = %v", fake.Calls)
	}
	code, out, _ = runShop(t, worktreePath, fake, "events")
	want = "2026-11-25 00:26:32  volume     destroy        shop-feat-x_db_data\n" +
		"2026-11-25 00:26:32  container  kill           shop-feat-x-web-1  signal 15\n" +
		"2026-11-25 00:26:32  network    disconnect     shop-feat-x_bay\n"
	if code != 0 || out != want {
		t.Errorf("worktree: code %d, out:\n%s\nwant:\n%s", code, out, want)
	}
	if fake.Calls[len(fake.Calls)-1] != "Events" {
		t.Errorf("calls = %v", fake.Calls)
	}
}

// An empty --since or --until is wrong usage, not a window left out: a script with an unset variable would wait forever.
func TestEventsEmptyWindow(t *testing.T) {
	main, _ := shop(t)
	for _, flag := range []string{"--since=", "--until="} {
		code, _, errOut := runShop(t, main, shopFake(), "events", flag)
		if code != 2 || !strings.Contains(errOut, "needs a time") {
			t.Errorf("%s: code %d, stderr %q", flag, code, errOut)
		}
	}
}
