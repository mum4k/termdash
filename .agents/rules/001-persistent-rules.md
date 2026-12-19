---
trigger: always_on
alwaysApply: true
description: Foundational AI agent operating rules for the termdash repository
globs: *
---

# Persistent Rules

## Rule Loading

Rules located in `.agents/rules/` are the authoritative set of operating boundaries for any AI agent working in this repository. Every rule is always on: the agent never ignores, bypasses, or selectively applies one unless the maintainer explicitly overrides it. A one-off override ("skip X this time") applies to that one time only.

## Rules vs Skills

- **Rules** (`.agents/rules/`) hold short invariants: what must always or never happen. Keep them short; when a rule grows into a step-by-step procedure, move the procedure into a skill and leave a one-line pointer.
- **Skills** (`.agents/skills/<name>/SKILL.md`) hold procedures loaded on demand, such as the release process. When a rule names a skill, read the skill before doing that kind of work. `AGENTS.md` lists the skills.

## Wiring a Rule or Skill

Each tool only sees what is wired up for it. When adding, removing, or renaming a rule or skill, update all of these in the same change:

1. **Claude Code** reads only `CLAUDE.md`, so `CLAUDE.md` must `@`-import every rule file. A rule that isn't imported there is silently ignored.
2. **Cursor** loads `.cursor/rules/*.mdc`, so every rule needs a symlink:
   `ln -s ../../.agents/rules/[name].md .cursor/rules/[name].mdc`
3. **Skills** are linked for Claude Code:
   `ln -s ../../.agents/skills/[name] .claude/skills/[name]`, and listed in `AGENTS.md`.

## Rule File Format

All rule files are `.md` files in `.agents/rules/` and start with this YAML frontmatter:

```yaml
---
trigger: always_on
alwaysApply: true
description: [Short rule description]
globs: *
---
```

## Public Repository

Termdash is public. Rules, skills, commits, PRs, and issues never contain anyone's personal details (beyond the author fields git and GitHub record), secrets, or details of private tooling and environments.
