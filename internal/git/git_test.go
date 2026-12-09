package git

import (
	"errors"
	"testing"
)

func TestRunFailureIsError(t *testing.T) {
	_, err := In(gitRepo(t)).Run(t.Context(), "rev-parse", "--verify", "-q", "nope")

	var failed Error
	if !errors.As(err, &failed) {
		t.Fatalf("Run = %v, want a Error", err)
	}

	if failed.Result.Code != 1 || err.Error() != "git rev-parse --verify -q nope: " {
		t.Errorf("Error = %+v, %q", failed.Result, err)
	}
}
