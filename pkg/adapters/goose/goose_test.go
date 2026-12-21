package goose

import (
	"reflect"
	"testing"

	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
	"github.com/ariel-frischer/profile-mango/pkg/render"
)

var route = profilemango.RouteBinding{Provider: "openai", Model: "gpt-5", Authentication: "api-key", Transport: "native", Effort: "high"}

func TestPreview(t *testing.T) {
	input := render.Input{Target: render.TargetBuild{Name: TargetName, Version: TargetVersion, EvidenceSHA256: EvidenceSHA256}, Route: route}
	input.Profile.Metadata.Name = "demo"
	got := Render(input)
	if got.Applicable || len(got.Artifacts) != 1 || !reflect.DeepEqual(got, Render(input)) {
		t.Fatalf("invalid preview: %#v", got)
	}
	input.Target.Version = "1.64.1"
	if len(Render(input).Artifacts) != 0 {
		t.Fatal("unqualified preview")
	}
}

func TestPatch(t *testing.T) {
	const suffix = "extensions:\r\n  apps: {enabled: false}\r\n  custom: {env: null}\r\n"
	before := "# keep\r\nGOOSE_MODEL: old # keep\r\n" + suffix
	want := "# keep\r\nGOOSE_PROVIDER: \"openai\"\r\nGOOSE_MODEL: \"gpt-5\" # keep\r\n" + suffix
	got, _, err := PatchConfig([]byte(before), route)
	if err != nil || string(got) != want {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"GOOSE_MODEL: a\nGOOSE_MODEL: b", "GOOSE_MODEL: |\n  a", "a: &x a\nb: *x", "a: b\n---\nc: d", "GOOSE_MODEL: null", "a: {b: 1, b: 2}"} {
		if _, _, err := PatchConfig([]byte(bad), route); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	wrong := route
	wrong.Authentication = "oauth"
	if _, _, err := PatchConfig(nil, wrong); err == nil {
		t.Fatal("silently mapped OAuth to an API-key provider")
	}
}
