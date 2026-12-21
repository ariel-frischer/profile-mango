package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDSHCommands(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("DSH_HOME", root)
	withDoctorHome(t, root)
	doctorFakeBinaries(t, map[string]string{"dsh": "echo 0.2.0-rc.2"})
	withAgentDetection(t)
	out, err := runDoctorForTest(t, "--target", "dsh", "--json")
	if err != nil || !doctorTargetNamed(t, decodeDoctorReport(t, out), "dsh").InRange {
		t.Fatalf("doctor: %s %v", out, err)
	}
	profiles, resources, bindings := writeRenderFixture(t, false)
	writeFile(t, bindings, "routes:\n  codex-oauth:\n    provider: openai\n    model: gpt-5.6\n    effort: medium\n    targets:\n      dsh: {provider: deepseek-official, authentication: api-key, model: deepseek-flash}\n")
	var first string
	for range 2 {
		dir := filepath.Join(t.TempDir(), "preview")
		report, stderr, err := executeRenderForTest(t, []string{"route-only", "--profiles", profiles, "--resource-root", resources, "--bindings", bindings, "--target", "dsh", "--out", dir, "--preview", "--json"})
		if err != nil || (first != "" && first != report) {
			t.Fatalf("render: %v %s %s", err, stderr, report)
		}
		first = report
		b, err := os.ReadFile(filepath.Join(dir, "preview", "route-only.patch.yml.preview"))
		if err != nil || !strings.Contains(string(b), "model: deepseek-flash") || strings.Contains(string(b), "medium") {
			t.Fatalf("preview: %s %v", b, err)
		}
	}
	options := installOptions{profiles: profiles, resourceRoot: resources, bindings: bindings, targets: []string{"dsh"}, use: true, verbose: true}
	human := runInstallCapture(t, options)
	options.jsonOutput = true
	report := runInstallCapture(t, options)
	for _, term := range []string{"instructions", "effort", "medium"} {
		if !strings.Contains(human, term) || !strings.Contains(report, term) {
			t.Fatalf("missing %s: %s %s", term, human, report)
		}
	}
}
