// Package steptest holds the fakes the tests of the step packages share
package steptest

import (
	"io"

	"github.com/emaiax/bay/internal/workflow/run"
)

// Lines is a console for tests: it records what a step logs, as "[label] line" or the plan line itself
type Lines []string

func (lines *Lines) Error(message string) { *lines = append(*lines, "error: "+message) }
func (lines *Lines) Warn(message string)  { *lines = append(*lines, "warn: "+message) }
func (lines *Lines) Info(message string)  { *lines = append(*lines, "info: "+message) }
func (lines *Lines) Debug(string)         {}
func (lines *Lines) Step(label, message string) {
	*lines = append(*lines, "["+label+"] "+run.Plain(message))
}
func (lines *Lines) List(string, string, string, []string) {}
func (lines *Lines) Close()                                {}
func (lines *Lines) Plan(plan ...string)                   { *lines = append(*lines, plan...) }
func (lines *Lines) Nest(string) (io.Writer, io.Writer, func()) {
	return io.Discard, io.Discard, func() {}
}
func (lines *Lines) Print(line string) error               { *lines = append(*lines, line); return nil }
func (lines *Lines) In() io.Reader                         { return nil }
func (lines *Lines) Tilde(path string) string              { return path }
func (lines *Lines) Command(string, string, string) func() { return func() {} }
