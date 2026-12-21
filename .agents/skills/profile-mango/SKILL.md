---
name: profile-mango
description: >
  Operates the mango CLI (profile-mango) that installs one portable coding-agent
  profile — model/provider/effort route, subagent roles, global instruction files,
  skills — across Claude Code, Codex, DeepSeek Harness, OpenCode, Oh My Pi, Pi, Hermes, and OpenClaw.
  Use when switching agents to another profile, changing model or effort routing or
  subagent roles across agents, editing profile.yaml or bindings/local.yaml, checking
  `mango status` drift, or running mango init/validate/brief/render/doctor/install/use/undo/route.
  Not for editing the instruction text itself (global-agent-instructions).
license: MIT
compatibility: Requires the mango CLI on PATH. Usable from any Agent Skills host (Codex, OpenCode, Pi, Cursor, Gemini CLI, VS Code, Claude Code, Oh My Pi).
metadata:
  author: Ariel Frischer
  version: 0.0.7
  tags: profile-mango, coding-agents, profiles, cli, yaml, validation
allowed-tools: Bash Read Write Edit
---

# profile-mango

`mango` separates portable coding-agent intent from machine-local route
identity: author/validate profiles, render inert previews, and plan only the
version-qualified installs below. Install the CLI first if not on PATH:

```bash
go install github.com/ariel-frischer/profile-mango/cmd/mango@latest
# or a checksum-verified release binary:
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/profile-mango/main/install.sh | sh
mango version
```

Install or update this skill with
`npx skills add ariel-frischer/profile-mango --skill profile-mango -g`.

## Scaffold a package

```bash
mango init                # global package at ~/.profile-mango
mango init ./my-profiles  # explicit package in a new directory
```

`init` creates only absent paths, never overwriting: `profiles/default/profile.yaml`,
`bindings/local.example.yaml`, a gitignored `bindings/local.yaml` copy, and
`bindings/.gitignore`. Home precedence is `--home`, `$PROFILE_MANGO_HOME`,
then `~/.profile-mango` (`mango home` prints it). Explicit project
`render`/`install` inputs (`--profiles`/`--resource-root`/`--bindings`) are
all-or-none; else they default from the home.

## Author a profile

Every field sits at the top level of `profiles/<name>/profile.yaml`: `description`, `labels` (a string map, not a list), `extends`, `route`, `permissions`, `tools`, `instructions`, `skills`. A child's `instructions` append after the parent's; `skills` replaces unless omitted.

```yaml
description: Read-only code review
route: local
permissions: {mode: read-only, network: deny, shell: deny}
tools: {allow: [read, search], deny: [write, edit, shell, deploy]}
instructions: {append: [instructions/AGENTS.md]}
skills: [skills/review/SKILL.md]
```

`bindings/local.yaml` names a route, never credentials: `provider`/`model`/`effort` required, optional per-agent `targets` overrides and `roles`. To change an existing route use `mango route set` / `mango route unset` instead of hand-editing (comments survive; invalid or unchanged writes nothing), then apply with `mango use <profile>`. An effort an agent cannot take shows as `NOT APPLIED` in the plan, never silently dropped.

## Validate, preview, check readiness

```bash
mango validate <profile.yaml> --bindings <file> --json
mango doctor --json
mango render <profile-name> --profiles ./profiles --resource-root . \
  --bindings ./bindings/local.yaml --target <name> --target-version <exact> \
  --out ./preview --preview --json
```

`validate` checks one profile offline; `doctor` is read-only; `render` (alias `preview`) writes only beneath a new `--out` directory and never produces an applicable full profile.

## Brief one top-level session

For a profile defining `roles.project-lead`, run `mango brief pilot --role project-lead --project Sol`.
Review stdout and pass it with the assignment to a fresh session. Select `--role worker`
for an ordinary worker. Never infer authority from the directory or label.
This prints instructions only; it neither installs a subagent nor sets a model or permissions.

## Plan, apply, undo

A preview's `applicable: false` does not mean the agent can't be installed: `install` applies the narrow per-agent subset in `docs/public/agents.md` (e.g. the Claude Code and Oh My Pi model settings). A `ready` plan is installable; use `install` rather than hand-writing agent config. `install` always plans first, then repeats the same inputs to apply:

```bash
mango install <profile-name> --target <name>
mango install <profile-name> --target <name> --apply --yes --expect-plan <planID>
mango undo --target <name>   # add --apply --yes --expect-plan <id> to apply
mango status --json          # read-only: recorded profile, in-sync/edited/missing files, source drift
mango use <profile-name>     # switch every managed agent; add --apply --yes --expect-plan <id>
```

Read the plan ID from `--json` as `.planID` (or the text line `plan <id> (ready)`). Targets: `claude-code`, `codex`, `dsh`, `goose`, `hermes`, `oh-my-pi` (not `omp`), `openclaw`, `opencode`, `pi`, optionally `@<version>`. Review the resolved path, field diff, skipped requirements, and plan ID before applying. An existing config is adopted with a backup; a value the user edited after install needs `--override`. A `(blocked)` plan with `conflict` rows means an owned file was edited outside mango. The skill folder in the profile package is canonical; never copy an installed or `~/.agents/skills` copy over it (it has rendered routes, not `{{route.…}}` placeholders).

## Safety boundary

- `init`, `home`, `validate`, and `render` never inspect agent homes, read
  credentials, call providers, or launch target agents.
- `install`/`undo` touch only the planned config path and adjacent
  profile-mango manifests, backups, journals, and locks; never auth stores,
  sessions, plugins, MCP, providers, or the network. Unqualified targets and
  unknown required properties block installation rather than being dropped.
- Known requirements a target cannot install (permissions, tools,
  instructions, skills, roles, unsupported effort) are skipped, not applied: the plan lists them under
  each target (`not installed for this agent: ...`, JSON
  `skippedRequirements`). Pass `--strict` to block instead.
- `mango agents check` is a separate network drift check; skip it
  when offline operation is required.

## References

Relative to this skill directory (`references/`):

- references/profile-authoring.md: profile.yaml fields, skill entries and digests, bindings/local.yaml, per-agent targets, effort handling, role names
- references/route-commands.md: `mango route list|show|set|unset` examples; per-agent role provider overrides
- references/roles-and-files.md: role definitions and subagent files, `globalInstructions`, `agentFiles`, ownership/adoption rules
- references/doctor-and-render.md: `validate`, `doctor` output sample, `render --preview` behavior
- references/install-and-use.md: per-agent profile launch commands, `--default`, `use`, `status`, skills syncing and conflicts
