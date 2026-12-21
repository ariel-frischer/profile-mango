# Validate, Render, and Doctor Output

`validate` checks one profile's syntax and route binding offline; parent
resolution and resources are only checked by `render`/`install` with a
package root. `doctor` is read-only; its `PLAN` column is exactly what a plain
`mango install <profile> --target <name>` would plan, and `IN RANGE` compares
the detected binary to the tested range (exactly `0.2.0-rc.2` for dsh and `1.64.0` for Goose,
otherwise the tested version up to the next minor):

```text
TARGET               BINARY  DETECTED               IN RANGE  CONFIG                                   PLAN
claude-code@2.1.278  claude  2.1.281 (Claude Code)  yes       /home/u/.claude/settings.json (exists)   ready
oh-my-pi@18.4.6      omp     omp/18.4.6             yes       /home/u/.omp/agent/config.yml (exists)   ready
next: mango install default --target claude-code
```

`render` (alias `preview`) writes only beneath a new `--out` directory. Full
profiles are never directly applicable (`render.json` keeps
`applicable: false`); a staged `--preview` prints the blockers as `warning`
lines, ends with `preview staged in <out>; applicable to <target>@<version>:
no (...)`, and exits 0. Without `--preview` it writes nothing and exits nonzero.
