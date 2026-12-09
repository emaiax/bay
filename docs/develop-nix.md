# Install and build bay with Nix

This guide installs bay from the flake of this repo, through `nix run` or home-manager, and builds the flake while working on bay. `bay version` prints `v<release>+<commit>`: `release` in `flake.nix` names the last release, since a flake does not see the tag of its commit. When this guide and `flake.nix` disagree, `flake.nix` wins.

## Install

```sh
nix run git+https://github.com/emaiax/bay -- version                          # expected: v<release>+<commit of main>
nix run 'git+https://github.com/emaiax/bay?ref=refs/tags/v0.1.0' -- version   # expected: v0.1.0+<commit of the tag>
```

To install it with home-manager, add the flake as an input, pass `inputs` to the home-manager module (through `extraSpecialArgs`, or `specialArgs` of nix-darwin or NixOS), and put its package in `home.packages`:

```nix
inputs.bay.url = "git+https://github.com/emaiax/bay";
# in the home-manager module
home.packages = [ inputs.bay.packages.${pkgs.stdenv.hostPlatform.system}.default ];
```

Then open a new shell and run `bay version`. Expected: `v<release>+<commit>`, the commit of the input in `flake.lock`.

The flake builds with `go_1_27` of nixpkgs-unstable: `nix eval --raw github:NixOS/nixpkgs/nixpkgs-unstable#go_1_27.version` prints `1.27.3` today. Set `inputs.bay.inputs.nixpkgs.follows = "nixpkgs"` only when your own nixpkgs has `go_1_27` too: on one without it, evaluation fails on the missing attribute (the exact message is unverified).

## Build while working on bay

`flake.nix` builds `cmd/bay` with Go 1.27 and runs the tests of every package. `just check` stays the gate, since it also runs `golangci-lint`.

1. Run `nix build`. Expected: `./result/bin/bay version` prints `v<release>+<commit>`, with `-dirty` when the tree has uncommitted changes. A flake in a git checkout sees only the files git tracks ([Nix manual](https://nix.dev/manual/nix/latest/command-ref/new-cli/nix3-flake#types)), so `git add` a new file first.
2. After a change to `go.mod` or `go.sum`, run `nix build`. Expected: `error: hash mismatch` with a `got:` line. Copy that hash into `vendorHash` in `flake.nix` and run `nix build` again. Expected: exit 0.
3. To try a branch in home-manager before pushing it, pass `--override-input bay git+file://<path of the worktree>` to the command that switches the config, `darwin-rebuild switch` or `home-manager switch`. A worktree in `.worktrees/` works as the path: `nix build git+file://$PWD` in one builds its commit. Expected: `bay version` prints the commit of that worktree, with `-dirty` when it has uncommitted changes. That `darwin-rebuild` passes `--override-input` on to Nix is unverified.
