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
- TODO

## Current state
See `docs/STATUS.md`. Update it at every checkpoint.
