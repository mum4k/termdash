---
trigger: always_on
alwaysApply: true
description: Where temporary files go
globs: *
---

# Scratch Files

- **Never create temporary files in the repository:** no throwaway scripts, captured logs, data dumps, or debug programs in the packages or the repository root. Untracked junk gets swept into commits, and any `.go` file in the tree is picked up by `go build ./...`, `go vet ./...`, `go test ./...` and `gofmt -l .`, breaking the local checks.
- **Scratch goes in a directory outside the repository** (a temporary directory, or a scratch directory the agent's environment provides). A scratch program that imports termdash can use a `replace` directive pointing at the checkout.
- **Generated output** (coverage profiles, binaries) is never committed.
