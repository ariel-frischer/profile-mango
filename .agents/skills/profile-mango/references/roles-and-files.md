# Roles, Global Instructions, and Agent Files

Profile `roles.<role>: {description, instructions?}` describes each role
(`instructions` is a package resource path; a child's role replaces the
parent's same-name role). When the profile is the agent's default (`--default`
or `mango use`) each role becomes a whole-file owned subagent file carrying the
bound model/effort: Codex `~/.codex/agents/<role>.toml`, OpenCode
`~/.config/opencode/agents/<role>.md` (`mode: subagent`, `variant`), Oh My Pi
`~/.omp/agent/agents/<role>.md` (`model: "@<slot>"`), Claude Code
`~/.claude/agents/<role>.md` (anthropic only). Named-only installs list them as
`role-definitions` (subagent files are global); Pi, Hermes, and OpenClaw always
skip them; `--strict` blocks. A role effort the agent cannot write shows as
`effort <v> (role <r>): NOT APPLIED`. For binding-only roles on Oh My Pi,
bind names under the route but omit their profile definitions: modelRoles
and presets are written without agent files. Other agents skip these as
`roles`. There is no per-target suppression of declared role files. A same-name
unmanaged file (e.g. a hand-written `~/.codex/agents/planner.toml`) is adopted
with a backup and replaced whole, so native-only fields such as Codex
`sandbox_mode` are lost: check the plan's `adopt` rows first.

Optional `globalInstructions` owns whole global instruction files per agent
(file name to package resource, or a non-empty list of resources joined in
order with one blank line, e.g. shared core plus a per-agent part). Qualified files only: Claude Code `CLAUDE.md`,
Codex `AGENTS.md`, Oh My Pi `AGENTS.md`/`RULES.md`, OpenCode `AGENTS.md`;
another name blocks, other agents skip (`--strict` blocks). They are written
beside the config only by `use`, `install --default`, or agents without named
profiles:

```yaml
globalInstructions:
  oh-my-pi: {AGENTS.md: [instructions/shared/core.md, instructions/work/omp.md], RULES.md: instructions/work/RULES.md}
  home: {AGENTS.md: instructions/work/home-AGENTS.md}   # ~/AGENTS.md, owned via Pi
```

`home` accepts only `AGENTS.md` and is written by the Pi target (the one agent
that reads it in every folder under your home); installs without Pi skip it.
Optional `agentFiles` ships native subagent files verbatim into the agent's
role-file folder (`agents/`), for frontmatter mango does not model or to
override a bundled agent by name (Oh My Pi loads `~/.omp/agent/agents/scout.md`
over its bundled `scout`):

```yaml
agentFiles:
  oh-my-pi: {scout.md: agents/omp/scout.md}
  codex: {reviewer.toml: agents/codex/reviewer.toml}
```

Only role-file agents accept them (Codex `.toml`; Claude Code, OpenCode, Oh My
Pi `.md`; a wrong extension blocks); other agents and named-only installs skip
them as `agentFiles` (`--strict` blocks). A name matching a profile role
(`research.md` with `roles.research`) fails validation. Ownership matches global
files: adopt with backup, `agent-file` kind in `mango status`, edits need
`--override`, `use` releases, `undo` restores.

A full example with all four roles and global files:
`examples/profiles/daily-driver/profile.yaml` in the source checkout.
