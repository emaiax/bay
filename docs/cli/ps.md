# bay ps

`bay ps [<branch> | <dock>] [--share]` lists the containers of a worktree, running or not. Behavior: `docs/spec/commands.md`, section `bay ps`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

A worktree that runs:

```console
$ bay ps feat/warp-drive
SERVICE      PROJECT                  STATE      STATUS
bridge       orbit-feat-warp-drive    running    Up 30 seconds
courier      orbit-feat-warp-drive    running    Up 30 seconds
fleet        orbit-feat-warp-drive    running    Up 30 seconds
launchpad    orbit-feat-warp-drive    running    Up 30 seconds
portal       orbit-feat-warp-drive    running    Up 30 seconds
probe        orbit-feat-warp-drive    exited     Exited (0) 30 seconds ago
relay        orbit-feat-warp-drive    running    Up 30 seconds
sol          orbit-feat-warp-drive    running    Up 30 seconds
```

Exit code: 0. `probe` is a job: it exited 0 and stays in the list, as a crashed service would.

With `--share`, the containers of main that `feat/warp-drive` uses in mode `share` come after its own:

```console
$ bay ps feat/warp-drive --share
SERVICE             PROJECT                  STATE      STATUS
bridge              orbit-feat-warp-drive    running    Up 30 seconds
courier             orbit-feat-warp-drive    running    Up 30 seconds
fleet               orbit-feat-warp-drive    running    Up 30 seconds
launchpad           orbit-feat-warp-drive    running    Up 30 seconds
portal              orbit-feat-warp-drive    running    Up 30 seconds
probe               orbit-feat-warp-drive    exited     Exited (0) 30 seconds ago
relay               orbit-feat-warp-drive    running    Up 30 seconds
sol                 orbit-feat-warp-drive    running    Up 30 seconds
archive             orbit                    running    Up 30 seconds
barnard             orbit                    running    Up 30 seconds (healthy)
barnard-outpost     orbit                    running    Up 30 seconds
cartographer        orbit                    running    Up 30 seconds
comms               orbit                    running    Up 30 seconds
customs             orbit                    running    Up 30 seconds
gliese              orbit                    running    Up 30 seconds (healthy)
gliese-outpost      orbit                    running    Up 30 seconds
hangar              orbit                    running    Up 30 seconds
proxima             orbit                    running    Up 30 seconds (healthy)
proxima-outpost     orbit                    running    Up 30 seconds
sirius              orbit                    running    Up 30 seconds (healthy)
sirius-outpost      orbit                    running    Up 30 seconds
survey-north        orbit                    running    Up 30 seconds
survey-south        orbit                    running    Up 30 seconds
terra               orbit                    running    Up 30 seconds (healthy)
trappist            orbit                    running    Up 30 seconds (healthy)
trappist-outpost    orbit                    running    Up 30 seconds
```

Exit code: 0. The six databases and the services of `infra` and `survey` are containers of main, in project `orbit`.

After `bay stop feat/warp-drive`:

```console
$ bay ps feat/warp-drive
SERVICE      PROJECT                  STATE     STATUS
bridge       orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
courier      orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
fleet        orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
launchpad    orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
portal       orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
probe        orbit-feat-warp-drive    exited    Exited (0) 30 seconds ago
relay        orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
sol          orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
```

Exit code: 0. A container the kernel killed for lack of memory shows `, out of memory` after its status, as in the summary of `bay start`.

A worktree with no container, such as a worktree from `bay dock` before `bay start`:

```console
$ bay ps feat/star-map
orbit-feat-star-map has no container
```

Exit code: 0.
