# go-workflow-lab

A tiny Go CLI for practising a git and GitHub workflow.

## Usage

```
go run ./cmd/app -name Gopher
# Hello, Gopher!

go run ./cmd/app -name Gopher -shout
# HELLO, GOPHER!
```

With no `-name`, or a name made only of spaces, it greets `world`.

## Checks

- `scripts/check`: gofmt, vet and tests, the same as CI.
- `lefthook install` once per clone: secret scan on commit and push.
