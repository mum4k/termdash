---
trigger: always_on
alwaysApply: true
description: How to verify a change before calling it done, and how to read the result
globs: *
---

# Verification

## Local checks

Before presenting a code change as complete, run the same checks CI runs (`.github/workflows/go.yml`):

```bash
go build ./...
go vet ./...
test -z "$(gofmt -l -s .)"
go test -race ./...
```

**Code from someone else's PR** (an outside contributor or a bot) is never built or tested locally until the `staff-review` skill's "Safe to run?" check has passed.

If a tool is missing, install it if possible; otherwise say plainly that the check was left to CI. Never guess from old output.

## Pass or fail is the exit code

Exit code 0 passed; anything else failed. Never decide from the output (`PASS`, `ok`, no `FAIL` lines), which also appears on runs that failed. On a failure, read the output for the exact test, file, and line.

A pipeline reports its **last** command's exit code, so `go test ./... | tail` reports `tail`'s. Run the command bare, redirect it to a file outside the working tree and read the file afterwards, or use `set -o pipefail`.

## CI is the final word

A PR is ready only when every check on its latest commit has passed (`build (1.24)`, `build (stable)`, `cla/google`). Never call work done while a check is pending or red. Never re-run a red check hoping it turns green, push an empty commit to trigger CI, or weaken a check or workflow to make it pass: fix the cause.

## Say what was verified

When reporting, state what was verified (which local checks, which CI checks) and what was not (e.g. behaviour in a real terminal that nobody ran). Never claim something was tried in a terminal unless it was.
