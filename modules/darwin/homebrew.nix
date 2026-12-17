# Homebrew installs the apps nixpkgs has no Mac build of, or whose vendor
# ships them through Homebrew. A Mac switch installs what's listed here
# and leaves every other formula and cask as it is.
{ config, lib, ... }:
let
  cfg = config.dotfiles;
  has = role: lib.elem role cfg.roles;
  rexMac = if cfg.rex.enable != null then cfg.rex.enable else has "gui";
in
lib.mkIf (has "base" || has "gui" || rexMac) {
  homebrew = {
    enable = true;
    inherit (cfg) user;
    onActivation.cleanup = "none";
    casks =
      lib.optionals (has "base") [
        # OpenAI's cask, which offers its own upgrades.
        "codex"
      ]
      # Its config is config/karabiner, linked by modules/home/karabiner.nix.
      ++ lib.optional (has "gui") "karabiner-elements"
      # Rex's macOS app (auto-updates via Sparkle; config is modules/home/rex.nix).
      ++ lib.optional rexMac "rex-app";
  };
}
