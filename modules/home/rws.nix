# rws (from RyanSaxe/rex-workspace), its configuration and review layout, and on
# macOS the personal rws-dots extension driving Reviews, Tasks, Theme/Mascot,
# SketchyBar's A/R/T indicators, and AeroSpace focus jumps.
{
  config,
  lib,
  pkgs,
  inputs,
  ...
}:
let
  cfg = config.dotfiles;
  rws = pkgs.callPackage ../../pkgs/rws { src = inputs.rex-workspace; };
  rwsDots = pkgs.callPackage ../../pkgs/rws-dots { };
  has = role: lib.elem role cfg.roles;
in
lib.mkMerge [
  (lib.mkIf (has "base") {
    home.packages = [ rws ];
    xdg.configFile."rws/config.toml".source = (pkgs.formats.toml { }).generate "rws-config.toml" {
      agent = cfg.ws.agent;
      open_as = cfg.ws.openAs;
      file_preview = "bat --color=always --style=numbers --line-range=:500 {file}";
    };
    xdg.configFile."rws/layouts/review.toml".text = ''
      [[pane]]
      run = "nvim gh://{pr}"
      focus = true
    '';
  })

  (lib.mkIf (has "gui" && pkgs.stdenv.hostPlatform.isDarwin) {
    home.packages = [ rwsDots ];
    # The personal popups turn the mascot's accent into a color with it.
    home.sessionVariables.WS_PALETTE = "${inputs.catppuccin-palette}/palette.json";
    launchd.agents.rws-attention = {
      enable = true;
      config = {
        ProgramArguments = [
          "${rwsDots}/bin/rws-dots"
          "attention"
          "--watch"
        ];
        KeepAlive = true;
        RunAtLoad = true;
        # rex lives inside Rex Server's app, and gh and sketchybar in the
        # home profile or Homebrew.
        EnvironmentVariables.PATH = lib.concatStringsSep ":" [
          "${config.home.homeDirectory}/Library/Application Support/com.superlogical.rex/RexServer/Versions/Current/Rex Server.app/Contents/MacOS"
          "${config.home.profileDirectory}/bin"
          "/opt/homebrew/bin"
          "/usr/bin"
          "/bin"
        ];
        # The T letter reads the vault, and launchd gives the job none of
        # the shell's variables.
        EnvironmentVariables.VAULT_DIR = lib.mkIf (cfg.vault != null) cfg.vault.dir;
        StandardErrorPath = "${config.home.homeDirectory}/Library/Logs/rws-attention.log";
      };
    };
  })
]
