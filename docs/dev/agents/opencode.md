# OpenCode configuration reference

**Reference date:** 2026-12-07. **Status:** profile-mango has an exact-version,
inert preview renderer and bounded installation for OpenCode `v2.4.5` (the V2
config and agent format). OpenCode `1.18.31` is no longer a supported target; its
evidence is retained in [target evidence](../target-evidence.md) as history.

An install without `--agent` writes a Mango-owned primary agent definition
(model and instructions) to `agents/<profile>.md` beside the config by
default; an explicit `--agent opencode@2.4.5=primary:name` or `subagent:name`
writes the same kind of definition at an explicit `--config` path instead.
`opencode.json`/`opencode.jsonc` is left byte-identical unless `--default` is
also passed, which additionally patches the top-level `model` field in that file
and writes the profile's skill folders to `skills/<name>/` beside it. Native
isolated consumption is verified for the generated agent's id, mode, model,
variant and prompt. Authentication identity, full precedence, default activation,
delegation, and permission/tool enforcement remain unverified.

## Immutable release evidence

The adapter is qualified against the official `anomalyco/opencode` repository,
release tag `v2.4.5`, commit `891bb1ba27226896e237752663fa4d9e5067ed1d`:

- source tag: <https://github.com/anomalyco/opencode/tree/v2.4.5>
- source archive SHA-256: `053bcf461a4a9e9fdaa61a78e3b184689da1dbf91bded696b6dc29cd4843a20f`
- Linux x64 release archive SHA-256: `51a439e5522d4dd05c2ac8e97cf3cfddeffdc3d4116f644acb901741d940fdff`
- extracted Linux x64 binary SHA-256: `2447043d446e3de367d76f2b9b46983d317c53ec058e020178b13ec096c02181`
  (identical to the Arch package binary `/usr/lib/opencode/opencode` observed on 2026-12-07)

| Source file | SHA-256 |
| --- | --- |
| `packages/core/src/config.ts` | `300746d4f376d7865fc70c9d91e3f373185e3815c08ba8a9846a693a0abf7cf1` |
| `packages/core/src/config/normalize.ts` | `0ff62f69879217d5d194708c0733f4292e46756b31d023b889de3908f88d9bcc` |
| `packages/core/src/config/plugin/agent.ts` | `8318fef5810857989444e4f4857192e5ad7a4b68aad8804b092c2acd7085a524` |
| `packages/core/src/config/plugin/skill.ts` | `c07301ef29aec5465c616dd6eecb8974fc39e95aa06d2ad10d7e68a20abdba56` |
| `packages/core/src/instruction-discovery.ts` | `0ab405aefe59668db98ea40a635a2f97c2ced0e5a47d272bfcf8fc5236bcd632` |

The mutable config schema snapshot (`https://opencode.ai/config.json`) had SHA-256
`6fd8a9c85642667353c4ad7237a8793a806235c0a3606de6f6aa48d79c9be9b9`; it is
context, not immutable release evidence.

## V2 format changes that matter to Mango

- **Model and effort:** an agent's `model` is `provider/model#variant`
  (`agent.ts` parses the suffix into `model.variant`). Mango writes effort as that
  suffix; V1 `model` + separate `variant` frontmatter is still read through the
  legacy migration path, but Mango no longer emits it.
- **Skills:** V2 auto-discovers `<config dir>/skills/<id>/SKILL.md`, plus
  `~/.agents/skills` and `~/.claude/skills` compatibility roots. The folder name is
  the skill ID; frontmatter `name` is optional, so Mango no longer blocks a skill
  that omits it. Top-level `skills` in config is an array in V2; Mango preserves
  such an array unchanged and never writes the V1 `skills.paths` object to a V2
  config.
- **Instructions:** global `${XDG_CONFIG_HOME:-~/.config}/opencode/AGENTS.md`
  plus the config `instructions` array; `CLAUDE.md` stands in where no `AGENTS.md`
  exists (`instruction-discovery.ts`).
- **Permissions:** a list of `{action, resource, effect}` rules (`bash` became
  `shell`, `task` became `subagent`). Mango does not translate profile
  permissions for OpenCode; a profile that requires them stays blocked.
- **MCP** moved under `mcp.servers`. Mango never reads or writes MCP, plugins,
  providers, or auth.
- `debug config` lists source documents without a merged view; unknown keys are
  dropped and a malformed custom config file is skipped rather than rejected.

## Inert adapter boundary

The adapter emits this deterministic candidate when the route is complete and uses
native transport:

```jsonc
// profile-mango: INERT PREVIEW ONLY
// NON-APPLICABLE: candidate syntax for OpenCode 2.4.5.
// This is not an active OpenCode config.json or config.jsonc. Authentication, provider options, effort, delivery, precedence, plugins, MCP, and enforcement are unverified.

{
  "model": "provider/model",
}
```

The renderer remains `applicable: false`; install support is qualified separately
below.

## Narrow install-capable subset

With `--default`, `mango install` also patches the top-level `model` field in the
resolved OpenCode config file, alongside the named agent definition. This
main-config mode requires exact target `opencode@2.4.5`, native transport, and a
profile with no permission or tool requirements. Existing unowned or externally
edited config files require `--override`.

The patcher validates a top-level JSONC object, changes only the model string span,
and fails closed on malformed input, duplicate or non-string model fields,
unsupported encoding, or ambiguous syntax. Comments, unknown keys, MCP servers,
plugins, provider options, and unrelated bytes are preserved. Application reuses
create-only backups, drift checks, atomic replacement, ownership manifests,
journals, rollback, and guarded recovery. Earlier installs that added a
`SKILL.md` beside the config plus a `skills.paths` entry are released on the next
`--default` install.

## Named agent definitions

An install without `--agent` writes a primary agent definition to
`agents/<profile>.md` beside the resolved config and reports `use it: opencode
--agent <profile>`. Explicitly, `--agent opencode@2.4.5=primary:name` or
`subagent:name` requires `--config opencode=<path>` ending `agents/name.md`. Only
simple lowercase names are accepted; OpenCode built-ins (`build`, `plan`,
`general`, `explore`, `compaction`, `title`, `summary`) are reserved. Frontmatter
sets `mode` and `model: "provider/model#effort"`; ordered instruction resources
form the body, which replaces the agent's stock prompt.

The opt-in `TestOpenCodeGeneratedAgentNativeProbe` (2026-12-07) ran the exact
binary above via `debug agents --standalone` under a cleared environment,
synthetic home/XDG/config/auth, empty `/etc`, network/PID/IPC isolation, dropped
capabilities and a timeout. Primary and subagent definitions resolved to the
generated id, mode, `openai/gpt-5.6`, variant `high`, and ordered prompt
sentinels; changed mode, model, variant, prompt and a missing variant changed the
resolved values; a wrong file name was not consumed. Source definitions stayed
byte-identical and the probe state was restored to its original inventory. This is
loader consumption, not a model call, session, delegation or enforcement.

## Effort as model variant

Built-in reasoning variants are `none`, `minimal`, `low`, `medium`, `high`,
`xhigh`, and `max`, per provider and model. The installer appends a supported
route effort as `#<effort>`; any other effort (such as `ultra`) is listed as
`effort <value>: NOT APPLIED` and blocks with `--strict`. If the model has no
variant of that name, OpenCode uses the model default; the plan warns about this.
The main-config `model` written with `--default` carries no effort.

## Global instruction files

`globalInstructions` may own `AGENTS.md` in `${XDG_CONFIG_HOME:-~/.config}/opencode`,
written only when the profile is the default (`mango use`, `install --default`),
with whole-file ownership, create-only backup, drift checks, release on `use`, and
undo. OpenCode does not own `globalInstructions.home`.

## Role subagent files

Each declared profile role becomes
`${XDG_CONFIG_HOME:-~/.config}/opencode/agents/<role>.md` (only when the profile is
the default), with `description`, `mode: subagent`, and, when the route binds the
role, `model: "provider/model#effort"`. The body is the role's `instructions`
resource, else its description. Profile `agentFiles.opencode` copies native `*.md`
files verbatim into the same directory; mango does not parse them, so they must
already use the V2 format.

## Skill folders

`--default` writes each profile skill to `<config dir>/skills/<name>/`, which V2
discovers natively (`config/plugin/skill.ts`). Named installs skip skills because
OpenCode skills are global, not per-agent.

## Remaining blockers

- complete precedence and per-field provenance
- authentication identity and credential selection
- effort for models without a matching variant or for the main-config model
- active primary selection and runtime subagent delegation
- permission and tool equivalence or enforcement
- plugin and MCP discovery or enforcement
