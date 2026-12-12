# ws, and on computers with a screen the watcher behind sketchybar's A, R
# and T letters.
{
  config,
  lib,
  pkgs,
  inputs,
  ...
}:
let
  cfg = config.dotfiles;
  ws = pkgs.callPackage ../../pkgs/ws { };
  has = role: lib.elem role cfg.roles;
in
lib.mkMerge [
  (lib.mkIf (has "base") {
    home.packages = [ ws ];
    # The popups turn the mascot's accent into a color with it.
    home.sessionVariables.WS_PALETTE = "${inputs.catppuccin-palette}/palette.json";
    xdg.configFile."ws/config.toml".source = (pkgs.formats.toml { }).generate "ws-config.toml" {
      agent = cfg.ws.agent;
      open_as = cfg.ws.openAs;
    };
    # Keep standalone rws aligned with ws defaults and Catppuccin-themed bat previews.
    xdg.configFile."rws/config.toml".source = (pkgs.formats.toml { }).generate "rws-config.toml" {
      agent = cfg.ws.agent;
      open_as = cfg.ws.openAs;
      file_preview = "bat --color=always --style=numbers --line-range=:500 {file}";
    };
  })

  (lib.mkIf (has "gui" && pkgs.stdenv.hostPlatform.isDarwin) {
    launchd.agents.ws-attention = {
      enable = true;
      config = {
        ProgramArguments = [
          "${ws}/bin/ws"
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
        StandardErrorPath = "${config.home.homeDirectory}/Library/Logs/ws-attention.log";
      };
    };
  })
]
