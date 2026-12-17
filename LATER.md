# What the setup doesn't do yet

Each of these is set up by hand, or not at all yet.

- **Claude Code.** Claude Code comes from its own installer on both macOS and
  Linux and updates itself. A switch writes its settings, installs Antigravity
  CLI via its own installer on personal computers, installs Rex via Homebrew on
  macOS (`rex-app`) and via Rex's stable Nix flake on Linux.
- **Tailscale and Google Chrome on a Mac.** Both are installed by hand.
  Tailscale gives the pair hub its address, and a Mac switch already starts it
  at login. mermaid-cli needs Google Chrome to draw its diagrams. Either could
  become a cask in `modules/darwin/homebrew.nix`.
- **The work Mac.** It's on hold. It has no host file, and the `work` role turns
  nothing on.
