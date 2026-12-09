# Config schema, version 1

`schema/v1/config.json` is the JSON Schema of the config that bay reads, written by hand. `docs/spec/config.md` says what each key does. When the schema and bay disagree outside the table of `docs/spec/config.md`, `internal/config/contract_test.go` fails: fix the schema or bay in the same PR.

To try it in an editor with the YAML language server, put this line at the top of a config:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/emaiax/bay/main/schema/v1/config.json
```

## Keys

| Key              | Value                                                                                                                        |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `version`        | `1`                                                                                                                          |
| `project`        | A DNS label: the prefix of the Compose project and of the host                                                               |
| `base`           | Base of each new branch, as `origin/<base>`. Default `origin/HEAD`                                                           |
| `engine`         | `docker`, the default and the only one                                                                                       |
| `verbosity`      | `info`, the default, `error` or `debug`                                                                                      |
| `ports`          | `offset`, `hash`, the default, or `step`, and `step`, a positive integer, 10 by default                                      |
| `cargo.files`    | Items with modes `share` (link) and `copy`. A copy with `dotenv: true` is a dotenv file filled for the worktree, with `vars` |
| `cargo.volumes`  | Items with modes `share`, `copy` and `fresh`                                                                                 |
| `cargo.services` | Items with modes `share`, `fresh` and `skip`                                                                                 |

An item of `cargo.files`, `cargo.volumes` or `cargo.services` has `mode`, and optionally `name`, one string, or `names`, a list of items that change together, plus `ask`, `before` and `after`. With neither name nor names, the id is the name. `before` and `after` map each mode the item can get to its commands. A file may also have `dotenv: true`, with mode `copy` and no `ask`, and then `vars` and `host`. `mode` is what `--yes` takes, and must be in `ask` when `ask` is set. A `name` in `cargo.files` is a file or a glob, never a directory: `priv/localize/**/*`, not `priv/localize`.

## What only bay checks

A schema validates one value at a time, so bay still checks:

- A name in two items, or twice in one item once cleaned, such as `a` and `./a`.
- Two ids that give the same `BAY_INHERIT_` variable.
- A `name` that is a directory in main. The schema rejects the spellings it can see, such as `a/` and `a/.`.
- A glob that matches a Compose override, such as `*override.yml`.
- `version: 1.0`, which JSON Schema counts as the integer 1.
- A path with a `..` segment that stays inside the repo, such as `a/../b`: the schema rejects it, bay accepts it.

## Examples

`docs/spec/examples.md` has two whole configs, and the README shows `scenario/orbit/.bay.yaml`. `internal/config/contract_test.go` checks each of them against this schema.
