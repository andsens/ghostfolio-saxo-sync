# The saxo-sync binary: Go's standard library only, static. buildGoModule runs `go test` in its check phase.
{ lib, buildGoModule }:
buildGoModule {
  pname = "saxo-sync";
  version = "0.1.0";
  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./go.mod
      (lib.fileset.fileFilter (file: file.hasExt "go") ./.)
    ];
  };
  subPackages = [ "cmd/saxo-sync" ];
  vendorHash = null;
  env.CGO_ENABLED = 0;
  ldflags = [
    "-s"
    "-w"
  ];
  meta.mainProgram = "saxo-sync";
}
