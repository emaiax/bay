package cli

import (
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

// The argv bay exec runs for each command after --.
func TestExecArgv(t *testing.T) {
	cases := []struct{ in, want []string }{
		{[]string{"sh", "-c", "echo $X"}, []string{"sh", "-c", "echo $X"}},
		{[]string{"printf %s a"}, []string{"printf", "%s", "a"}},
		{[]string{"echo hi $BAY_HOST"}, []string{"/bin/sh", "-c", "echo hi $BAY_HOST"}},
		{[]string{"exit 3"}, []string{"/bin/sh", "-c", "exit 3"}},
		{[]string{"A=1 env"}, []string{"/bin/sh", "-c", "A=1 env"}},
		{[]string{"ls | wc"}, []string{"/bin/sh", "-c", "ls | wc"}},
		{[]string{"bin/x=y arg"}, []string{"bin/x=y", "arg"}},
		{[]string{"printf %s:\f a"}, []string{"printf", "%s:\f", "a"}},
		{[]string{"  "}, nil},
	}
	for _, test := range cases {
		if got := execArgv(test.in); !slices.Equal(got, test.want) {
			t.Errorf("execArgv(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestLookPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tool"), nil, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plain"), nil, 0o666); err != nil {
		t.Fatal(err)
	}
	if got, err := lookPath("tool", "/nowhere:"+dir); err != nil || got != filepath.Join(dir, "tool") {
		t.Errorf("lookPath(tool) = %q, %v", got, err)
	}
	if _, err := lookPath("plain", dir); err != syscall.ENOENT {
		t.Errorf("lookPath(plain) = %v", err)
	}
	if got := strerror(syscall.ENOENT); got != "No such file or directory" {
		t.Errorf("strerror = %q", got)
	}
}
