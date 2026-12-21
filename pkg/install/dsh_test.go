package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ariel-frischer/profile-mango/pkg/adapters/dsh"
)

func dshFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "profilemango", "testdata", "dsh", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func dshRequest(t *testing.T) (Request, string) {
	t.Helper()
	r, root := testRequest(t, DefaultRegistry())
	r.Env = syntheticPathEnv(t, root, map[string]string{"DSH_HOME": root})
	r.Targets = []TargetRequest{{Target: Target{Name: "dsh", Version: dsh.TargetVersion}}}
	r.DetectVersion = func(Target) VersionDetection {
		return VersionDetection{Binary: "dsh", Found: true, Output: dsh.TargetVersion}
	}
	writeInstallTestFile(t, r.BindingsPath, dshFixture(t, "bindings.yaml"))
	return r, filepath.Join(root, "cordis.patch.yml")
}

func TestDSHLifecycle(t *testing.T) {
	r, config := dshRequest(t)
	const foreign = "- id: mcp\n  config: {token: synthetic-secret}\n- id: custom-extension\n  disabled: true\n"
	writeInstallTestFile(t, config, foreign)
	want := dshFixture(t, "pro.patch.yml")
	overlay := filepath.Join(filepath.Dir(config), "mango-route-only.patch.yml")
	p := applyNamed(t, r, r.ProfileName)
	if !strings.Contains(p.Targets[0].Install.UseCommand, "--profile headless --patch") {
		t.Fatal("missing overlay command")
	}
	assertInstallTestFile(t, overlay, want)
	assertInstallTestFile(t, config, foreign)
	r.Default, r.Release = true, true
	p = applyNamed(t, r, r.ProfileName)
	b, err := p.JSON()
	if err != nil || strings.Contains(string(b), "synthetic-secret") {
		t.Fatal("unsafe plan")
	}
	assertInstallTestFile(t, config, foreign+want)
	if next, err := BuildPlan(r); err != nil || next.Status != StatusNoop {
		t.Fatalf("reinstall: %s %v", next.Status, err)
	}
	writeInstallTestFile(t, overlay, strings.ReplaceAll(want, "deepseek-v4-pro", "deepseek-flash"))
	if next, err := BuildPlan(r); err != nil || next.Status != StatusBlocked || next.Targets[0].Status != StatusConflict {
		t.Fatalf("drift: %s %v", next.Status, err)
	}
	writeInstallTestFile(t, overlay, want)
	applyUndo(t, UndoRequest{Target: r.Targets[0].Target, ConfigPath: config, Registry: r.Registry, StateDir: testStateDir})
	assertInstallTestFile(t, config, foreign)
}

func TestDSHStrictEffort(t *testing.T) {
	r, _ := dshRequest(t)
	r.Strict = true
	writeInstallTestFile(t, r.BindingsPath, strings.ReplaceAll(dshFixture(t, "bindings.yaml"), "high", "medium"))
	if p, err := BuildPlan(r); err != nil || p.Status != StatusBlocked || !strings.Contains(p.Targets[0].Reason, "effort") {
		t.Fatalf("strict plan: %v %v", p.Targets, err)
	}
}

func TestDSHStatusUsesObservedRelease(t *testing.T) {
	r, _ := dshRequest(t)
	r.Default = true
	applyNamed(t, r, r.ProfileName)
	status := StatusRequest{ProfilesRoot: r.ProfilesRoot, ResourceRoot: r.ResourceRoot, BindingsPath: r.BindingsPath,
		Registry: r.Registry, Env: r.Env, Targets: r.Targets, StateDir: r.StateDir, DetectVersion: r.DetectVersion}
	report, err := InspectStatus(status)
	if err != nil || report.Targets[0].Source != SourceCurrent {
		t.Fatalf("current: %v %v", report.Targets, err)
	}
	status.DetectVersion = func(Target) VersionDetection { return VersionDetection{Found: true, Output: "0.2.0-rc.20"} }
	report, err = InspectStatus(status)
	if err != nil || report.Targets[0].Source != SourceUnknown || report.Targets[0].VersionCheck.Detected != "0.2.0-rc.20" {
		t.Fatalf("wrong release: %v %v", report.Targets, err)
	}
}

func TestDSHBlocksUnqualified(t *testing.T) {
	for name, tc := range map[string]struct{ old, new, version, config string }{
		"oauth":       {old: "api-key", new: "oauth"},
		"provider":    {old: "deepseek-official", new: "deepseek-account"},
		"model":       {old: "deepseek-v4-pro", new: "unknown"},
		"transport":   {old: "native", new: "proxy"},
		"release":     {version: "0.2.0"},
		"other rc":    {version: "0.2.0-rc.20"},
		"unavailable": {version: "missing"},
		"extra field": {config: "- id: agent-default-model\n  config: {key: synthetic-secret}\n"},
		"ambiguous":   {config: "- id: example\n  id: agent-default-model\n"},
	} {
		t.Run(name, func(t *testing.T) {
			r, path := dshRequest(t)
			r.Default = true
			if tc.version != "" {
				r.DetectVersion = func(Target) VersionDetection { return VersionDetection{Found: true, Output: tc.version} }
			}
			if tc.old != "" {
				writeInstallTestFile(t, r.BindingsPath, strings.ReplaceAll(dshFixture(t, "bindings.yaml"), tc.old, tc.new))
			}
			if tc.config != "" {
				writeInstallTestFile(t, path, tc.config)
			}
			p, err := BuildPlan(r)
			if err != nil || p.Status != StatusBlocked {
				t.Fatalf("plan: %s %v", p.Status, err)
			}
		})
	}
}
