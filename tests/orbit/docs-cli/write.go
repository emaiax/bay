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
	{regexp.MustCompile(` containers up in (?:\d+m)?\d+s\b`), " containers up in 10s"},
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
	for _, s := range steadies {
		if m := s.re.FindStringSubmatchIndex(line); m != nil {
			line = line[:m[0]] + string(s.re.ExpandString(nil, s.with, line, m)) + line[m[1]:]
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
			if m := exitLine.FindStringSubmatch(line); m != nil {
				code, _ := strconv.Atoi(m[1])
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
	for _, o := range opts {
		if o.nth > 0 {
			nth = o.nth
		}
	}
	seen := 0
	for _, r := range runs {
		if r.command == command {
			if seen++; seen == nth {
				return r, nil
			}
		}
	}
	return run{}, fmt.Errorf("no run %d of %q", nth, command)
}

func funcs(runs []run) template.FuncMap {
	return template.FuncMap{
		"intro": func() string { return "The sandbox of `docs/cli/README.md`, section \"The orbit examples\"." },
		"exitCode": func(command string, opts ...option) (string, error) {
			r, err := find(runs, command, opts)
			return fmt.Sprintf("Exit code: %d.", r.exitCode), err
		},
		// The command and its output as a console block.
		"example": func(command string, opts ...option) (string, error) {
			r, err := find(runs, command, opts)
			if err != nil {
				return "", err
			}
			shown, output := command, r.output
			for _, o := range opts {
				if o.shown != "" {
					shown = o.shown
				}
				if o.cut != nil {
					output = o.cut(output)
				}
			}
			body := strings.TrimRight(strings.Join(output, "\n"), "\n")
			return "```console\n$ " + shown + "\n" + body + "\n```", nil
		},
		"nth":   func(n int) option { return option{nth: n} },
		"shown": func(s string) option { return option{shown: s} },
		// Each stretch of docker compose lines becomes one "...".
		"composeLines": func() option {
			return option{cut: func(output []string) []string {
				var kept []string
				for i, l := range output {
					if !composeLine.MatchString(l) {
						kept = append(kept, l)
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
				for _, l := range output {
					if f := strings.Fields(l); len(f) > 0 && slices.Contains(names, f[0]) {
						kept = append(kept, l)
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
	at := strings.Index(text, heading)
	if at < 0 {
		return fmt.Errorf("%s has no %q", path, strings.TrimSpace(heading))
	}
	start := at + len(heading)
	stop := len(text)
	if i := strings.Index(text[start:], "\n## "); i >= 0 {
		stop = start + i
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
	for _, t := range templates {
		if err != nil {
			break
		}
		runs := lifecycle
		if filepath.Base(t) == "reset.md.tmpl" {
			runs = reset
		}
		err = write(t, runs)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "docs-cli:", err)
		os.Exit(1)
	}
}
