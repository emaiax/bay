package workflow

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// cargo copy volumes says how many volumes it copied from main and how many fresh ones compose up creates, then names
// each one on its own line. A volume in mode share is external, and one that Docker has already is not created.
func TestCargoCopyVolumesNamesCopiedAndFresh(t *testing.T) {
	cases := []struct {
		name, modes string
		have        []string
		want        []string
	}{
		{"copied and fresh", "    data: {mode: copy}\n", []string{"shop_data"}, []string{"1 copied from main, 2 fresh that compose up creates",
			"stop 1 container of main during the copy", "[stopped] shop-db-1", "[copied] data", "start 1 container of main again",
			"[running] shop-db-1", "[fresh] cache", "[fresh] logs"}},
		{"copied alone", "    data: {mode: copy}\n", []string{"shop_data", "shop-feat-x_cache", "shop-feat-x_logs"},
			[]string{"1 copied from main", "stop 1 container of main during the copy", "[stopped] shop-db-1", "[copied] data",
				"start 1 container of main again", "[running] shop-db-1"}},
		{"fresh alone", "    data: {mode: share}\n", nil, []string{"2 fresh that compose up creates", "[fresh] cache",
			"[fresh] logs"}},
		{"none", "    data: {mode: share}\n", []string{"shop-feat-x_cache", "shop-feat-x_logs"}, []string{"skip: no volume"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n"+test.modes+"  services:", 1)
			volumes := func(project, data string) string {
				return `{"name": "` + project + `", "services": {"web": {}, "db": {"volumes": [{"type": "volume", "source": "data"}]}},
					"volumes": {"cache": {"name": "` + project + `_cache"}, "logs": {"name": "` + project + `_logs"}, ` + data + `}}`
			}
			// As Dock.Compose reads it, with no override: a volume in mode share is not external there.
			worktreeData := `"data": {"name": "shop-feat-x_data"}`
			state, fake, lines := shopWith(t, cfg, nil, nil)
			fake.Configs["shop"] = volumes("shop", `"data": {"name": "shop_data"}`)
			fake.Configs["shop-feat-x"] = volumes("shop-feat-x", worktreeData)
			fake.VolumeList = append([]string{"shop_data"}, test.have...)
			if err := DockCreate.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, line := range lines.lines {
				if after, ok := strings.CutPrefix(line, "[cargo copy volumes] "); ok {
					got = append(got, after)
				}
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("copy volumes logged %q, want %q", got, test.want)
			}
		})
	}
}

// The fresh volumes only inform: when bay cannot list them, the dock goes on and the step skips.
func TestCargoCopyVolumesGoesOnWithoutTheFreshOnes(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    data: {mode: fresh}\n  services:", 1)
	state, fake, lines := shopWith(t, cfg, nil, nil)
	fake.Configs["shop"] = `{"name": "shop", "services": {"web": {}}, "volumes": {"data": {"name": "shop_data"}}}`
	fake.Configs["shop-feat-x"] = `{"name": "shop-feat-x", "services": {"web": {}}, "volumes": {"data": {"name": "shop-feat-x_data"}}}`
	fake.Fail = map[string]error{"Volumes": errors.New("docker volume ls: boom")}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if !lines.has("[cargo copy volumes] skip: no volume") {
		t.Errorf("log lacks the skip:\n%s", strings.Join(lines.lines, "\n"))
	}
}

// A volume list that cannot be read stops the dock when a volume is in mode copy: bay cannot tell whether main has it.
func TestCargoCopyVolumesStopsWhenItCannotListTheCopies(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    data: {mode: copy}\n  services:", 1)
	state, fake, _ := shopWith(t, cfg, nil, nil)
	fake.Configs["shop"] = `{"name": "shop", "services": {"web": {}}, "volumes": {"data": {"name": "shop_data"}}}`
	fake.Configs["shop-feat-x"] = `{"name": "shop-feat-x", "services": {"web": {}}, "volumes": {"data": {"name": "shop-feat-x_data"}}}`
	boom := errors.New("docker volume ls: boom")
	fake.Fail = map[string]error{"Volumes": boom}
	err := DockCreate.Run(t.Context(), state)
	// CleanupHint adds the cleanup command to the message.
	if err == nil || !strings.Contains(err.Error(), boom.Error()) {
		t.Fatalf("dock = %v, want %v", err, boom)
	}
	for _, call := range mutations(fake.Calls) {
		if strings.HasPrefix(call, "Stop") || strings.HasPrefix(call, "CopyVolume") {
			t.Errorf("dock ran %s after the volume list failed", call)
		}
	}
}
