# CLI goldens

Each case is `<name>.out`, `<name>.err` and `<name>.code`: what `cli.Run` prints and returns with the arguments that `cli_test.go` lists for that name, from an empty directory outside any git repo, with stdin from `/dev/null` and a terminal width of 80. `TestRunMatchesTheGoldens` runs each case and must get the same bytes and code.

To add a case, add its name and arguments to `goldenCases` in `cli_test.go`, then write its files with `just test ./internal/cli/ -run TestRunMatchesTheGoldens -update`. Expected: `ok`, and three new files under `testdata/golden/`. Run the same command after a change to what bay prints, and read the diff of `testdata/golden/` before you commit it: a golden is the spec of that output, so an update that nobody meant is a bug.
