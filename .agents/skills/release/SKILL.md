---
name: release
description: Cut a new termdash release - check devel holds everything wanted, choose the version, move the CHANGELOG entries into a version section on a release branch, open the release PR into master, and after the maintainer's word merge it, tag the merge commit, publish the GitHub Release and merge master back into devel. Triggers - "release", "cut a release", "new version", "tag vX.Y.Z".
---

# Release

Termdash follows the nvie branching model: development lands on `devel`; a release branch cut from `devel` merges into `master`, and the merge commit is tagged. Merges, tags, and GitHub Releases are public and happen only on the maintainer's explicit word, at each step.

## 1. Check the state

- `git fetch origin master devel --tags`.
- **Does `devel` lack anything from `master`?** Compare content, not commits: `git diff --stat origin/devel origin/master`. (`master` always has release merge commits that `devel` doesn't, so a commit count is never zero.) If files differ, a fix landed on `master` without being merged back: merge `master` into `devel` through a PR first, so the release has no conflicts.
- **Open PRs into `devel`** that the maintainer wants in this release (Dependabot updates, contributions) are merged first.
- **CI on `devel`'s latest commit** is green.
- **Latest tag** (`git describe --tags --abbrev=0 origin/master`) and the `## [Unreleased]` section of `CHANGELOG.md`. If `Unreleased` is missing entries for merged changes, add them from the merged PRs since the last tag.

## 2. Choose the version

Semantic versioning, while termdash is before v1.0.0:

- **Minor** (`0.X.0`): new features, or any breaking change to the public API.
- **Patch** (`0.x.Y`): only fixes and dependency updates with no API change.

Say which and why, and get the maintainer's OK on the number.

## 3. The release PR

1. Create `release/vX.Y.Z` from `origin/devel`.
2. In `CHANGELOG.md`, rename `## [Unreleased]` to `## [X.Y.Z] - DD-Mon-YYYY` (the existing date format, e.g. `09-Jun-2026`), add a fresh empty `## [Unreleased]` above it, and update the link references at the bottom of the file if it has them. Search for the previous version string in case anything else names it; most files don't.
3. Commit as `Release vX.Y.Z`, push, and open the PR from `release/vX.Y.Z` into `master`, titled `Release vX.Y.Z`, with the CHANGELOG section as its body.
4. `master` requires `build (stable)` and `cla/google`, and an approving review. A PR opened from the maintainer's own account can't be approved by them (GitHub doesn't allow approving your own PR), so the maintainer's explicit merge word stands in for the review; never approve a PR as the agent. Merge only on that word and only when every check on the PR's latest commit is green, pinned to that commit's SHA. Use a merge commit, not squash, so `devel`'s history stays intact.

## 4. Tag and publish (only on the maintainer's word)

1. Get the release PR's merge commit SHA from the merged PR (`merge_commit_sha`), not from a possibly stale local `master`.
2. Create an annotated tag on that SHA, as earlier releases are: `git tag -a vX.Y.Z <sha> -m "Release vX.Y.Z"`, and push only that tag (`git push origin vX.Y.Z`).
3. Create the GitHub Release for the tag, titled `vX.Y.Z`, with the CHANGELOG section as its notes.

## 5. Merge back

Merge `master` into `devel` through a PR (a branch from `origin/master` targeting `devel`), so the CHANGELOG version section and the release merge reach `devel`. Merge on the maintainer's word when green.

## 6. Report

Give the version, the PRs it includes, the tag and Release links, and anything left out of the release.
