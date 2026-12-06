{
  description = "Saxo Bank transactions and cash balances into Ghostfolio";
  inputs = {
    systems.url = "github:nix-systems/default-linux";
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";
  };
  outputs =
    { systems, nixpkgs, ... }:
    let
      eachSystem = f: nixpkgs.lib.genAttrs (import systems) (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = eachSystem (pkgs: rec {
        saxo-sync = pkgs.callPackage ./package.nix { };
        default = saxo-sync;
      });
      # The package build runs the tests
      checks = eachSystem (pkgs: {
        saxo-sync = pkgs.callPackage ./package.nix { };
      });
      formatter = eachSystem (pkgs: pkgs.nixfmt);
    };
}
