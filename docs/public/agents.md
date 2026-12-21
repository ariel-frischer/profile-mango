# Agents

What `mango install` writes for each agent, where, and for which
versions. Everything not listed for an agent is skipped and shown in the plan as
`not installed for this agent: ...`, or blocks with `--strict`. No agent gets
authentication, permissions, tools, plugins, MCP, or runtime enforcement.

DeepSeek Harness requires an exact match. For other agents the tested range runs from the tested version up
to the next minor release. Outside the range, or when the agent isn't found,
install normally warns but still plans. Goose CLI requires an exact match.
See [concepts](concepts.md#tested-versions).
`--config <agent>=<path>` replaces any default path below.

## Before a live test

**A working install does not mean a free or OAuth-backed model call.** Mango
writes settings, not credentials, and cannot verify the effective account or
billing route. Before sending any prompt, check the plan's `use it:` command and
destination, the agent's selected provider/model, its active authentication
method, any environment/project/CLI overrides or fallbacks, and the provider's
billing terms or spend limit. Inspect credential status privately: never paste
tokens, full auth files, or unredacted status output. If any of these are unclear,
skip the live test. OAuth or a subscription in one agent does not establish how
another agent is billed. A successful reply still does not prove its billing route.

| Agent | Check before sending a prompt |
| --- | --- |
| [Codex](#codex) | Inspect `<profile>.config.toml` and use `codex --profile <profile>`. Check `codex login status` yourself, but its ChatGPT result cannot prove exact OAuth or rule out external tokens; project config and `-c` can override the model. Do not share status output. |
| [OpenCode](#opencode) | Inspect `agents/<profile>.md` and select it with `--agent`. Check the actual provider account and billing separately; project, explicit, inline, and managed config may override the route. Effort is set as the agent's model `variant` and applies only if that model has a variant of that name; Mango does not authenticate OpenCode. |
| [OpenClaw](#openclaw) | Inspect `~/.openclaw-<profile>/openclaw.json`. Verify profile-specific sign-in, `OPENCLAW_CONFIG_PATH`/`OPENCLAW_STATE_DIR`, per-agent model overrides and fallbacks, then the account's billing. The default profile's credentials are not copied. |
| [Hermes](#hermes) | Inspect `~/.hermes/profiles/<profile>/config.yaml`. Verify sign-in for that profile, CLI/environment overrides and provider fallbacks, then the account's billing. The default profile's credentials are not copied. |
| [Claude Code](#claude-code) | Check the plan's `--settings` path, other active settings layers, the agent's login method and account billing. Mango installs only the model and effort. |
| [Pi](#pi) | Check global and project settings for the effective provider/model, then the agent's active credentials and provider billing. Project settings can win. |
| [Oh My Pi](#oh-my-pi) | Inspect `profiles/<profile>.yml` and use `omp --config <path>`. Check the default model role and any other role selected for the test, then active credentials and provider billing. |

To confirm the files match the profile without calling a model, repeat the
install without `--apply`: `unchanged` means the installed files match the plan,
not that an agent used that route. After the checks above, a minimal live test
for a profile named `sol-daily`:

```bash
codex --profile sol-daily
opencode run --agent sol-daily "Reply with exactly OK."
hermes -p sol-daily -z "Reply with exactly OK."
openclaw --profile sol-daily agent --local --message "Reply with exactly OK." --timeout 30
```

Each prompt makes a model call and may create a session. A reply does not
prove which model served it; check the agent's own model or session details, and
do not override model or thinking while testing. An effort an agent cannot
apply shows in the plan as `effort <value>: NOT APPLIED`.

| Agent | Tested version | Tested range | Default config path |
| --- | --- | --- | --- |
| Claude Code | `2.1.278` | `>=2.1.278 <2.2.0` | `~/.claude/profiles/<profile>.json` next to `~/.claude/settings.json` |
| Codex | `0.157.1` | `>=0.157.1 <0.158.0` | `$CODEX_HOME/<profile>.config.toml` next to `$CODEX_HOME/config.toml`, default `~/.codex/` |
| OpenCode | `2.4.5` | `>=2.4.5 <2.5.0` | `${XDG_CONFIG_HOME:-~/.config}/opencode/opencode.json` |
| Pi | `0.87.1` | `>=0.87.1 <0.88.0` | `~/.pi/agent/settings.json` (or `$PI_CODING_AGENT_DIR`) |
| Oh My Pi | `18.6.0` | `>=18.6.0 <18.7.0` | `~/.omp/agent/config.yml` |
| OpenClaw | `2026.9.5` | `>=2026.9.5 <2026.10.0` | `~/.openclaw/openclaw.json` (or `$OPENCLAW_CONFIG_PATH`) |
| Hermes | `0.21.3` | `>=0.21.3 <0.22.0` | `~/.hermes/config.yaml` (or `$HERMES_HOME`) |
| DeepSeek Harness | `0.2.0-rc.2` | Exact only | `~/.dsh/cordis.patch.yml` (or `$DSH_HOME/cordis.patch.yml`) |
| Goose CLI (Linux) | `1.64.0` | exact only | `${XDG_CONFIG_HOME:-~/.config}/goose/config.yaml` or `$GOOSE_PATH_ROOT/config/config.yaml` |

The evidence behind every row is in the developer
[target evidence ledger](../dev/target-evidence.md).

Plan headers show the installed version when detected. An installed binary outside
the tested range blocks dsh and Goose; for other agents it adds `(tested <range>)` and a warning. The adapter's qualified
settings contract is unchanged. For edited Mango-owned OpenCode profile agents,
`--override` lists an `override` file action and preserves edited bytes in a backup
before replacement (unless backups were explicitly disabled). Unowned collisions
and explicit `--agent` destinations remain protected.

## Claude Code

- **Installs:** the top-level `model` and, for `low`, `medium`, `high`, or
  `xhigh` effort, `effortLevel` in an emulated named profile:
  `profiles/<profile>.json` next to `settings.json`. Start it with
  `claude --settings <path>`, printed by the plan as `use it:` (the file
  actually written, also beside an explicit `--config`). `settings.json`
  is not changed unless you pass `--default`, which also writes these there
  so plain `claude` uses them. Claude Code has no native named profiles; this is
  a profile-mango file-placement convention over the qualified `--settings`
  consumption.
- **Route:** needs provider `anthropic` and native transport. The `init`
  starter bindings already include a `claude-code` override for this.
- **Caveats:** provider and sign-in are not set. Other efforts (such as `max`)
  are shown in the plan as `effort <value>: NOT APPLIED`. Project, managed, or
  command-line settings, `--effort`, and `CLAUDE_CODE_EFFORT_LEVEL` can override
  the user file. An existing `settings.json`
  must not be empty.
- **Skills:** with `mango use` or `--default`, each `skills` folder is
  copied whole to `~/.claude/skills/<name>/`. A named profile lists skills
  as not installed. Removing a skill later deletes the files profile-mango
  wrote, or restores a file it replaced.
- **Global instructions:** `globalInstructions` can own `~/.claude/CLAUDE.md`
  (documentation-backed only), written with `mango use` or `--default`.
- **Roles:** with `mango use` or `--default`, each profile role becomes
  `~/.claude/agents/<role>.md` with its bound `model` (provider `anthropic`
  only) and `effort` (`low` to `max`). Checked against installed `2.1.280` and
  `2.1.281` binaries, not `2.1.278` itself.
- **Agent files:** `agentFiles.claude-code` copies native `.md` subagent files
  unchanged to `~/.claude/agents/`, with `mango use` or `--default`.
- [Reference](../dev/agents/claude-code.md)

## Codex

- **Installs:** a native Codex profile: `model_provider`, `model`, and
  `model_reasoning_effort` in `<profile>.config.toml` next to `config.toml`.
  Start it with `codex --profile <profile>`. `config.toml` is not changed
  unless you pass `--default`, which also writes the same three settings there
  so plain `codex` uses them. Each profile you install gets its own file.
- **Blocks:** a legacy `profile = ...` line, or a `[profiles.<profile>]` table
  with the same name, in `config.toml`. Codex 0.157.1 refuses to start with
  either one, so remove or move it first. Other `[profiles.*]` tables are kept.
- **Route:** needs provider `openai`, native transport, OAuth, and effort
  `none`, `minimal`, `low`, `medium`, `high`, or `xhigh`. Any other route blocks.
- **Caveats:** profile-mango never writes or reads login data, and installing
  doesn't prove you're signed in with OAuth. Run `codex login status` yourself.
  It tells an API key apart from a ChatGPT login, but not Codex-managed OAuth
  from externally supplied tokens. Don't share its output. Trusted project
  config and `-c` overrides can replace these values at run time, and so can
  an admin-managed `requirements.toml` provider setting. Codex
  treats a `--profile` name with no file as empty, so a mistyped name silently
  runs your default settings. Model availability and effort enforcement haven't
  been verified.
- **Skills:** with `mango use` or `--default`, each `skills` folder is
  copied whole to `~/.agents/skills/<name>/` (under your home directory, not
  `CODEX_HOME`; Oh My Pi and OpenCode read it too). A named profile lists
  skills as not installed. Removing a skill later deletes the files
  profile-mango wrote, or restores a file it replaced.
- **Global instructions:** `globalInstructions` can own `$CODEX_HOME/AGENTS.md`,
  written with `mango use` or `--default`. An existing `AGENTS.override.md`
  is read instead of it.
- **Roles:** with `mango use` or `--default`, each profile role becomes
  `~/.codex/agents/<role>.toml` with `developer_instructions` and its bound
  model and effort (`none` to `xhigh`; others are `NOT APPLIED`).
- **Agent files:** `agentFiles.codex` copies native `.toml` role files
  unchanged to `~/.codex/agents/`, with `mango use` or `--default`.
- [Reference](../dev/agents/codex.md)

## OpenCode

- **Installs:** a named primary agent definition, `agents/<profile>.md` next
  to `opencode.json` (or `opencode.jsonc`), with the route's model and the
  profile's instructions in order, and the effort as the agent's model
  `variant`. The instructions replace that agent's
  built-in prompt. Start it with `opencode --agent <profile>`. `opencode.json`
  is not changed unless you pass `--default`.
- **`--default` also writes:** the top-level `model` (as `provider/model`)
  in `opencode.json`. It also removes the `SKILL.md` and `skills.paths`
  entry that older profile-mango versions wrote next to the config.
- **Explicit agents:** `--agent opencode=primary:<name>` or
  `subagent:<name>`, with `--config opencode=<path>` ending in
  `agents/<name>.md`, writes the same kind of definition at that path
  instead of the default one. A primary agent becomes selectable, not
  active, and a subagent becomes available for delegation. Neither enforces
  permissions.
- **Caveats:** OpenCode applies the effort `variant` only when the agent's
  model defines a variant of that name, and otherwise silently uses the model
  default; the `--default` top-level model carries no effort. Efforts with no
  built-in variant (such as `ultra`) are shown as `effort <value>: NOT APPLIED`.
  Provider options are not set. Edited or unowned agent files are never
  overwritten, even with `--override`.
- **Skills:** with `mango use` or `--default`, each `skills` folder is
  copied whole to `~/.config/opencode/skills/<name>/`; every skill's
  `SKILL.md` must set `name`. A named profile lists skills as not installed.
  Removing a skill later deletes the files profile-mango wrote, or restores
  a file it replaced.
- **Global instructions:** `globalInstructions` can own
  `~/.config/opencode/AGENTS.md`, written with `mango use` or `--default`.
  OpenCode also reads `~/.claude/CLAUDE.md`.
- **Roles:** with `mango use` or `--default`, each profile role becomes a
  subagent, `~/.config/opencode/agents/<role>.md`, with its bound model and
  effort `variant`.
- **Agent files:** `agentFiles.opencode` copies native `.md` agent files
  unchanged to `~/.config/opencode/agents/`, with `mango use` or `--default`.
- [Reference](../dev/agents/opencode.md)

## Pi

- **Installs:** `defaultProvider`, `defaultModel`, and `defaultThinkingLevel` in
  the global `settings.json`.
- **Caveats:** a project `.pi/settings.json` overrides the global file.
- **Global instructions:** `globalInstructions.home` can own `~/AGENTS.md`,
  written by every Pi install (Pi has no named profiles). Pi reads it in every
  folder under your home directory; an existing `~/AGENTS.override.md` is read
  instead. The file is shared: Codex, OpenCode, Oh My Pi, and Claude Code read
  it only in some folders (for example outside a Git repository), so
  profile-mango writes it only when Pi is part of the install.
- [Reference](../dev/agents/pi.md)

## Oh My Pi

- **Installs:** `modelRoles.default` as `provider/model:effort`, plus the
  model slots of each bound role: semantic names map as `worker`: `task`;
  `planner`: `plan`, `slow`; `research`: `smol`; `tiny`: `commit`, `tiny`.
  Other valid role names map directly, e.g. `code` → `modelRoles.code`.
  It also writes `task.maxEffort` from `subagentMaxEffort`, in an emulated named profile:
  the overlay `~/.omp/agent/profiles/<profile>.yml`. Start it with
  `omp --config <path>`, printed by the plan as `use it:`. `config.yml` is not
  changed unless you pass `--default`, which also writes these there so plain
  `omp` uses them. Effort stays on each selector; `defaultThinkingLevel`, which
  applies to models you pick by hand, is left alone. Native `omp --profile`
  moves sign-in and sessions too, so it is not used.
- **Roles:** with `--default` or `mango use`, each profile role becomes
  `~/.omp/agent/agents/<role>.md`, whose `model: "@<slot>"` resolves the slot
  above, so model and effort come from the active config.
  Binding-only roles (no profile definition) set model slots without agent
  files. Custom files reference `@<name>`; consumers must request that slot.
  A semantic alias and a direct name claiming the same slot fail closed.
- **Agent files:** `agentFiles.oh-my-pi` copies native `.md` agent files
  unchanged to `~/.omp/agent/agents/`, with `mango use` or `--default`. A
  file named like a bundled agent, such as `scout.md`, replaces it.
- **Skills:** with `mango use` or `--default`, each `skills` folder is
  copied whole to `~/.omp/agent/skills/<name>/`. A named profile lists
  skills as not installed. Removing a skill later deletes the files
  profile-mango wrote, or restores a file it replaced.
- **Global instructions:** `globalInstructions` can own `AGENTS.md` and
  `RULES.md` in `~/.omp/agent`, written with `mango use` or `--default`.
- **Caveats:** the overlay wins over global and project config; slots it does
  not set still come from them, and command-line `--model`/`--thinking` still
  win. Omp refuses to start if the `--config` file is missing, so undoing the
  profile breaks aliases that point at it. Unbound model slots (such as
  `memory`, `image`, `web`, `speech`, `dictation`, and `judge`) and provider
  options are left alone; an unset `memory` slot falls back to `tiny`. A legacy
  `providers.tinyModel` in the same file is put in front of the `tiny` slot
  when Oh My Pi loads it. In `config.yml`, a slot or `task.maxEffort` a later
  profile no longer sets gets its pre-install value back, or is removed if
  profile-mango added it.
- [Reference](../dev/agents/oh-my-pi.md)

### Model presets (omp 18.6.0)

Every binding route becomes a preset named `mango-<route>`, using that route's
Oh My Pi overrides. Non-alphanumeric bytes other than `-` are escaped as
`_hh` (hex), so names are deterministic and cannot collide with each other.
With `--default` or `mango use`, presets go in global `config.yml`, where
`/modelpreset save` writes. Overlay-only installs keep them in
`profiles/<profile>.yml`; omp lists them when that overlay is loaded, but its
role assignments can shadow a switch into global config. Prefer the default
install and launch without the overlay when switching presets interactively.

In omp, use `/modelpreset switch mango-opus55`, or open `/models` → Roles
and press Ctrl+←/→. Each preset contains `default`, `task`, `plan`, `slow`,
`smol`, `tiny`, and `commit`, with `:effort` suffixes from the same portable
role mapping as the applied profile. An unbound portable slot uses the
route's default selector: omp clears roles a preset omits. A route's effort
also sets the preset's `defaultThinkingLevel` (omitted when effort is unset).
Each preset also carries every unmanaged `modelRoles` selector from the target
config (for example unbound `code`, `review`, or `web`), so omp's whole-snapshot
switch does not clear them. Binding one of those names makes its config field
managed; the binding wins over the carried value, and dropping it restores its
prior value or removes a Mango-created slot. Re-running `mango use` refreshes
shared carried values and overlay-only presets. If existing Mango-owned global
presets carry different values for the same unmanaged slot (such as `code`),
each keeps its own value while that slot remains active. An edited preset still
requires review and `--override` to record the change. Status matches the complete
recorded snapshot, including these carried selectors; a different unmanaged
selector is not a preset match, but remains unmanaged under normal drift rules.

A preset switches **only roles and default thinking**. `task.maxEffort`,
AGENTS/RULES, skills and agent files stay as the applied Mango profile set
them. Use `mango use <profile>` for a full profile switch.

The plan lists each preset entry; the manifest records its owned key and
semantic value hash. User presets with different names and their comments are
preserved. A same-name user preset is a conflict; explicit `--override` adopts
it with a create-only backup. Removed binding routes release only owned
presets, restoring any adopted entry. Undo restores the transaction's prior
file bytes under the usual drift/backup checks.

After an omp preset switch, `mango status` reports the matching Mango route
instead of generic role drift. Matching requires the complete roles, the
preset's recorded thinking default, and an unchanged manifest-owned preset.
Partial matches and user role edits still count as edits. Status also reports
when the switched route's subagent cap differs from the applied cap; presets
cannot switch that cap. JSON exposes `targets[].modelPreset` with `name`,
`route`, `taskMaxEffort`, `routeSubagentMaxEffort`, and `maxEffortDiffers`.
This describes the selected config file, not live session or overlay state.

`mango use` recognizes a complete owned-preset switch and names the route it
will overwrite, without requiring `--override` for those role changes.
Other owned edits still require the usual override. Undo retains its existing
whole-transaction drift protection; after omp changes the config, inspect
the undo plan and explicitly use `--override` to restore its prior bytes.



## OpenClaw

- **Installs:** a native OpenClaw profile: `agents.defaults.model.primary`
  (as `provider/model`) and `agents.defaults.thinkingDefault` in
  `~/.openclaw-<profile>/openclaw.json`. Start it with
  `openclaw --profile <profile>`. `~/.openclaw/openclaw.json` is not changed
  unless you pass `--default`, which also writes the same two settings there.
  A profile named `default` is OpenClaw's default config, so it is written in
  place.
- **Skills:** each `skills` folder is copied whole to the `skills` folder of
  every config written: `~/.openclaw-<profile>/skills/<name>/`, and
  `~/.openclaw/skills/<name>/` with `--default` or `mango use`. Removing a
  skill later deletes the files profile-mango wrote, or restores a file it
  replaced.
- **Agent allowlist:** `--agent openclaw=<id>` also sets
  `agents.entries.<id>.skills` to the profile's skill names, which replaces
  `agents.defaults.skills` for that agent. The agent must already be defined
  in a config the install writes (the main config needs `--default`).
  Later installs keep that allowlist in step; `--agent` with another id, or a
  profile without skills, puts the previous list back.
- **Blocks:** named installs when the main config isn't at
  `<home>/.openclaw/openclaw.json` (a relocated `--config` or
  `OPENCLAW_CONFIG_PATH`). The profile location follows OpenClaw's home, not
  the config file. If you set `OPENCLAW_HOME`, pass
  `--config $OPENCLAW_HOME/.openclaw/openclaw.json`.
- **Caveats:** a new profile has its own state folder, with no sign-in,
  sessions, or plugins from your default profile. profile-mango doesn't copy
  them. An exported `OPENCLAW_CONFIG_PATH` or `OPENCLAW_STATE_DIR` still wins
  over `--profile`, and skills are then read from that state folder. Fallbacks,
  other per-agent overrides, and provider options are left alone. A per-agent
  model setting can still win over the default.
- [Reference](../dev/agents/openclaw.md)

## DeepSeek Harness (`dsh`)

For a profile with `routeRef: primary`, set the following in `bindings/local.yaml`:

```yaml
routes:
  primary:
    provider: deepseek-official
    transport: native
    authentication: api-key
    model: deepseek-flash
    effort: high
```

For a shared route, put those five fields under `targets.dsh` instead.
`deepseek-v4-pro` is also supported. Configure the API key in dsh itself.
Account grants, other providers and ambiguous routes are blocked. Only `low`
and `high` effort are qualified. Other efforts are listed as skipped; `--strict`
blocks skips. A new overlay without an effort uses the provider default.

```sh
mango doctor --target dsh
mango render coding --target dsh --preview --out ./dsh-preview
mango install coding --target dsh
```

After applying the reviewed plan, use `dsh --profile headless --patch ~/.dsh/mango-coding.patch.yml`
with your task, or use the resolved command in the plan. This is a model overlay,
not a new plugin bundle. `--default` and `mango use` also update the home patch,
which affects **all profiles**. Later `--patch` files can override it. Use a named
overlay alone if the home patch has a custom model row or complex YAML.
Mango does not install dsh plugins, instructions, skills, roles, tools or permissions.

## Goose CLI

Goose always reads the main settings file for this install. `GOOSE_PATH_ROOT`
takes precedence over `XDG_CONFIG_HOME`. Check that `goose --version` prints
`1.64.0` (the AI CLI, not the database migration command). Mango blocks a
missing, unreadable or different version even with `--config`.

For an existing `local` route, add this entry under `routes.local.targets`
in `bindings/local.yaml`, choosing a model your local Ollama already serves:

```yaml
goose:
  provider: ollama
  model: qwen:7b
  authentication: none
  transport: native
```

Alternatively use `provider: openai` or `provider: anthropic` with
`authentication: api-key` if you already configured that provider in Goose.
The default `oauth` binding is rejected. Mango does not provision credentials,
check account identity, or test model availability.

```sh
mango render default --target goose --preview --out ./goose-preview
mango install default --target goose
# Review the path, skipped requirements and diff; run the printed apply command.
mango status --target goose
mango use default --target goose
mango undo --target goose
```

Only `GOOSE_PROVIDER` and `GOOSE_MODEL` change. Environment variables of the
same names and `goose run --provider ... --model ...` can override them.
`status` checks the file, not the effective session. Effort, roles, instructions,
skills, permissions and tool policies are skipped when requested. `--strict`
blocks on skips, including the route's effort.

**Optional lean setup:** In Goose, disable all extensions except Developer,
including Apps and Extension Manager. Omitting their keys can leave bundled
defaults enabled. To narrow Developer further, set `available_tools: [shell,
edit, write]` on the existing `extensions.developer` entry. The isolated
1.64.0 probe saw 17 tools by default, 6 with Developer alone, and 4 with this
list: Goose supplied `load_skill` separately. This is not a permission boundary.
Mango leaves these settings alone. [Probe details](../dev/agents/goose.md).

## Hermes

- **Installs:** a native Hermes profile: `model.provider`, `model.default`,
  and `agent.reasoning_effort` in
  `<hermes-home>/profiles/<profile>/config.yaml`. Start it with
  `hermes -p <profile>`. `~/.hermes/config.yaml` is not changed unless you
  pass `--default`, which also writes the same three settings there. A
  profile named `default` is Hermes' own default config, so it is written in
  place.
- **Caveats:** a new profile has its own state directory, with no memories,
  sessions, skills, or credentials from your default profile. profile-mango
  doesn't copy them. Reserved Hermes profile names (`hermes`, `test`, `tmp`,
  `root`, `sudo`) are blocked, matching what `hermes -p` itself refuses.
  `hermes -p` only looks under `$HERMES_HOME` (or `~/.hermes`), so a
  `--config` elsewhere is blocked for any profile other than `default`. Undo
  removes the profile directory again if install created it and it is empty.
- [Reference](../dev/agents/hermes.md)

## Not supported

Other agents are not supported yet; see the [roadmap](../../ROADMAP.md).

`~/AGENTS.md` is written only through Pi, see [Pi](#pi). Without Pi in the
install, other agents list it under "not installed for this agent".
