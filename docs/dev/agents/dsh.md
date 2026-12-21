# DeepSeek Harness 0.2.0-rc.2

2026-12-21, Linux x86_64, Node 26.14.0. The installed
[@deepseek-ai/dsh release](https://www.npmjs.com/package/@deepseek-ai/dsh/v/0.2.0-rc.2)
is the harness, not a provider in another agent. `lib/bin.js` SHA-256:
`1a03dee18683483ff6a1b27b2a1e650230da6bcca9a0f55f7d81b3308c3f307f`.
The local package README and `lib/profile-boot-BZ2ZjNWi.js` describe bundle
order, then `profiles/<name>/cordis.patch.yml`, then the home patch, then
command-line overlays. The home defaults to `~/.dsh`; Mango accepts an
absolute `DSH_HOME`. An explicit `--config` changes the file Mango edits,
not dsh's search path.

## Reproduce

With that release already installed via mise, from the repository root:

```sh
bash scripts/probe-dsh.sh "$(dirname "$(mise which dsh)")/.."
```

The probe pins the launcher, composition and dump modules, checks `--version`,
and calls `--profile headless --dump-config` in a 20-second Bubblewrap sandbox
with isolated network, PID and IPC namespaces, blank environment, disposable
HOME and no personal files or host sockets. The stock dump selected
`deepseek-official` / `deepseek-flash`. The [golden home patch](../../../pkg/profilemango/testdata/dsh/pro.patch.yml)
selected `deepseek-v4-pro` / `high`; an explicit overlay won with
`deepseek-flash` / `low`. Relocated home selection worked without effort.
Only composition was observed. The installer checks the exact CLI version
string, not the package's integrity or the current plugin composition.

## Scope

The bundled `dsh-base/cordis.patch.yml` and `dsh-agent-default-model/lib/index.js`
define the selection. `dsh-llm-deepseek` and `dsh-llm-deepseek-api-key` document
Messages transport, the two catalog IDs and the distinction between
`deepseek-official` (API key) and `deepseek-account` (grant). Endpoint,
credentials, account, model availability, session overrides and billing were
not inspected. No inference or plugin boot was requested.

Cordis replaces the entire row config. Mango accepts unrelated simple block
rows by id, preserving their bytes, and a canonical trailing model row. It
rejects ambiguous layers and extra selection settings rather than rewriting
them. Named overlays are separate files. Neither path qualifies prompts,
skills, tools, permissions, subagent roles, extensions, MCP or runtime enforcement.
See the [user example](../../public/agents.md#deepseek-harness-dsh).
