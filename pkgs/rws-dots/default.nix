{
  lib,
  buildGoModule,
}:
buildGoModule {
  pname = "rws-dots";
  version = "0.1.0";

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.fileFilter (f: f.hasExt "go" || f.name == "go.mod" || f.name == "go.sum") ./.;
  };

  vendorHash = "sha256-FY21IyjM8/aO36diBnfr1ht9oMIMiXcDXQQGci65iQM=";

  checkFlags = [ "-v" ];

  meta = {
    description = "Personal Rex dotfiles extensions for rws (Reviews, Tasks, Theme/Mascot, SketchyBar attention, AeroSpace focus)";
    mainProgram = "rws-dots";
  };
}
