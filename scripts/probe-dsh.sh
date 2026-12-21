#!/usr/bin/env bash
# Opt-in Linux probe: pass the pinned npm installation's node_modules directory.
set -euo pipefail
modules=$(realpath "${1:?supply node_modules}")
fixture=$(realpath pkg/profilemango/testdata/dsh/pro.patch.yml)
timeout 20 bwrap --unshare-all --die-with-parent --new-session --clearenv \
  --ro-bind /usr /usr --symlink usr/lib /lib --symlink usr/lib /lib64 \
  --ro-bind "$(realpath "$(command -v node)")" /node \
  --ro-bind "$modules" /node_modules --ro-bind "$fixture" /pro.yml \
  --tmpfs /tmp --proc /proc --dev /dev --setenv HOME /tmp --chdir /tmp \
  /usr/bin/bash -euo pipefail -c '
    cli=/node_modules/@deepseek-ai/dsh/lib/bin.js
    lib=${cli%/*}
    test "$(sha256sum "$lib/profile-boot-BZ2ZjNWi.js" | cut -d" " -f1)" = c394b2aa2ce08a3b1fcc8c544257c7d689dd4d0b1cfaf8602687e65eeaba5aa1
    test "$(sha256sum "$lib/dump-config-BEDI-dNY.js" | cut -d" " -f1)" = fa34d3397b9ac9423f3b98a9f4798b9205f684e1eaf368352e0a93c09831d28f
    test "$(sha256sum "$cli" | cut -d" " -f1)" = 1a03dee18683483ff6a1b27b2a1e650230da6bcca9a0f55f7d81b3308c3f307f
    test "$(/node "$cli" --version)" = 0.2.0-rc.2
    selection() {
      /node "$cli" --profile headless --dump-config "$@" |
        grep -A5 "^- id: agent-default-model$" | tail -n+4
    }
    test "$(selection | grep model:)" = "    model: deepseek-flash"
    cp /pro.yml .dsh/cordis.patch.yml
    diff -u <(tail -n+3 /pro.yml) <(selection)
    sed "s/deepseek-v4-pro/deepseek-flash/;s/high/low/" /pro.yml > flash.yml
    diff -u <(tail -n+3 flash.yml) <(selection --patch /tmp/flash.yml)
    export DSH_HOME=/tmp/relocated
    mkdir "$DSH_HOME"
    sed "/reasoningEffort/d" /pro.yml > "$DSH_HOME/cordis.patch.yml"
    test "$(selection | grep model:)" = "    model: deepseek-v4-pro"
    echo "dsh 0.2.0-rc.2: headless home and --patch selections verified"
  '
