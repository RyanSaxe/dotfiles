# Skills

Claude Code and Codex read the skills in this folder through links, so an edit
here applies at their next session.

| Skill                                     | Description                                                                      |
| ----------------------------------------- | -------------------------------------------------------------------------------- |
| [`worktrees`](worktrees/SKILL.md)         | Start, watch and remove worktree agents with `ws`, and message them with `pair`. |
| [`project-setup`](project-setup/SKILL.md) | Set up a repository's tools, checks and docs, or bring one in line.              |

Portable skills (`verify`, `ship`, `repo-docs` and `wiki`) live in
[`RyanSaxe/skills`](https://github.com/RyanSaxe/skills) and are pinned via the
`skills` input in `flake.nix` so `home-switch` links them alongside the skills
here.

Most other skills come from a private catalog, which installs them into
`~/.agents/skills`. Each home switch runs pair's
`npx skills add RyanSaxe/pair -g` when its skill is missing, and byor and Rex
install their own. [`link-agent-skills.sh`](../tools/link-agent-skills.sh) links
a skill that lands only in `~/.agents/skills` into `~/.claude/skills`, so that
Claude finds it too.
