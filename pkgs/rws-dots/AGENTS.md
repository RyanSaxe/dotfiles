# rws-dots

`rws-dots` is Ryan's personal dotfiles extension on top of
[`github.com/RyanSaxe/rex-workspace`](https://github.com/RyanSaxe/rex-workspace)
(`rws`). Core workspace commands (`new`, `ls`, `rm`, `pr`, `open`, `tab`,
`agents`, `send`, and `pick go/worktrees/sessions/agents/files/keys`) live in
`rws` directly; `rws-dots` holds only personal macOS workflow extras:

- **Inbox popup (`reviews`, `tasks`, `inbox`):** GitHub Reviews (`reviews.go`,
  `inbox.go`) and Obsidian vault Tasks (`tasks.go`) composed via
  `popup.Combine`.
- **Theme / mascot picker (`theme`):** Pokémon mascot and Catppuccin accent
  selection (`theme.go`, `mascot.go`, `images.go`).
- **SketchyBar attention daemon (`attention --watch`):** drives the `A`, `R`,
  and `T` letters (`attention.go`).
- **AeroSpace focus jumps (`focus agent|reviews|tasks`):** brings Rex onto the
  code workspace and opens the matching agent or popup (`focus.go`).
- **Personal project placement (`project`):** clones or initializes a repo under
  the matching folder under `~` and opens it with `rws open` (`project.go`).

## State

`rws-dots` keeps its state under `~/.local/state/ws` (`XDG_STATE_HOME` moves it
for scratch runs): `inbox.json`, `agent-attention`, `review-attention`,
`task-attention`, `attention.pid`, `acknowledged.json`, `last-jump`,
`seen.json`, and `mascot.json`. Caches live in `~/.cache/dotfiles`.

## Checking a change

Check a change with `go vet ./...`, `gofmt -l .`, and `go test ./...`, then
build from the repository root with `nix build .#rws-dots`.
