---
trigger: always_on
alwaysApply: true
description: When and how to update project documentation
globs: *
---

# Documentation

- **Update docs in the same change.** When you:
  - Add or remove a dependency or build requirement: update `README.md` and `CONTRIBUTING.md` as relevant.
  - Add or change a widget, public API surface, or drawing primitive: update the relevant package-level doc comments and `README.md` widget listing.
  - Remove a feature or deprecate a public API: update all references in README, CHANGELOG, doc/ files, and code comments.
  - Introduce a new concept or pattern (e.g. new widget category, new drawing primitive): add documentation in `doc/` so future contributors (and AI) know the intended design.
- **CHANGELOG with every user-visible change.** Add an entry under `## [Unreleased]` in `CHANGELOG.md` (Keep a Changelog sections: Added, Changed, Deprecated, Removed, Fixed, Security) in the same PR. Breaking changes are called out explicitly. The release skill moves these entries into a version section.
- **Docs to maintain:** `README.md` (quick start, widget listing, badges), `CONTRIBUTING.md` (fork/merge workflow, CLA), `CHANGELOG.md` (version history), `doc/` directory (design goals, guidelines, HLD, widget development guide).
- **Follow-up work goes into GitHub issues, never into an agent's memory.** Issues are public: draft the title and body for the maintainer's OK before opening one, write enough context for someone on a fresh checkout (what, where in the code, what "done" looks like), use the existing labels (`bug`, `enhancement`, `cleanup`, ...) and never create new labels.
- **Agent rules:** When the maintainer makes a decision that should be followed in future work (e.g. conventions, patterns, "always do X" or "never do Y"), update rules in `.agents/rules/` so that AI and contributors consistently apply it. Add or adjust a rule in the appropriate file rather than relying on one-off comments or memory.
