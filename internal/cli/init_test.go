package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/engine/enginetest"
)

// plainRepo is a repo with no config of bay, whose Compose project has two services and a volume.
func plainRepo(t *testing.T) (string, *enginetest.Fake) {
	t.Helper()
	main, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "first"}} {
		cmd := exec.Command("git", append([]string{"-C", main, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return main, &enginetest.Fake{Configs: map[string]string{"": `{"name": "shop", "services": {"web": {}, "db": {}},
		"volumes": {"db_data": {"name": "shop_db_data"}, "pg": {"name": "pg"}, "ext": {"name": "shop_ext", "external": true}}}`}}
}

func TestInit(t *testing.T) {
	main, fake := plainRepo(t)
	code, out, errOut := runShop(t, main, fake, "init", "--dry-run")
	if code != 0 || !strings.Contains(out, "project: shop\n") || !strings.Contains(out, "main: pg, ext\n") || !strings.Contains(out, "  db_data:\n      mode: fresh\n") {
		t.Fatalf("init --dry-run = %d\n%s\nerr %s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(main, ".bay.yaml")); err == nil {
		t.Error("--dry-run wrote .bay.yaml")
	}
	code, out, errOut = runShop(t, main, fake, "init")
	if code != 0 || !strings.HasPrefix(out, "wrote "+filepath.Join(main, ".bay.yaml")+": 2 services and 1 volumes") {
		t.Fatalf("init = %d\n%s\nerr %s", code, out, errOut)
	}
	// The draft is a config bay reads.
	if code, _, errOut := runShop(t, main, fake, "ls"); code != 0 {
		t.Errorf("ls with the draft = %d, err %s", code, errOut)
	}
	code, _, errOut = runShop(t, main, fake, "init", "--global")
	if code != 1 || !strings.Contains(errOut, "a config exists already: "+filepath.Join(main, ".bay.yaml")) {
		t.Errorf("init over a config = %d, err %s", code, errOut)
	}
}

// A Compose project that is no DNS label stops init, since bay would run main under another name.
func TestInitRefusesAProjectThatIsNoLabel(t *testing.T) {
	main, fake := plainRepo(t)
	fake.Configs[""] = `{"name": "my_shop", "services": {"web": {}}}`
	code, _, errOut := runShop(t, main, fake, "init")
	if code != 1 || !strings.Contains(errOut, `the Compose project of main is "my_shop"`) || !strings.Contains(errOut, "such as my-shop") {
		t.Errorf("init = %d, err %s", code, errOut)
	}
}

func TestInitGlobal(t *testing.T) {
	main, fake := plainRepo(t)
	cliDeps, out, errOut := deps(t)
	cliDeps.Cwd, cliDeps.Engine = main, fake
	if code := Run(t.Context(), []string{"init", "--global"}, cliDeps); code != 0 {
		t.Fatalf("init --global = %d\n%s\nerr %s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(cliDeps.Home, ".config", "bay", filepath.Base(main)+".yaml")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(main, ".bay.yaml")); err == nil {
		t.Error("--global wrote .bay.yaml")
	}
}
