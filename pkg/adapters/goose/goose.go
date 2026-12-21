// Package goose describes the bounded Linux Goose CLI config surface.
package goose

import (
	"fmt"
	"regexp"

	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
	"github.com/ariel-frischer/profile-mango/pkg/render"
)

const (
	TargetName     = "goose"
	TargetVersion  = "1.64.0"
	EvidenceSHA256 = "643e6d7157a5ed4c417e2e4b5a4c00551239e2adb2fb46a60bd3ac4d5b4c8d3b"
	Provider       = "GOOSE_PROVIDER"
	Model          = "GOOSE_MODEL"
	Limits         = "only GOOSE_PROVIDER and GOOSE_MODEL are written; environment and run flags can override them. Authentication, effort, instructions, skills, tools and runtime enforcement are unmanaged"
)

var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./:-]{0,255}$`)

func validateRoute(route profilemango.RouteBinding) error {
	if route.Transport != "native" || !identifier.MatchString(route.Model) {
		return fmt.Errorf("use native transport and a literal model ID for Goose")
	}
	switch route.Provider {
	case "openai", "anthropic":
		if route.Authentication == "api-key" {
			return nil
		}
	case "ollama":
		if route.Authentication == "none" {
			return nil
		}
	}
	return fmt.Errorf("unsupported Goose provider/authentication pair: set targets.goose explicitly to openai or anthropic with api-key, or ollama with none")
}

func NewResult(name string, target render.TargetBuild) render.Result {
	return render.NewResult(name, target, "profilemango.dev/goose/v1alpha1", render.Evidence{
		Target: TargetName, Version: TargetVersion, SHA256: EvidenceSHA256,
		Source: "docs/dev/target-evidence.md", Level: "isolated-native-config",
	})
}

func Render(input render.Input) render.Result {
	result := NewResult(input.Profile.Metadata.Name, input.Target)
	if input.Target.Name != TargetName || input.Target.Version != TargetVersion || input.Target.EvidenceSHA256 != EvidenceSHA256 {
		result.Diagnostics.Add(profilemango.SeverityError, "goose.target.unqualified", "target", "requires exact Goose CLI 1.64.0 evidence", 0, 0)
		return result
	}
	result.AddCapability("config.fidelity", render.StatusPartial, Limits)
	for _, field := range []string{"route.authentication", "route.effort", "delivery", "runtime.enforcement"} {
		result.AddCapability(field, render.StatusBlocking, Limits)
	}
	result.Diagnostics.Add(profilemango.SeverityError, "goose.config_only", "target.config", Limits, 0, 0)
	content, _, err := PatchConfig(nil, input.Route)
	if err != nil {
		result.Diagnostics.Add(profilemango.SeverityError, "goose.route.unsupported", "route", err.Error(), 0, 0)
	} else if render.ValidName(result.Profile) {
		content = append([]byte("# profile-mango: INERT PREVIEW ONLY\n"), content...)
		result.Artifacts = append(result.Artifacts, render.NewArtifact("preview/"+result.Profile+".config.yaml.preview", "candidate-config", content))
	}
	result.Diagnostics = result.Diagnostics.Sorted()
	return result
}
