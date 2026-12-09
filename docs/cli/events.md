# bay events

`bay events [<branch> | <dock>] [--since <time>] [--until <time>]` prints what Docker did to the containers, volumes and networks of a worktree, one line per event. Behavior: `docs/spec/commands.md`, section `bay events`.

It runs no workflow and no step: one `docker events` call, which gives every container, volume and network event of the host, and bay keeps those of the project of the worktree.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

The 30 seconds of a worktree up to right after `bay stop feat/warp-drive`. They start with the `docker stop` of `sol` that the script runs by hand just before, so a crashed service shows up the same way:

```console
$ bay events feat/warp-drive --since 30s --until 0s
2026-11-24 10:00:00  container  kill           orbit-feat-warp-drive-sol-1  signal 15
2026-11-24 10:00:00  network    disconnect     orbit-feat-warp-drive_bay
2026-11-24 10:00:00  network    disconnect     orbit-feat-warp-drive_default
2026-11-24 10:00:00  container  stop           orbit-feat-warp-drive-sol-1
2026-11-24 10:00:00  container  die            orbit-feat-warp-drive-sol-1  exit 143
2026-11-24 10:00:00  container  kill           orbit-feat-warp-drive-courier-1  signal 15
2026-11-24 10:00:00  container  kill           orbit-feat-warp-drive-portal-1  signal 15
2026-11-24 10:00:00  container  kill           orbit-feat-warp-drive-bridge-1  signal 15
2026-11-24 10:00:00  container  kill           orbit-feat-warp-drive-relay-1  signal 15
2026-11-24 10:00:00  network    disconnect     orbit-feat-warp-drive_bay
2026-11-24 10:00:00  network    disconnect     orbit-feat-warp-drive_default
2026-11-24 10:00:00  container  stop           orbit-feat-warp-drive-bridge-1
...
```

Exit code: 0. The events of main in those 30 seconds are left out, and the order of events that Compose starts at once changes from run to run. Without `--until`, `bay events` waits for more until Ctrl-C. A worktree that `bay undock` took down has no dock, so `bay events` cannot name it: watch its events from before, or from main.
