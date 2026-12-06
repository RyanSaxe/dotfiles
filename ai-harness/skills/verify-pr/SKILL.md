---
name: verify-pr
description: Verify a pull request before merge by exercising it like a real user (or across agent CLIs), fixing confirmed bugs without bloating the diff, and producing a local review summary. Trigger whenever the user asks to verify, test, review, polish or check if their PR or branch is ready to merge or ship, says a draft PR is ready for a final pass, or finishes implementing a change and wants pre-merge QA instead of a standard code review. Do not trigger for read-only reviews of someone else's PR.
---

# Verify a pull request

Verify a draft pull request by having independent users or agents exercise what
you built, fixing confirmed defects at their root cause, keeping unrelated fixes
out of the branch, and handing back a local review artifact for the final merge
call.

Do not run open-ended agent code review against the diff. General code review by
another agent encourages scope creep and code bloat. Use real usage to find
defects and constrained, subtractive checks to enforce style, scope and
security.

## 0. Start from a green draft PR

Confirm the branch has an open draft PR and every required CI check passes. If
no draft PR exists yet, open one. If CI is red, fix the failures and wait for
green before starting step 1.

## 1. Run unbiased usage exploration

Spin up N independent explorers, scaling N with the complexity and surface area
of the change (1-2 for a localized change, more for multi-surface or high-risk
work). Run each explorer in an isolated context or sandbox against the draft PR
branch.

- **Human-facing product:** spawn subagents that use the real artifact the way a
  user would (clicking through the running app, calling the CLI, integrating the
  abstraction or following the docs from scratch).
- **Agent-facing product:** run sessions across a variety of installed agentic
  CLIs (for example Claude Code, Codex, Antigravity or other CLIs available on
  the machine) instead of only spawning subagents of the current CLI.

Do not tell explorers what to check, which bugs you suspect or what the diff
changed. Give each explorer only the entry point, environment setup and
realistic user context. Targeted checklists reproduce your own blind spots.

## 2. Collect bugs and UX/DX feedback

Gather every explorer's findings into two separate lists, because step 3 holds
them to different bars. Record what the explorer tried and observed, not
proposed fixes.

1. **Bugs and issues:** something broke or disagrees with what the product
   claims or appears to promise. Record the exact steps and the mismatch,
   without assuming which side is wrong when code and docs disagree. Never
   downgrade a bug to UX/DX feedback just because a workaround exists.
2. **UX/DX feedback:** the behavior holds up, yet completing a realistic task
   felt harder than it should. Record the user's goal and where the friction
   showed up.

## 3. Triage without blocking

Run a dedicated triage agent (separate from the implementer) over both lists.
Keep a lightweight **loop ledger** across rounds, shared with step 4 review
(never shown to step 1 explorers), tracking accepted in-PR fixes and
out-of-scope items moved to separate PRs or follow-ups so duplicate hits from
later explorers deduplicate immediately.

### Bugs and issues (default: `implement`)

Never `ignore` a reproducible bug.

- **In scope (introduced by this PR, or pre-existing and fits this PR's
  scope):** `implement` and record in the loop ledger. Route to `ask` if
  intended behavior is genuinely ambiguous (including code-vs-docs conflicts) or
  a proper fix requires a broader structural change than this PR warrants.
- **Out of scope (pre-existing on the base branch):** log in the loop ledger.
  For small, clear fixes, open a separate draft PR off the base branch (batching
  small unrelated fixes into one patch PR when sensible, isolating larger ones),
  verified directly with reproduction and CI rather than recursing into
  `verify-pr`. For a blocking prerequisite, open the upstream draft PR and note
  the dependency at the top of step 5. Route ambiguous or risky unrelated bugs
  to `ask`, and list every spawned PR in step 5.
- **Not a real bug:** `ignore` only when the report turns out to be an explorer
  mistake or invalid setup.

### UX/DX feedback (default: `ask`)

- **Default:** batch UX/DX questions per round over the non-blocking channel and
  mark them optional so unanswered items do not block a clean merge.
- **Promote to `implement`:** only when the finding clears a very high bar
  (severe friction or misuse risk with a clean, in-scope fix).
- **Ignore:** obvious noise or pure stylistic nitpicks.

### Non-blocking ask channel

Use whatever async channel the environment provides (for example an interactive
local viewer, an async inbox or a draft PR comment). Never pause the loop
waiting for a reply. Check for answers at the start of the next triage pass, and
carry unresolved items into step 5.

## 4. Implement, gate and loop

If step 3 produced zero in-PR `implement` items, go to step 5.

Otherwise, fix the root cause of each accepted item cleanly rather than papering
over symptoms, while staying strictly within scope and avoiding unrelated
refactors. If a proper fix requires a broader structural change than this PR
warrants, route it to `ask` instead of shipping a workaround.

Before returning to step 1, pass all three gates:

1. **CI and deterministic checks are green:** run the repository's own automated
   checks and confirm draft PR CI is green. Avoid touching paths that trigger
   slow CI jobs unless a fix genuinely requires it.

2. **Constrained subtractive diff review:** by this point, real usage in step 1
   has already exercised whether the change works, so this pass never speculates
   about new features or hypothetical edge cases. Run a dedicated review pass
   over the branch diff plus the loop ledger with two strict limits. It may only
   flag:
   - **Bloat or churn:** code that can be simplified or deleted without losing
     required behavior, or edits outside this PR's scope (respecting fixes
     authorized in the loop ledger). When an edit truly belongs outside this
     PR's scope, move it to a separate PR or the follow-up list and log it in
     the ledger rather than simply reverting it.
   - **Cited convention violations:** code that breaks an explicit written
     project rule or clashes with established neighboring patterns, naming the
     exact source.

   The review pass is forbidden from requesting new features, hypothetical
   edge-case handling or uncited "best practices." If a valid finding would
   expand the diff substantially, route it to `ask` instead of silently
   rewriting.

3. **Exploit-backed security check:** whenever the diff crosses a trust
   boundary, check for concrete vulnerabilities. Only act on findings that name
   the crossed trust boundary and exploit path; reject vague hardening advice.

Once all gates pass, return to step 1 with fresh explorers. Do not impose a
fixed round cap; only break out early and escalate in step 5 if the loop stalls
or oscillates (a bug repeats after being fixed or two fixes conflict).

## 5. Produce the final review artifact

If a dedicated `review-artifact` skill is available, use it to produce the
artifact. Otherwise, render a local review artifact in an available local
browser viewer, falling back to a self-contained local HTML file in an untracked
path so private and work code never leaves localhost. Include:

- **Merge readiness verdict:** a clear top-of-page verdict stating whether the
  PR is ready to merge or needs human attention.
- **Mental model summary:** what changed, why this approach was chosen and what
  the final exploration round verified.
- **Required callouts:** every high-risk change, every deviation from prior
  alignment or specs, any blocking open questions from step 3, and links to any
  upstream PRs spawned during verification (highlighting any blocking
  dependency).
- **Optional UX/DX asks and triage digest:** unanswered optional UX/DX
  suggestions plus a collapsed summary of explorers run, fixes landed and items
  ignored.

If there are no required callouts and no blocking open questions, mark the draft
PR ready for review and report that it is clear to merge.
