package run

import "io"

// Console is the terminal of a command, which cli.Log is: the log, the output of the tools a step runs, the lines of
// data bay prints, and the input the hooks read
type Console interface {
	Error(message string)
	Warn(message string)
	Info(message string)
	Debug(message string)
	Step(label, message string)
	// List logs a step that acts on several items: the summary, then each item with prefix cut off
	List(label, summary, prefix string, items []string)
	Close()
	Plan(lines ...string)
	// Nest gives where a tool that a step runs writes its output and its errors, and done ends it. In the log both go
	// under the step label, one stream, so their lines keep their order. Under --quiet they are the output and the
	// error stream of bay as is
	Nest(label string) (out, errs io.Writer, done func())
	// Print writes a line of data on the output at every level, --quiet included, unlike Info. Its error stops a
	// command whose output is gone, as a closed pipe
	Print(line string) error
	// In is the input of bay, which the hooks read
	In() io.Reader
	// Tilde writes the home directory of a path as ~, as a shell prints it, for a log line
	Tilde(path string) string
	// Command shows a command that the step label runs as a process of the step, its output under it, and gives what
	// ends it, which adds its time
	Command(label, item, command string) (end func())
}
