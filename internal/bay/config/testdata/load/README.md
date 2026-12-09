# Config fixtures

Each `<name>.yaml` or `<name>.json` is a config file, and `<name>.golden` is what `config.Load` gives for it: `ok` and the built config as JSON, or `error` and the message, with the path of the file as `<path>`. `TestLoad` in `load_test.go` loads each fixture and must get the same. The `spec-*` and `schema-*` cases cover the rules of `docs/spec/config.md` and `schema/v1/config.json`, and the `yaml-*` and `json-*` cases cover order, YAML 1.1 and types.

To add a case, write the fixture, then write its golden with `just test ./internal/bay/config/ -run TestLoad -update`. Expected: `ok`, and a new `<name>.golden`. Run the same command after a change to what `config.Load` gives, and read the diff of `testdata/load/` before you commit it: a golden is the spec of that config, so an update that nobody meant is a bug.
