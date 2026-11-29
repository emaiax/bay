// Package bay holds the records a command works with and bay.Error.
package bay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Error is a failure of a command that bay explains: the CLI prints it and exits 1.
type Error struct{ Message string }

func (e Error) Error() string { return e.Message }

// Errorf gives an Error with the message fmt.Sprintf gives.
func Errorf(format string, args ...any) error { return Error{Message: fmt.Sprintf(format, args...)} }

// Puts writes line and a newline: a line that ends in one, as the override YAML or git status, gets no second one.
func Puts(w io.Writer, line string) error {
	if !strings.HasSuffix(line, "\n") {
		line += "\n"
	}
	_, err := io.WriteString(w, line)
	return err
}

// Exit1 gives err as an Error, so the CLI exits 1 on what would be a config error. A cancel stays as it is.
func Exit1(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	return Error{Message: err.Error()}
}
