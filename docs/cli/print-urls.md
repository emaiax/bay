# bay print-urls

`bay print-urls [<branch> | <dock>]` prints the URLs of a worktree, by service. Behavior: `docs/spec/commands.md`, section `bay print-urls`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

A worktree, dock 1:

```console
$ bay print-urls feat/warp-drive
dock: feat/warp-drive, host: feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524
```

Exit code: 0. Each line is one TCP port: the port of the container, then the URL on `BAY_HOST`. The worktree lists only the services it runs: those in mode `share` or `skip` run in main or not at all. A service shared from another dock prints with the port and the host of that dock. The containers can be down: the URLs come from the Compose files and the dock.

Main keeps the ports of the files, and lists every service, those that `feat/warp-drive` uses in mode `share` among them:

```console
$ bay print-urls develop
dock: develop (main), host: orbit.localhost

  archive            :9000   http://orbit.localhost:19000
                     :9001   http://orbit.localhost:19001
  barnard            :5432   http://orbit.localhost:15434
  barnard-outpost    :3000   http://orbit.localhost:13002
  blueprints-bridge  :6007   http://orbit.localhost:16007
  blueprints-portal  :6006   http://orbit.localhost:16006
  bridge             :8081   http://orbit.localhost:18081
  cartographer       :8089   http://orbit.localhost:18089
  comms              :1025   http://orbit.localhost:11025
                     :1080   http://orbit.localhost:11080
  courier-monitor    :8088   http://orbit.localhost:18088
  customs            :8085   http://orbit.localhost:18085
  fleet-monitor      :8087   http://orbit.localhost:18087
  gliese             :5432   http://orbit.localhost:15436
  gliese-outpost     :3000   http://orbit.localhost:13004
  hangar             :2222   http://orbit.localhost:12222
  launchpad          :6379   http://orbit.localhost:16379
  portal             :8080   http://orbit.localhost:18080
  proxima            :5432   http://orbit.localhost:15433
  proxima-outpost    :3000   http://orbit.localhost:13001
  relay              :4000   http://orbit.localhost:14000
  sirius             :5432   http://orbit.localhost:15435
  sirius-outpost     :3000   http://orbit.localhost:13003
  sol                :3000   http://orbit.localhost:13000
  survey-north       :7000   http://orbit.localhost:17000
                     :7100   http://orbit.localhost:17100
  survey-south       :7001   http://orbit.localhost:17001
                     :7101   http://orbit.localhost:17101
  terra              :5432   http://orbit.localhost:15432
  trappist           :5432   http://orbit.localhost:15437
  trappist-outpost   :3000   http://orbit.localhost:13005
```

Exit code: 0. A service with two ports, such as `survey-north`, names itself on the first line only.

The number of the dock names the same worktree as its branch, so `1` prints the URLs of `feat/warp-drive`:

```console
$ bay print-urls 1
dock: feat/warp-drive, host: feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524
```

Exit code: 0. Every command that takes a branch takes a dock too, and `0` is main.

## Entry

The Cobra command `print-urls` in `internal/cli` loads the `bay.Cargo` with the `cargo` method of `internal/cli/target.go` and prints the lines of `cli.urls`, with no workflow, as `bay env` does. With no TCP port, it logs `<BAY_PROJECT> publishes no TCP port`. Cobra registers it as `print-urls`.

## How a URL is built

```mermaid
flowchart LR
  compose["docker compose config<br/>of the worktree"] --> port["a TCP port of sol<br/>published 13000, container port 3000"]
  port --> shift["13000 plus the offset of the worktree"]
  shift --> url["http://feat-warp-drive.orbit.localhost:port"]
  compose --> source["a service shared from a dock"]
  source --> there["its port and host in that dock"]
  compose --> left["services in mode share from main or skip,<br/>and those at scale 0"]
  left -.->|"left out"| none(["no line"])
```


## What prints

No step runs. `cli.urls` prints `dock: <branch>, host: <BAY_HOST>`, with ` (main)` after the branch of main, then a blank line and one line per TCP port the worktree publishes, from `bay.Cargo.Links`. A service in mode `share` from main is not here. One shared from a dock is, with the port and the host of that dock, from `bay.Cargo.PortSources`.

## Types

| Type            | Used for                                                                                           |
| --------------- | -------------------------------------------------------------------------------------------------- |
| `bay.Cargo`     | `Links`: service, container port and URL, from the Compose files without the override and the dock |
| `cli.urls`      | The heading and one line per port                                                                  |
| `dock.Override` | `TCPPorts`, the TCP ports the worktree publishes, shifted by the dock                              |
