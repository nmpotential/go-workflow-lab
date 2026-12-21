# go-workflow-lab: agent instructions

Shared by every coding agent (Claude Code, Codex, Copilot). Lines only one tool needs go in that tool's own file (Claude Code: `CLAUDE.md`).

Before doing anything else, read `docs/engineering/core-rules.md` and `docs/engineering/supervisor.md`.

## Purpose
See `docs/PROJECT.md` (purpose, scope, acceptance criteria). One line here:
- TODO: what this project is for.

## Commands
Fill these in so every session and CI use the same ones.
- Check tools: `scripts/doctor`
- Format: `gofmt -w .`
- Test: `go test ./...`
- Check (format + vet/lint + test, the same command CI runs): `scripts/check`
- Secret scan: `gitleaks git --redact .`

## Project rules
Rules that apply only to this project go here. Do not edit the core rules file.

**Skills (Claude Code).** Use the named skill at each step. The gates in `docs/engineering/supervisor.md` still apply.

| Step | Skill |
|---|---|
| Shape a fuzzy idea | `mattpocock-skills:grilling` |
| Plan | `superpowers:writing-plans` (keep the plan in chat or the scratchpad; no commit steps) |
| Build | `superpowers:test-driven-development` |
| Debug | `superpowers:systematic-debugging` |
| Before saying "done" | `superpowers:verification-before-completion` |
| Review | `code-review` |
| PR text | `mattpocock-skills:pr`, with `Fixes #<n>` |
| Hand off | `mattpocock-skills:handoff`, posted as a comment on the active issue |

## Current state
**GitHub Issues are the only record of tasks, order, blockers and decisions.** This replaces every core-rules instruction to update `docs/STATUS.md`. Do not write state there.

- **Order:** the issue labelled `next` comes first. At most one open issue has that label.
- **Blockers:** GitHub's "blocked by" links.
- **Active issue:** the number in the branch name, `feat/<n>-<slug>`.
- **Open question for the owner:** an issue labelled `decision` that blocks the work it affects.
- **Approved but not done:** a comment on the issue it belongs to, plus the label `approved`.

**When the owner decides something, record it at once, before anything else.** No commit is needed. Creating, labelling and commenting on issues here is already approved.
1. Comment on the issue: `Decision (owner, <date>): "<the owner's exact words>"`. Never record something you inferred; ask instead.
2. If it answers a `decision` issue, comment there and close that issue.
3. If it changes the order, move the `next` label.

**Recording a decision is not permission to start work.** Wait for the owner to ask for it.

This repo is public: synthetic text only.
