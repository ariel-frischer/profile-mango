# Install, Use, Status, and Skill Syncing

Agents with named profiles, native or emulated, get the profile under its own
name and leave the agent's default settings alone; the plan prints
`use it: <command>` (Codex: `codex --profile <profile-name>`, from
`$CODEX_HOME/<profile-name>.config.toml`; OpenClaw: `openclaw --profile <profile-name>`,
from `~/.openclaw-<profile-name>/openclaw.json`; Claude Code, which has no native
profiles: `claude --settings ~/.claude/profiles/<profile-name>.json`; OpenCode:
`opencode --agent <profile-name>`, from `agents/<profile-name>.md` beside `opencode.json`;
Hermes: `hermes -p <profile-name>`, from `<hermes-home>/profiles/<profile-name>/config.yaml`;
DeepSeek Harness: `dsh --profile headless --patch ~/.dsh/mango-<profile-name>.patch.yml`;
Oh My Pi, emulated: `omp --config ~/.omp/agent/profiles/<profile-name>.yml`).
Add `--default` to also write the agent's default settings. Agents without
profiles are installed as their default settings, with a plan note saying so.
Without `--config`, plans use the target's documented default config path.
Review the resolved path, field diff, skipped requirements, and plan ID
before applying. An existing config is adopted with a backup; a
Mango-installed value the user later edited needs `--override`, and
`--non-interactive` never grants consent by itself. `undo` (alias `restore`)
restores the latest committed install, or an explicit `--original-plan <id>`. Scripts read the plan ID from `--json` as `.planID` (install, use, and undo; undo also reports `originalPlanID`), or from the text line `plan <id> (ready)`. Outside the tested range, plans warn except for dsh and Goose, which require `0.2.0-rc.2` and `1.64.0` respectively.

Goose CLI requires Linux and exactly 1.64.0. It writes `GOOSE_PROVIDER` and
`GOOSE_MODEL` in the main config only. Use an explicitly selected native
Ollama/none, OpenAI/api-key or Anthropic/api-key route. Never infer consent
to replace OAuth with an API-key route.

For `dsh`, require an explicit `deepseek-official` / `native` / `api-key`
route with `deepseek-flash` or `deepseek-v4-pro`. Only low/high effort is
qualified. `--default` and `use` affect all profiles via `cordis.patch.yml`.

`mango use <profile>` switches every managed agent (or `--target`/`--all`) to
the profile as its default, with the same plan-then-`--apply --yes
--expect-plan <id>` consent. A `(blocked)` plan with `conflict` rows means an
owned file was edited outside mango: review the file rows with `-v`, then rerun the
plan with `--override` (or `--target` the unaffected agents). Global files the
new profile does not write are released: deleted if profile-mango created them,
restored from the backup if adopted. `mango status [--json]` is read-only: per agent the recorded profile,
each owned file `in-sync`/`edited`/`missing`, and `sources:
current`/`changed`/`unknown` against the current profile files and bindings.
Each agent is labeled at its installed version (same `--version` probe as
install plans), e.g. `codex@0.155.1 (tested 0.157.1)` when it differs from the
tested adapter version; `--json` adds `versionCheck`
(`binary`, `qualified`, `range`, `detected`, `status`).

```bash
mango status --json
mango use <profile-name>            # add --apply --yes --expect-plan <id>
```

`mango use` only covers agents already managed (see `status`). To bring a new
agent under a profile, first run `mango install <profile> --default --target
<name>`. With `use` or `--default`, Claude Code, Codex, Oh My Pi, and OpenCode
copy each skill folder whole into their skills folder (Codex:
`~/.agents/skills`); named profiles list skills as not installed, and switching
to a profile without a skill removes its files or restores the replaced ones.
OpenClaw copies skills beside every config it writes, named profiles included
(`~/.openclaw-<name>/skills`); `mango install <p> --target openclaw --agent
openclaw=<id>` also sets that existing agent's `agents.entries.<id>.skills`
allowlist, which later installs keep and a switch gives back.

The skill folder in the profile package is canonical; installed copies are
output. Never copy an installed or `~/.agents/skills` copy over the package
folder: it has rendered routes instead of `{{route.…}}` placeholders and may be
older. `mango status` lists skills whose global copy differs and which side is
newer; port a newer global edit into the package by hand. An install conflicts
on an unmanaged skill file newer than the package copy unless `--override`.
