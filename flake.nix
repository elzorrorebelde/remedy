{
  description = "remedy — opinionated license header updater, without headaches!";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      # Single source of truth for the packaged version: keep it in sync with
      # the release tag (see README's Nix section).
      version = "1.3";

      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;

      pkgsFor =
        system:
        import nixpkgs {
          inherit system;
          overlays = [ self.overlays.default ];
        };
    in
    {
      # Lets NixOS users do `pkgs.remedy` after adding the overlay, or
      # `nixpkgs.overlays = [ inputs.remedy.overlays.default ]`.
      overlays.default = final: prev: {
        remedy = final.callPackage ./nix/package.nix {
          inherit version;
          src = self;
        };
      };

      packages = forAllSystems (
        system:
        let
          pkgs = pkgsFor system;
        in
        {
          inherit (pkgs) remedy;
          default = pkgs.remedy;
        }
      );

      apps = forAllSystems (system: {
        remedy = {
          type = "app";
          program = "${self.packages.${system}.remedy}/bin/remedy";
          meta.description = "Run remedy against the repository in the current directory";
        };
        default = self.apps.${system}.remedy;
      });

      checks = forAllSystems (system: {
        inherit (self.packages.${system}) remedy;
      });

      # `nix develop` gives a Go toolchain with mockery (used by `make gen-mocks`),
      # mirroring devenv.nix.
      devShells = forAllSystems (
        system:
        let
          pkgs = pkgsFor system;
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go
              gnumake
              go-mockery
            ];
          };
        }
      );

      formatter = forAllSystems (system: (pkgsFor system).nixfmt);
    };
}
