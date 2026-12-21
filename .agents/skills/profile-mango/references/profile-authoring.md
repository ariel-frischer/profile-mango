# Profile Authoring: profile.yaml, bindings, routes, effort

Every field sits at the top level of `profiles/<name>/profile.yaml`: `description`,
`labels`, `extends`, `route`, `permissions`, `tools`, `instructions`, `skills`.
A child's `instructions` append after the parent's; `skills` replaces unless omitted.
`labels` is a string map (`labels: {team: core}`), not a list; a wrong shape
fails with its path, e.g. `labels: expected a map of string keys to string
values (e.g. labels: {team: core}), got a list`.

```yaml
description: Read-only code review
route: local
permissions: {mode: read-only, network: deny, shell: deny}
tools: {allow: [read, search], deny: [write, edit, shell, deploy]}
instructions: {append: [instructions/AGENTS.md]}
skills: [skills/review/SKILL.md]
```

Each `skills` entry is a skill folder's `SKILL.md` (frontmatter `description`
required; `name`, if set, equals the folder name). A vendored copy adds
`source: {repo, commit, path?, sha256}`, where `sha256` is the folder's tree
digest; a mismatch fails validation and names the actual digest.

`bindings/local.yaml` names a route, never credentials. `provider`/`model`/`effort`
are required; an optional `targets` map gives named agents (`claude-code`,
`codex`, `dsh`, `goose`, `hermes`, `oh-my-pi`, `openclaw`, `opencode`, `pi`) override fields
on top of the base route, so one profile drives several agents at once:

```yaml
routes:
  local:
    provider: openai
    model: gpt-6-sol
    effort: high
    targets:
      claude-code: {provider: anthropic, model: claude-sonnet-5}
```

Effort is applied per agent: Codex `model_reasoning_effort` (none..xhigh;
other values block), Claude Code `effortLevel` (low/medium/high/xhigh), OpenCode agent `variant`, Oh My Pi
`:effort` selector suffix. A value an agent cannot take shows as
`effort <v>: NOT APPLIED (<reason>)` in the plan and a JSON
`skippedRequirements` entry; it is never dropped silently.

Role names match `^[a-z][a-z0-9-]{0,62}$`; `default` is reserved.
Semantic roles keep their mappings: `worker` (implementation) → task,
`planner` (planning) → plan+slow, `research` (scouting) → smol, and `tiny`
(small tasks) → commit+tiny. Other names, such as `code` and `review`, map
directly to Oh My Pi `modelRoles.<name>: provider/model:effort`; bound custom
agent files use `model: "@<name>"`. Binding a semantic alias and a direct name
for the same slot (e.g. worker+task) fails closed. Oh My Pi also installs the
optional `subagentMaxEffort` as `task.maxEffort`; other agents skip that cap
and install bound roles only through role subagent files (`--strict` blocks
skips):

```yaml
    subagentMaxEffort: high
    roles:
      planner: {provider: anthropic, model: claude-opus-5-5, effort: medium}
      research: {provider: opencode-go, model: gpt-6-luna, effort: high}
```
