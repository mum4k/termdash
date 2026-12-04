---
trigger: always_on
alwaysApply: true
description: Where temporary files go
globs: *
---

# Scratch Files

- **Never create temporary files in the working tree** outside `tmpo/`: no throwaway scripts, captured logs, data dumps, or debug programs in the packages or the repository root. Untracked junk gets swept into commits and clutters the project.
- **Scratch goes in `tmpo/`** at the repository root, which `.gitignore` excludes, or in a directory outside the repository.
- **Generated output** (coverage profiles, binaries) is never committed.
- **Don't tidy `tmpo/`** and never `rm` with a wildcard there; if one file must go, delete it by its exact path.
