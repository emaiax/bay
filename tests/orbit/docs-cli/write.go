// Writes the section "Example with orbit" of each docs/cli/<command>.md from examples/<command>.md.tmpl, with the
// outputs that record.sh logged in DOCS_CLI_LOGS. Run it from the repo root. A template calls the funcs of funcs.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
)

type run struct {
	command  string
	output   []string
	exitCode int
}

// What changes on every recording for no reason the docs care about: container uptimes, start times, commit hashes,
// times of steps, the time of a warning of Compose.
const uptime = `Less than a second|About an? \w+|\d+ \w+`

var steadies = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`\bUp (?:` + uptime + `)`), "Up 30 seconds"},
	{regexp.MustCompile(`\bExited \((\d+)\) (?:` + uptime + `) ago`), "Exited (${1}) 30 seconds ago"},
	{regexp.MustCompile(`\(was [0-9a-fA-F]{7,40}\)`), "(was 1a2b3c4)"},
	{regexp.MustCompile(`^time="[^"]+"`), `time="2026-11-24T10:00:00-03:00"`},
	// The time of a line of bay events.
	{regexp.MustCompile(`^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d  `), "2026-11-24 10:00:00  "},
	// The lines of the steps off a terminal: the seconds since the start, and the time of an engine call.
	{regexp.MustCompile(`^( *\d+\.\ds  docker .*  )(?:\d+ms|\d+\.\ds)$`), "${1}50ms"},
	{regexp.MustCompile(`^ *\d+\.\ds  `), "  0.1s  "},
}

// steady replaces the first match of each pattern, never the later ones.
func steady(line string) string {
	for _, steadyLine := range steadies {
		if match := steadyLine.re.FindStringSubmatchIndex(line); match != nil {
			line = line[:match[0]] + string(steadyLine.re.ExpandString(nil, steadyLine.with, line, match)) + line[match[1]:]
		}
	}
	return line
}

var (
	runStart = regexp.MustCompile(`^\$ bay `)
	// composeLine is a line of docker compose off a terminal: a resource and its state, or a job that exited.
	composeLine = regexp.MustCompile(`^ (?:Container|Network|Volume) |^container \S+ exited \(\d+\)$`)
	exitLine    = regexp.MustCompile(`^\[exit (\d+)\]$`)
)

// runsIn reads the runs of a log: "$ bay <args>", the output, then "[exit <code>]". Lines between two runs are left out.
func runsIn(log string) ([]run, error) {
	data, err := os.ReadFile(filepath.Join(os.Getenv("DOCS_CLI_LOGS"), log+".log"))
	if err != nil {
		return nil, err
	}
	text := strings.TrimSuffix(string(data), "\n")
	var chunks [][]string
	for line := range strings.SplitSeq(text, "\n") {
		line = steady(strings.TrimSuffix(line, "\r"))
		if len(chunks) == 0 || runStart.MatchString(line) {
			chunks = append(chunks, nil)
		}
		chunks[len(chunks)-1] = append(chunks[len(chunks)-1], line)
	}
	var runs []run
	for _, lines := range chunks {
		for i, line := range lines {
			if match := exitLine.FindStringSubmatch(line); match != nil {
				code, _ := strconv.Atoi(match[1])
				runs = append(runs, run{strings.TrimPrefix(lines[0], "$ "), lines[1:i], code})
				break
			}
		}
	}
	return runs, nil
}

// option changes how example shows a run: which run of the command, the command line shown, or the lines kept.
type option struct {
	nth   int
	shown string
	cut   func([]string) []string
}

func find(runs []run, command string, opts []option) (run, error) {
	nth := 1
	for _, opt := range opts {
		if opt.nth > 0 {
			nth = opt.nth
		}
	}
	seen := 0
	for _, recorded := range runs {
		if recorded.command == command {
			if seen++; seen == nth {
				return recorded, nil
			}
		}
	}
	return run{}, fmt.Errorf("no run %d of %q", nth, command)
}

func funcs(runs []run) template.FuncMap {
	return template.FuncMap{
		"intro": func() string { return "The sandbox of `docs/cli/README.md`, section \"The orbit examples\"." },
		"exitCode": func(command string, opts ...option) (string, error) {
			recorded, err := find(runs, command, opts)
			return fmt.Sprintf("Exit code: %d.", recorded.exitCode), err
		},
		// The command and its output as a console block.
		"example": func(command string, opts ...option) (string, error) {
			recorded, err := find(runs, command, opts)
			if err != nil {
				return "", err
			}
			shown, output := command, recorded.output
			for _, opt := range opts {
				if opt.shown != "" {
					shown = opt.shown
				}
				if opt.cut != nil {
					output = opt.cut(output)
				}
			}
			body := strings.TrimRight(strings.Join(output, "\n"), "\n")
			return "```console\n$ " + shown + "\n" + body + "\n```", nil
		},
		"nth":   func(nth int) option { return option{nth: nth} },
		"shown": func(shown string) option { return option{shown: shown} },
		// Each stretch of docker compose lines becomes one "...".
		"composeLines": func() option {
			return option{cut: func(output []string) []string {
				var kept []string
				for i, line := range output {
					if !composeLine.MatchString(line) {
						kept = append(kept, line)
					} else if i == 0 || !composeLine.MatchString(output[i-1]) {
						kept = append(kept, "...")
					}
				}
				return kept
			}}
		},
		"lastLines": func(count int) option {
			return option{cut: func(output []string) []string { return output[max(0, len(output)-count):] }}
		},
		"keepLines": func(first, from int) option {
			return option{cut: func(output []string) []string {
				kept := append(append([]string{}, output[:min(first, len(output))]...), "...")
				return append(kept, output[min(from, len(output)):]...)
			}}
		},
		// The first line, then the lines whose first word is one of names.
		"firstLineAndServices": func(names ...string) option {
			return option{cut: func(output []string) []string {
				kept := append(append([]string{}, output[:min(1, len(output))]...), "...")
				for _, line := range output {
					if fields := strings.Fields(line); len(fields) > 0 && slices.Contains(names, fields[0]) {
						kept = append(kept, line)
					}
				}
				return kept
			}}
		},
	}
}

func write(tmplPath string, runs []run) error {
	command := strings.TrimSuffix(filepath.Base(tmplPath), ".md.tmpl")
	tmpl, err := template.New(filepath.Base(tmplPath)).Funcs(funcs(runs)).ParseFiles(tmplPath)
	if err != nil {
		return err
	}
	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, nil); err != nil {
		return err
	}
	path := filepath.Join("docs", "cli", command+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := string(data)
	const heading = "## Example with orbit\n"
	headingAt := strings.Index(text, heading)
	if headingAt < 0 {
		return fmt.Errorf("%s has no %q", path, strings.TrimSpace(heading))
	}
	start := headingAt + len(heading)
	stop := len(text)
	if nextHeading := strings.Index(text[start:], "\n## "); nextHeading >= 0 {
		stop = start + nextHeading
	}
	body := strings.TrimRight(rendered.String(), "\n")
	if err := os.WriteFile(path, []byte(text[:start]+"\n"+body+"\n"+text[stop:]), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote " + command)
	return nil
}

func main() {
	lifecycle, err := runsIn("1-lifecycle")
	if err == nil {
		var more []run
		more, err = runsIn("2-run-undock-prune")
		lifecycle = append(lifecycle, more...)
	}
	reset, errReset := runsIn("3-reset")
	if err == nil {
		err = errReset
	}
	templates, _ := filepath.Glob(filepath.Join("tests", "orbit", "docs-cli", "examples", "*.md.tmpl"))
	if err == nil && len(templates) == 0 {
		err = fmt.Errorf("no tests/orbit/docs-cli/examples/*.md.tmpl: run it from the repo root")
	}
	for _, page := range templates {
		if err != nil {
			break
		}
		runs := lifecycle
		if filepath.Base(page) == "reset.md.tmpl" {
			runs = reset
		}
		err = write(page, runs)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "docs-cli:", err)
		os.Exit(1)
	}
}
