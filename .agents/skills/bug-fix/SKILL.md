---
name: bug-fix
description: Fix a termdash bug from evidence rather than guesses - reproduce it, narrow the cause by ruling out hypotheses, write a regression test and see it fail, make the smallest fix, then show the same test passing. Use for any defect - a GitHub issue, an error, a wrong drawing, a failing or flaky test. Triggers - "fix this bug", "this is broken", "why does X fail", "flaky test".
---

# Bug fix

## 1. Reproduce

Turn the report into something that runs: a unit test, or a short program in a directory outside the repository (rule `011`). Drawing bugs are usually easiest to reproduce in a test with `private/faketerm` and `private/canvas/testcanvas`, comparing the drawn cells against the expected ones. If it can't be reproduced, say so and say what was tried; don't fix a guess.

## 2. Find the cause

List the plausible causes, then rule them out one by one with evidence (a narrower test, a log line, a bisect with `git bisect` across versions). Stop at the cause that explains every symptom. For a flaky test, look for shared state, timing, map iteration order, or goroutines outliving the test; run it with `-race -count=50` to confirm.

## 3. Regression test first

Write the test that captures the bug, in the package's existing test style (table-driven per rule `013` where it fits). Run it and **see it fail** for the reason the bug describes.

## 4. Smallest fix

Change only what the evidence points at. Don't refactor alongside the fix; propose that separately. Check rule `007` if the fix changes behaviour a user could rely on.

## 5. Show it fixed

Run the regression test and see it pass, then the full checks from rule `010`. Add a `Fixed` entry under `## [Unreleased]` in `CHANGELOG.md`. In the PR, describe the cause, the fix, and the test that proves it, and link the issue (`Fixes #N`).
