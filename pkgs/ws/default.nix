{
  lib,
  buildGoModule,
}:
buildGoModule {
  pname = "ws";
  version = "0.1.0";

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.fileFilter (
      f: f.hasExt "go" || f.hasExt "lua" || f.name == "go.mod" || f.name == "go.sum"
    ) ./.;
  };

  vendorHash = "sha256-D9ayRTVSG/6i7LPG92t1NiYULHoSGKRz723IwPl3Ujc=";

  checkFlags = [ "-v" ];

  # The Go module is called workspace; the command is ws.
  postInstall = "mv $out/bin/workspace $out/bin/ws";

  meta = {
    description = "Sessions, worktrees and popups for Rex";
    mainProgram = "ws";
  };
}
