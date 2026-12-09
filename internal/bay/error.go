// Package bay holds the records a command works with and bay.Error.
package bay

import (
	"context"
	"errors"
	"fmt"
)

// Error is a failure of a command that bay explains: the CLI prints it and exits 1.
type Error struct{ Message string }

func (bayErr Error) Error() string { return bayErr.Message }

// Errorf gives an Error with the message fmt.Sprintf gives.
func Errorf(format string, args ...any) error { return Error{Message: fmt.Sprintf(format, args...)} }

// Exit1 gives err as an Error, so the CLI exits 1 on what would be a config error. A cancel stays as it is.
func Exit1(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	return Error{Message: err.Error()}
}
