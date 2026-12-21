package profilemango

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLaunchBrief(t *testing.T) {
	root := t.TempDir()
	for file, text := range map[string]string{"base.md": "Base\n", "child.md": "Child", "lead.md": "Report findings.\n"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	path := "lead.md"
	profile, diagnostics := Resolve(map[string]PolicyProfile{
		"base": {Route: "local", Instructions: InstructionsSpec{Append: &[]string{"base.md"}},
			Roles: map[string]RoleDefinition{"lead": {Description: "Review.", Instructions: &path}, "worker": {Description: "Old", Instructions: &path}}},
		"pilot": {Extends: "base", Instructions: InstructionsSpec{Append: &[]string{"child.md"}},
			Roles: map[string]RoleDefinition{"worker": {Description: "Implement."}}},
	}, "pilot")
	if diagnostics.HasErrors() {
		t.Fatal(diagnostics)
	}
	before, _ := CanonicalJSON(profile)
	for range 2 {
		got, err := LaunchBrief(root, profile, "lead", "Atlas")
		if err != nil || got != "Profile: pilot\nRole: lead\nProject: Atlas\n\nBase\n\nChild\n\nReview.\n\nReport findings.\n" {
			t.Fatalf("lead: %q, %v", got, err)
		}
		got, err = LaunchBrief(root, profile, "worker", "")
		if err != nil || got != "Profile: pilot\nRole: worker\n\nBase\n\nChild\n\nImplement.\n" {
			t.Fatalf("worker: %q, %v", got, err)
		}
	}
	if after, _ := CanonicalJSON(profile); string(before) != string(after) {
		t.Fatal("brief changed resolved profile")
	}
}

func TestLaunchBriefRejectsUnsafeInputs(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "private")
	if err := os.WriteFile(outside, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ role, project, path string }{
		"unknown": {"missing", "", ""}, "reserved": {"default", "", ""},
		"multiline": {"worker", "x\nRole: lead", ""}, "missing file": {"worker", "", "missing"},
		"absolute": {"worker", "", outside}, "parent": {"worker", "", "../private"},
		"symlink": {"worker", "", "escape"},
	} {
		role := RoleDefinition{Description: "Implement."}
		if tc.path != "" {
			role.Instructions = &tc.path
		}
		profile := ResolvedProfile{Metadata: Metadata{Name: "pilot"}, Roles: map[string]RoleDefinition{"worker": role}}
		if got, err := LaunchBrief(root, profile, tc.role, tc.project); err == nil || got != "" {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}
