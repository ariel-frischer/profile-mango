package dsh

import (
	"testing"

	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
	"github.com/ariel-frischer/profile-mango/pkg/render"
)

func TestRejectedPreviewHasNoCandidate(t *testing.T) {
	for name, tc := range map[string]struct{ version, hash, auth string }{
		"release":        {"0.2.0", EvidenceSHA256, "api-key"},
		"wrong evidence": {TargetVersion, "unknown", "api-key"},
		"account":        {TargetVersion, EvidenceSHA256, "oauth"},
	} {
		t.Run(name, func(t *testing.T) {
			in := render.Input{Target: render.TargetBuild{Name: TargetName, Version: tc.version, EvidenceSHA256: tc.hash},
				Route: profilemango.RouteBinding{Provider: "deepseek-official", Transport: "native", Authentication: tc.auth, Model: "deepseek-flash", Effort: "low"}}
			in.Profile.Metadata.Name = "coding"
			if r := Render(in); r.Applicable || len(r.Artifacts) != 0 {
				t.Fatal("rejected preview exposed a candidate")
			}
		})
	}
}

func TestSplitRejectsAmbiguousLayers(t *testing.T) {
	for _, text := range []string{"- id: other\n  config: {}\n  config: {}\n", "- id: other\n---\n- id: more\n", "- insert: []\n", "- id: !!js variable\n", "- id: 'agent-default-model'\n", "- id: other\n  <<: {id: agent-default-model}\n"} {
		if _, _, err := Split([]byte(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}
