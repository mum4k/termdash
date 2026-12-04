---
name: release
description: Cut a new termdash release - bring devel up to date with master, choose the version, move the CHANGELOG entries into a version section, open the release PR from devel into master, and after the maintainer merges it, tag the release and publish the GitHub Release. Triggers - "release", "cut a release", "new version", "tag vX.Y.Z".
---

# Release

Termdash follows the nvie branching model: development lands on `devel`; a release merges `devel` into `master` and is tagged on `master`. Merges, tags, and GitHub Releases are public and happen only on the maintainer's explicit word, at each step.

## 1. Check the state

- `git fetch origin master devel --tags`.
- **Is `devel` behind `master`?** (`git rev-list --count origin/devel..origin/master`). If so, a previous release or a fix to `master` was never merged back. Open a PR from a branch holding `origin/master` merged into `devel` first, and have it merged, so the release PR has no conflicts.
- **Open PRs into `devel`** that the maintainer wants in this release (Dependabot updates, contributions) are merged first.
- **CI on `devel`'s latest commit** is green.
- **Latest tag** (`git describe --tags --abbrev=0 origin/master`) and the `## [Unreleased]` section of `CHANGELOG.md`. If `Unreleased` is missing entries for merged changes, add them from the merged PRs since the last tag.

## 2. Choose the version

Semantic versioning, while termdash is before v1.0.0:

- **Minor** (`0.X.0`): new features, or any breaking change to the public API.
- **Patch** (`0.x.Y`): only fixes and dependency updates with no API change.

Say which and why, and get the maintainer's OK on the number.

## 3. The release PR

On a branch `release/vX.Y.Z` from `devel`:

1. In `CHANGELOG.md`, rename `## [Unreleased]` to `## [X.Y.Z] - DD-Mon-YYYY` (the existing date format, e.g. `09-Jun-2026`) and add a fresh empty `## [Unreleased]` above it.
2. Update anything else that names the version (search for the previous version string; most files don't).
3. Open the PR into `devel`, wait for green, merge on the maintainer's word.
4. Open the PR from `devel` into `master`, titled `Release vX.Y.Z`, with the CHANGELOG section as its body. `master` needs `build (stable)`, `cla/google`, and the maintainer's approving review. Merge only on the maintainer's word and only when every check is green.

## 4. Tag and publish (only on the maintainer's word)

1. Tag the merge commit on `master`: create the tag `vX.Y.Z` pointing at `origin/master`'s latest commit, and push only that tag (`git push origin vX.Y.Z`).
2. Create the GitHub Release for the tag, titled `vX.Y.Z`, with the CHANGELOG section as its notes.
3. Check that `devel` and `master` hold the same content afterwards; if `master` has a merge commit `devel` lacks, merge `master` back into `devel` through a PR.

## 5. Report

Give the version, the PRs it includes, the tag and Release links, and anything left out of the release.
