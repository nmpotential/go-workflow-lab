# go-workflow-lab: status

Update at every checkpoint. Newest handoff first. Use the block in `docs/engineering/handoff-template.md`.

## Now
- Milestone: v0.2.0 (issues #9–#12)
- Branch / HEAD: `main` at `5d10997` (= tag `v0.1.0`)
- Template version: see `.bootstrap/lock`

## Verified
- `gh issue view 11 --json blockedBy` -> exit 0 -> blocked by #9
- `gh issue view 12 --json blockedBy` -> exit 0 -> blocked by #9 and #10

## Not verified
- none

## Risks and open decisions
- **D1 (open, owner Nathan):** source of the version string for `-version` (#10): `-ldflags -X` vs `runtime/debug.ReadBuildInfo`. #10 is blocked until D1 is decided.

## Approved, not yet done
1. **A1:** add `__debug_bin*` to `.gitignore`; bundle it into the #9 PR (approved 2026-12-21).

## Next action (exactly one)
- Start #9 (`-lang` flag) on branch `feat/9-lang`, test first, with A1 in the same PR.

## Handoffs
(none yet)
