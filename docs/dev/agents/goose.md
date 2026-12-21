# Goose CLI 1.64.0 (Linux x86_64)

On 2026-12-21 the installed [AAIF Goose CLI](https://github.com/aaif-goose/goose/releases/tag/v1.64.0)
reported `1.64.0`. The tested executable's SHA-256 is
`643e6d7157a5ed4c417e2e4b5a4c00551239e2adb2fb46a60bd3ac4d5b4c8d3b`.
This pins the probe, not all distributions with that version. The CLI install
gate checks the bare version report, not binary provenance. The unrelated
database migration CLI is not a target.

## Reproduce

On the tested Linux layout (`/usr`, merged `/lib` and `/lib64`, system CA
bundle, bubblewrap, Python 3 with PyYAML), run:

```sh
PROFILE_MANGO_GOOSE_BIN=/absolute/path/to/goose go test ./pkg/adapters/goose -run TestGooseNativeConfig -count=1 -v
go test ./cmd/mango -run Goose
```

[Native test](../../../pkg/adapters/goose/native_test.go): hash-check a disposable
copy before execution, clear the environment, isolate network, PID, IPC and
mount namespaces, hide personal homes and sockets, and bound execution by
timeout. `info -v` reported generated provider/model values for OpenAI,
Anthropic and Ollama. A second invocation reported synthetic environment
overrides. `info` found `~/.config/goose/config.yaml`, then the XDG relocation,
then `$GOOSE_PATH_ROOT/config/config.yaml` with both variables set. `run --help`
describes `--provider` and `--model` overriding the environment. Resumed
sessions, profiles and other precedence layers are unverified.

[Mock probe](../../../pkg/adapters/goose/tools_probe.py): a private loopback
HTTP sink with a synthetic key captured the first tool-bearing OpenAI request
and rejected it. No inference or tool execution. The requested model and
`.goosehints` sentinel appeared in the request. `skills list` found a synthetic
`~/.config/goose/skills/mango-demo/SKILL.md`. Default settings exposed 17 tools;
explicitly disabling all but Developer exposed `edit`, `load_skill`, `read_image`,
`shell`, `tree`, `write`. `available_tools: [shell, edit, write]` retained those
three plus `load_skill`. Discovery does not prove skill loading, prompt
precedence or closed permissions. No provider-independent effort was qualified.

## Install boundary

The [user example](../../public/agents.md#goose-cli) lists accepted native
bindings. Only two top-level string selectors are edited; no auth, endpoint,
extension or fallback changes. Ambiguous YAML, duplicate keys, aliases,
multiple documents and complex selector syntax block. CLI tests exercise
explicit consent, skips, strict rejection, redacted unrelated state,
idempotence, switching, drift and restoration across two generations. Human
plans show the resolved destination; JSON reports source and file name per
the shared path-privacy contract. Neither a mock nor config inspection
establishes account identity, real model availability or runtime enforcement.
