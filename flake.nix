{
  description = "Composable stacks for worktrees";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;
      systems = [
        "aarch64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
      # The last release, which bay version prints: a flake does not see the tag of its commit. Bump it in the PR that
      # cuts a release: GoReleaser fails a tag that does not match it.
      release = "0.2.0";
      # The commit of the build, which bay version prints after a +: dirty when the tree has uncommitted changes. Empty
      # with no git metadata, and bay version prints the release alone then.
      revision = self.shortRev or self.dirtyShortRev or "";
      # The Go sources, plus the schema, docs and configs that the contract tests of internal/bay/config read.
      src = lib.fileset.toSource {
        root = ./.;
        fileset = lib.fileset.unions [
          ./go.mod
          ./go.sum
          ./cmd
          ./internal
          ./schema
          ./README.md
          ./docs/spec/examples.md
          ./.bay.yaml
          ./scenario/orbit/.bay.yaml
        ];
      };
      bay =
        pkgs:
        # go.mod asks for Go 1.27, newer than the default go of nixpkgs.
        (pkgs.buildGoModule.override { go = pkgs.go_1_27; }) {
          pname = "bay";
          # The version bay version prints, without the v.
          version = if revision == "" then release else "${release}+${revision}";
          inherit src;
          subPackages = [ "cmd/bay" ];
          # perl plays the Compose plugin in the engine tests, and the build sandbox has none of its own
          nativeCheckInputs = [
            pkgs.gitMinimal
            pkgs.perl
          ];
          # subPackages also limits checkPhase to cmd/bay: run the internal/ tests too.
          preCheck = ''
            unset subPackages
          '';
          # Update after each change to go.mod or go.sum: nix build prints the new hash.
          vendorHash = "sha256-93W4+xb41E9LzVNDWtNehcCnP1ibKLmQqxpbWwrNhhw=";
          env.CGO_ENABLED = 0;
          nativeBuildInputs = [ pkgs.installShellFiles ];
          # bay completion prints the script of each shell, which home-manager finds in share/ with no config.
          postInstall = lib.optionalString (pkgs.stdenv.buildPlatform.canExecute pkgs.stdenv.hostPlatform) ''
            installShellCompletion --cmd bay \
              --bash <($out/bin/bay completion bash) \
              --fish <($out/bin/bay completion fish) \
              --zsh <($out/bin/bay completion zsh)
          '';
          nativeInstallCheckInputs = [ pkgs.versionCheckHook ];
          doInstallCheck = true;
          versionCheckProgramArg = "version";
          ldflags = [
            "-s"
            "-w"
            "-X main.version=v${release}"
            "-X main.revision=${revision}"
          ];
          meta = {
            description = "Composable stacks for worktrees";
            homepage = "https://github.com/emaiax/bay";
            license = lib.licenses.mit;
            mainProgram = "bay";
            platforms = systems;
          };
        };
    in
    {
      packages = lib.genAttrs systems (
        system:
        let
          package = bay nixpkgs.legacyPackages.${system};
        in
        {
          bay = package;
          default = package;
        }
      );
    };
}
