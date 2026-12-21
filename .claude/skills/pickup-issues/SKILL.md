---
name: pickup-issues
description: Read-only. Report where work was left off and the one next issue, from GitHub Issues and git. Use only when the user types /pickup-issues.
disable-model-invocation: true
---
# Pickup from GitHub Issues

Read-only: do not edit, comment, label, commit or start work.

1. Run these as separate commands:
   - `git status --short --branch`
   - `git log --oneline -3`
   - `gh issue list --state open --limit 100 --json number,title,labels,blockedBy`
   - `gh issue list --state closed --label decision --limit 10 --json number,title,closedAt`
2. Read with `gh issue view <n> --comments`: the active issue (number in the branch name), the `next` issue, each issue labelled `approved`, and each `decision` issue, open or closed.
3. Report briefly, with the issue number or comment URL behind every fact:
   - **Active:** the branch's issue, and any uncommitted files.
   - **Decided:** each recent decision, in the owner's words.
   - **Open decisions:** and what each one blocks.
   - **Approved, not done.**
   - **Blocked:** each blocked issue and its open blockers. A closed blocker no longer blocks.
   - **Next:** exactly one issue. Use the active issue if there is one, otherwise the `next` issue. If that issue is blocked, say so and name the blocker instead.
4. If two sources disagree, say so. If `gh` fails, say that and report from git only. Never guess.
