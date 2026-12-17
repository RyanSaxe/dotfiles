# rws CLI built from RyanSaxe/rex-workspace, pinned by flake.lock.
{
  buildGoModule,
  src,
}:
buildGoModule {
  pname = "rws";
  version = "0.3.0";
  inherit src;

  subPackages = [ "cmd/rws" ];

  vendorHash = "sha256-5/xeGFMbd/eXbcXqUoW8crgnL1BeDd9Vb+Yd3SWt3PE=";

  # Upstream CI runs the full Go test suite; skip git/rex integration tests in the Nix sandbox.
  doCheck = false;

  meta = {
    description = "Rex workspace manager: worktrees, coding agents, and fuzzy popups";
    mainProgram = "rws";
  };
}
