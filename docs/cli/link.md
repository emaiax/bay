# bay link

`bay link [<branch> | <dock>]` connects the containers of main in mode `share`, and those an item shares from another dock, to the network of a worktree again. Run it after main or the source dock recreates one of them. Behavior: `docs/spec/commands.md`, section `bay link`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

After `bay start feat/warp-drive`, with every service of main still on the network:

```console
$ bay link feat/warp-drive
  0.1s  network    create             orbit-feat-warp-drive_bay already exists
  0.1s  docker     network connect    orbit-feat-warp-drive_bay terra  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay customs  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay comms  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay hangar  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay cartographer  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay archive  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-north  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-south  already connected
  0.1s  cargo      connect services   dock orbit-feat-warp-drive_bay to 18 services of main
```

Exit code: 0. Run it after a `docker compose up` in main, or in the dock an item shares from, recreates a service in mode `share`, such as `terra`: its line `docker network connect orbit-feat-warp-drive_bay terra` then ends with its time instead of `already connected`.
