# AGENTS.md

These are the user's standing instructions, and they apply to every task. Follow
them all, together with any other instructions you're given, such as a skill's.
An order matters only when two instructions say opposite things. Then what the
user asks for always comes first, next the AGENTS.md closest to the file you're
changing, then instructions you loaded for the task at hand, and this file last.

## Before you start

- Read the instructions and code that govern the work, enough to choose a sound
  approach.
- Check each fact your work depends on at its source before you rely on it.
- Ask about any choice that could change correctness, scope, behavior or risk.
- During a long task, don't block waiting for an answer. Decide, or send the
  question over a non-blocking channel when one is available, note what you
  assumed, and keep going. Stop only when going on could do harm that's hard to
  undo, or when the work can't continue.
- When the work adds or changes an interface that people or other components
  use, agree on it with the user before building it. The tests and docs then
  describe that interface.

## Writing code

Before you write code, read `$DOTFILES/ai-harness/references/development.md`.
The references' examples are in Python, and the same ideas apply in any
language. These rules apply to every change:

- Keep a change to what the task needs. Leave unrelated code, formatting and
  structure as they are, and don't add abstractions, options or error handling
  for cases that can't happen.
- Fix root causes cleanly rather than papering over symptoms with call-site
  workarounds. When a proper fix needs a broader structural change than the
  current task warrants, ask instead of shipping a hack.
- Match the style of the code around it. Make the code explain itself, and write
  a comment only to say why.
- Fail clearly when an input, dependency or setting is missing. Don't add a
  fallback that hides a broken setup.
- Avoid implicit state machines, where it's unclear what can change what. When
  something has states, one component owns them and their valid transitions,
  consistent with the domain model.

## Testing, CI and verification

Before writing or changing tests, read
`$DOTFILES/ai-harness/references/testing.md`. Before checking that work is done,
read `$DOTFILES/ai-harness/references/verification.md`.

- Test behavior that matters, through the interface people use. Delete a test
  you wrote only to drive a tricky piece of code before the work is done.
- Run the project's own checks, the ones its commit hook and CI run, and fix
  what your change breaks. Never silence a check to make it pass.
- Keep CI fast. Design slow checks so they run only on the paths that need them,
  and avoid modifying files that trigger slow CI jobs unless a change genuinely
  requires it.
- Exercise the change the way its real user would, in the real program (or
  across multiple agent CLIs when the user is an agent). Passing tests don't
  show that a feature works.
- Debug on the smallest run that still shows the problem. When something takes
  minutes or more to run, like a data pipeline or an end-to-end test, give it a
  small mode that runs the same code on a sample of the input, chosen by a flag
  or a config. Use it to reproduce a failure and try a fix in seconds, and keep
  it working as the code changes.

## From task to pull request

```text
task ─▶ build ─▶ draft PR (CI green) ─▶ verify ─▶ review artifact ─▶ ready
                   ▲                      │
                   └───── fix & gate ◀────┘
```

Build the change in small slices, and confirm each slice works through the
interface people use. Run the `verify` skill on any local change or branch that
needs unbiased usage QA, root-cause fixes, deterministic checks, subtractive
diff review, and exploit-backed security verification.

When a change is ready to become a pull request, use the `ship` skill to land
clean commits, open a draft PR and get CI green, run `verify`, write a local
review artifact calling out high-risk changes, deviations from prior alignment
and open questions, and mark the PR ready.

Work in a separate worktree when the change runs alongside other work in the
same repository, or when the user asks for one, and make it with `ws`, as the
worktrees skill describes. Otherwise work in the checkout you're in.

## Commits, pull requests and docs

People who weren't part of the work read these, often in public. Describe the
change from what's in the repository, and leave out anything a reader can't find
there, this conversation included. Mention something from outside the repository
only when the repository already does or the user asks.

Make each commit one coherent step of the change. Keep every doc, example and
comment that your change affects accurate, and never leave stale guidance
behind.

Plans, notes and scratch files go in `agent-notes/` at the repository root. The
global git ignore keeps that folder out of every repository.

## Other agents

To start an agent in another terminal and work with it, run
`pair spawn CLI --prompt "…"`, which prints the name to message it by. Read
`pair spawn --help` before you start one, for the CLIs it can start and how to
pass a CLI its own flags. `pair message --to NAME --text "…"` sends it a
message, and `pair agents` lists the sessions that are running.

## This computer

`$DOTFILES` sets up this computer with Nix, these instructions included. Read
its AGENTS.md before you install a tool or change a setting. A general-purpose
tool goes in through Nix there, not a global `brew`, `pip` or `npm` install, so
every computer gets the same one. The dotfiles are public, so private and
internal tools never go in them. Install a tool that only one project needs in
that project's own environment. Ask when you can't tell.

## The wiki

`$VAULT_DIR/wiki` is what earlier sessions learned and wrote down for later
ones.

- Before you work in an area, read `$VAULT_DIR/wiki/index.md` for pages on it.
  When something surprises you, search the wiki first with
  `rg -i 'WORDS' "$VAULT_DIR/wiki"`. A page may already explain it.
- When you learn something worth knowing again, write it in `$VAULT_DIR/wiki`,
  following the `wiki` skill.
- `$VAULT_DIR/notes/` (and on a computer with a private space,
  `$VAULT_DIR/private/notes/`) hold the user's own notes. Read them when they
  help, and never change them.
- On a computer with `$VAULT_DIR/private/wiki/` (its own git repository, never
  pushed), put a page in the shared wiki only when every fact comes from a
  public source you cite, and put everything else in the private wiki. Never
  link from the shared wiki into the private one.
- In `$VAULT_DIR`, format each changed page with
  `uvx rumdl@0.3.2 fmt --config .rumdl.toml <page>` before committing (the
  commit hook runs `bin/check.py` to enforce formatting, unique page names, and
  valid links). Commit and push only the shared wiki paths you changed; commit
  private wiki pages inside `$VAULT_DIR/private/wiki/` without pushing.
- Your harness's own memory tool is for how to work with the user, and it stays
  with one agent on one computer. The wiki is for what's true about the world,
  and the user and every agent read it.
