package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ariel-frischer/profile-mango/pkg/install"
)

const gooseOriginal = "# personal\nGOOSE_MODEL: old\nextensions:\n  apps: {enabled: false}\n  custom: {env: {TOKEN: PRIVATE_SENTINEL}}\n"

func gooseHome(t *testing.T) (useTestHome, string) {
	t.Helper()
	env := newUseTestHome(t)
	t.Setenv("GOOSE_PATH_ROOT", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	config := filepath.Join(env.home, ".config", "goose", "config.yaml")
	writeFile(t, config, gooseOriginal)
	writeFile(t, filepath.Join(env.options.profiles, "route-only", "profile.yaml"), "route: route\n")
	writeFile(t, filepath.Join(env.options.profiles, "personal", "profile.yaml"), "route: local\n")
	writeFile(t, env.options.bindings, `routes:
  route:
    provider: openai
    model: gpt-5
    effort: high
    targets:
      goose: {authentication: api-key}
  local: {provider: ollama, model: qwen:7b, authentication: none, effort: low}
`)
	env.options.targets, env.options.override = []string{"goose"}, true
	doctorFakeBinaries(t, map[string]string{"goose": "echo ' 1.64.0'"})
	withAgentDetection(t)
	return env, config
}

func TestGoosePlan(t *testing.T) {
	env, config := gooseHome(t)
	options := env.options
	for _, json := range []bool{false, true} {
		options.jsonOutput = json
		output := runInstallForTest(t, options)
		if (json && !strings.Contains(output, `"skippedRequirements"`)) || (!json && !strings.Contains(output, config)) {
			t.Fatalf("incomplete plan:\n%s", output)
		}
		for _, want := range []string{"config.yaml", "GOOSE_PROVIDER", "GOOSE_MODEL", "gpt-5", "effort", "high"} {
			if !strings.Contains(output, want) || strings.Contains(output, "PRIVATE_SENTINEL") {
				t.Fatalf("unsafe or missing %s:\n%s", want, output)
			}
		}
	}
	options.strict = true
	if out, err := runInstallResult(t, options); err == nil || !strings.Contains(out, "--strict") {
		t.Fatalf("strict: %v\n%s", err, out)
	}
	for _, version := range []string{"1.64.1", "1.64.0-dev", "goose version: 1.64.0", "unknown"} {
		doctorFakeBinaries(t, map[string]string{"goose": "echo '" + version + "'"})
		if out, err := runInstallResult(t, env.options); err == nil || !strings.Contains(out, "exact qualified") {
			t.Fatalf("unqualified: %v\n%s", err, out)
		}
	}
	assertFileContent(t, config, gooseOriginal)
}

func TestGooseSwitchAndUndo(t *testing.T) {
	env, config := gooseHome(t)
	env.planThenApply(t, "route-only", env.options)
	first := strings.Replace(gooseOriginal, "GOOSE_MODEL: old", "GOOSE_PROVIDER: \"openai\"\nGOOSE_MODEL: \"gpt-5\"", 1)
	assertFileContent(t, config, first)
	if out := runInstallForTest(t, env.options); !strings.Contains(out, "(noop)") {
		t.Fatalf("reapply:\n%s", out)
	}
	env.planThenApply(t, "personal", env.useOptions())
	second := strings.NewReplacer("openai", "ollama", "gpt-5", "qwen:7b").Replace(first)
	assertFileContent(t, config, second)
	if got := targetStatus(t, statusForTest(t, env.options), "goose"); got.Source != install.SourceCurrent || got.Profile != "personal" {
		t.Fatalf("status: %#v", got)
	}
	replaceInFile(t, config, "qwen:7b", "other")
	if out := humanStatusForTest(t, env.options); !strings.Contains(out, "GOOSE_MODEL") || !strings.Contains(out, "other") || strings.Contains(out, "PRIVATE_SENTINEL") {
		t.Fatalf("drift:\n%s", out)
	}
	writeFile(t, config, second)
	for _, want := range []string{first, gooseOriginal} {
		preview, err := runUndoForTest(t, restoreOptions{target: "goose"})
		id := regexp.MustCompile(`undo plan ([0-9a-f]{64}) \(ready\)`).FindStringSubmatch(preview)
		if err != nil || id == nil || strings.Contains(preview, "PRIVATE_SENTINEL") {
			t.Fatalf("undo: %v\n%s", err, preview)
		}
		if _, err := runUndoForTest(t, restoreOptions{target: "goose", apply: true, yes: true, expectPlan: id[1]}); err != nil {
			t.Fatal(err)
		}
		assertFileContent(t, config, want)
	}
}
