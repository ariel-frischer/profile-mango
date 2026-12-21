package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBrief(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	root := filepath.Join(home, "package")
	t.Setenv("PROFILE_MANGO_HOME", root)
	writeFile(t, filepath.Join(home, ".config/opencode/AGENTS.md"), "unchanged")
	writeFile(t, filepath.Join(root, "profiles/base/profile.yaml"), `route: local
roles:
  worker: {description: Implement one change.}
  project-lead: {description: Read only., instructions: lead.md}
`)
	writeFile(t, filepath.Join(root, "profiles/pilot/profile.yaml"), "extends: base")
	writeFile(t, filepath.Join(root, "lead.md"), "Report to HQ. No dispatch.")
	writeFile(t, filepath.Join(root, "profiles/unrelated/profile.yaml"), "invalid: true")
	before := snapshotTree(home)
	for range 2 {
		got := executeCommand(t, "brief", "pilot", "--role", "project-lead", "--project", "Sol")
		if got != "Profile: pilot\nRole: project-lead\nProject: Sol\n\nRead only.\n\nReport to HQ. No dispatch.\n" {
			t.Fatalf("lead brief: %q", got)
		}
		got = executeCommand(t, "--home", root, "brief", "pilot", "--role", "worker")
		if got != "Profile: pilot\nRole: worker\n\nImplement one change.\n" {
			t.Fatalf("worker brief: %q", got)
		}
	}
	if !reflect.DeepEqual(before, snapshotTree(home)) {
		t.Fatal("brief wrote to home")
	}
}

func TestBriefFailsClosed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PROFILE_MANGO_HOME", home)
	writeFile(t, filepath.Join(home, "profiles/base/profile.yaml"), "route: local\nroles: {worker: {description: Private text}}")
	writeFile(t, filepath.Join(home, "profiles/broken/profile.yaml"), "extends: missing")
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "profile.yaml"), "route: local\nroles: {worker: {description: Private text}}")
	if err := os.Symlink(outside, filepath.Join(home, "profiles/escape")); err != nil {
		t.Fatal(err)
	}
	before := snapshotTree(home)
	for name, tc := range map[string]struct{ args []string }{
		"implicit role":  {[]string{"base", "--project", "lead"}},
		"unknown role":   {[]string{"base", "--role", "missing"}},
		"missing parent": {[]string{"broken", "--role", "worker"}},
		"traversal":      {[]string{"../profiles/base", "--role", "worker"}},
		"symlink":        {[]string{"escape", "--role", "worker"}},
		"apply":          {[]string{"base", "--role", "worker", "--apply"}},
	} {
		out, err := executeCommandResult(t, append([]string{"brief"}, tc.args...)...)
		if err == nil || strings.Contains(out, "Private text") {
			t.Errorf("%s: %q, %v", name, out, err)
		}
	}
	if !reflect.DeepEqual(before, snapshotTree(home)) {
		t.Fatal("failed brief wrote to home")
	}
}
