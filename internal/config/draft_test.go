package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The draft loads as a config, with a volume that would clash with a service under another id.
func TestDraft(t *testing.T) {
	draft := Draft("2024", "on", []string{"web-app", "web_app", "redis", "yes"}, []string{"db_data", "redis", "2024-01-01"}, []string{"pgdata"})
	path := filepath.Join(t.TempDir(), ".bay.yaml")
	if err := os.WriteFile(path, []byte(draft), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("%v\n%s", err, draft)
	}
	if cfg.Project != "2024" || cfg.Base != "on" || len(cfg.Cargo) != 7 {
		t.Errorf("project %q, base %q, %d items\n%s", cfg.Project, cfg.Base, len(cfg.Cargo), draft)
	}
	for _, want := range []string{"# yaml-language-server: $schema=" + SchemaURL, "  redis_volume:\n      name: redis\n",
		"\"yes\":\n      mode: fresh\n", "\"2024-01-01\":\n", "  web_app_service:\n      name: web_app\n", "# Left out, a volume with a name of its own that every worktree would share with main: pgdata\n"} {
		if !strings.Contains(draft, want) {
			t.Errorf("draft lacks %q:\n%s", want, draft)
		}
	}
}

func TestDraftWithNoCargoOrBase(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".bay.yaml")
	if err := os.WriteFile(path, []byte(Draft("shop", "", nil, nil, nil)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
}

func TestValidProject(t *testing.T) {
	for name, want := range map[string]bool{"shop": true, "my-shop": true, "my_shop": false, "My": false, "": false} {
		if got := ValidProject(name); got != want {
			t.Errorf("ValidProject(%q) = %v", name, got)
		}
	}
}
