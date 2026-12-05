# AI Agent Configuration

This repository strictly enforces AI rules located in the `.agents/rules/` directory.

All project-specific rules are automatically loaded by the AI assistant and must be adhered to during any interaction or code generation task. New rules should follow the conventions established in `001-persistent-rules.md`.

- **Claude Code** loads the rules through the `@` imports in `CLAUDE.md`.
- **Cursor** loads them through the symlinks in `.cursor/rules/`.
- **Other tools:** read every file in `.agents/rules/` before starting work.

## Skills

Procedures live in `.agents/skills/<name>/SKILL.md` (linked into `.claude/skills/` for Claude Code). Read the matching skill before doing that kind of work:

| Skill | Use it to |
|---|---|
| `staff-review` | Review a change before calling a PR ready, someone else's PR (outside contributions, Dependabot), or a plan. Read-only. |
| `release` | Cut a release: bring `devel` up to date, choose the version, update `CHANGELOG.md`, and open the release PR into `master`; merging it tags and publishes the release automatically. |
| `bug-fix` | Fix a bug from evidence: reproduce it, write a failing regression test, make the smallest fix, show the test passing. |
