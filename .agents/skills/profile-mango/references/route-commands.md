# Changing Routes (`mango route`) and Per-Agent Role Overrides

To change an existing route, use `mango route set` instead of hand-editing the
bindings file: it edits only the affected lines (comments survive), creates a
missing `targets.<agent>`/`roles.<role>` entry, validates like install, and
writes nothing when invalid or unchanged. `mango route unset` removes fields and
prunes emptied entries. An effort no agent uses only warns. Then apply with
`mango use <profile>`.

```bash
mango route list                                   # routes + profiles using each
mango route show sol --target oh-my-pi [--json]    # as written + effective route
mango route set sol --target oh-my-pi --effort medium --dry-run
mango route set opus55 --role research --model gpt-6-luna
mango route set luna --target codex --role research --provider openai  # targets.codex.roles.research
mango route unset sol --target oh-my-pi effort     # provider|model|effort|subagent-max-effort
```

`targets.<agent>.roles.<role>: {provider?, model?, effort?}` changes a role the
base `roles` already binds for one agent (e.g. ChatGPT OAuth is `openai-codex`
on Oh My Pi but `openai` on Codex); an unbound role fails. Agents filter role providers:
Claude Code role files take only `anthropic` models and Codex only its OpenAI
provider; another provider leaves that role file without a model (the agent
default) and the plan says why.
