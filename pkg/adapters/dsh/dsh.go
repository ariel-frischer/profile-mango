// Package dsh maps the DeepSeek Harness headless default-model patch offline.
package dsh

import (
	"bytes"
	"errors"
	"io"

	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
	"github.com/ariel-frischer/profile-mango/pkg/render"
	"gopkg.in/yaml.v3"
)

const (
	TargetName     = "dsh"
	TargetVersion  = "0.2.0-rc.2"
	AdapterVersion = "profilemango.dev/dsh/v1alpha1"
	EvidenceSHA256 = "1a03dee18683483ff6a1b27b2a1e650230da6bcca9a0f55f7d81b3308c3f307f"
)

func NewResult(name string, target render.TargetBuild) render.Result {
	return render.NewResult(name, target, AdapterVersion, render.Evidence{
		Target: TargetName, Version: TargetVersion, SHA256: EvidenceSHA256,
		Source: "docs/dev/agents/dsh.md", Level: "isolated-native-config-dump",
	})
}

func Render(in render.Input) render.Result {
	name := in.Profile.Metadata.Name
	r := NewResult(name, in.Target)
	r.AddCapability("runtime.enforcement", render.StatusBlocking, "No runtime, auth or permission enforcement was tested")
	r.AddCapability("delivery", render.StatusBlocking, "Instructions, skills, roles and tools are unmanaged")
	r.Diagnostics.Add(profilemango.SeverityError, "dsh.runtime.unverified", "runtime", "Preview only: use install for the qualified headless model subset; permissions, tools, credentials and delivery remain unverified", 0, 0)
	content, err := Overlay(in.Route)
	switch {
	case in.Target != (render.TargetBuild{Name: TargetName, Version: TargetVersion, EvidenceSHA256: EvidenceSHA256}) || !render.ValidName(name):
		r.Diagnostics.Add(profilemango.SeverityError, "dsh.target.unsupported", "target", "Use dsh@"+TargetVersion+" with pinned evidence and a valid profile name", 0, 0)
	case err != nil:
		r.Diagnostics.Add(profilemango.SeverityError, "dsh.route.unsupported", "route", err.Error(), 0, 0)
	default:
		r.AddCapability("config.fidelity", render.StatusPartial, "Headless agent-default-model configuration only")
		if !SupportsEffort(in.Route.Effort) {
			r.Diagnostics.Add(profilemango.SeverityWarning, "dsh.effort.unsupported", "route.effort", EffortReason, 0, 0)
		}
		r.Artifacts = append(r.Artifacts, render.NewArtifact("preview/"+name+".patch.yml.preview", "candidate-config", content))
	}
	r.Diagnostics = r.Diagnostics.Sorted()
	return r
}

const EffortReason = "Only low and high were verified for dsh; omitted effort uses the provider default"

func SupportsEffort(value string) bool { return value == "low" || value == "high" }

func Overlay(route profilemango.RouteBinding) ([]byte, error) {
	if route.Provider != "deepseek-official" || route.Transport != "native" || route.Authentication != "api-key" ||
		(route.Model != "deepseek-flash" && route.Model != "deepseek-v4-pro") {
		return nil, errors.New("dsh requires deepseek-official, native transport, api-key authentication and deepseek-flash or deepseek-v4-pro")
	}
	text := "- id: agent-default-model\n  config:\n    provider: deepseek-official\n    model: " + route.Model + "\n"
	if SupportsEffort(route.Effort) {
		text += "    reasoningEffort: " + route.Effort + "\n"
	}
	return []byte(text), nil
}

// Split accepts only a canonical trailing selection. Never reserialize foreign
// rows: Cordis replaces a whole config and can interpret executable YAML tags.
func Split(source []byte) ([]byte, profilemango.RouteBinding, error) {
	var prior profilemango.RouteBinding
	prefix := source
	if i := bytes.LastIndex(source, []byte("- id: agent-default-model\n")); i >= 0 && (i == 0 || source[i-1] == '\n') {
		for _, model := range []string{"deepseek-flash", "deepseek-v4-pro"} {
			for _, effort := range []string{"", "low", "high"} {
				route := profilemango.RouteBinding{Provider: "deepseek-official", Authentication: "api-key", Transport: "native", Model: model, Effort: effort}
				if row, _ := Overlay(route); bytes.Equal(source[i:], row) {
					prefix, prior = source[:i], route
				}
			}
		}
	}
	if !safePrefix(prefix) {
		return nil, prior, errors.New("dsh requires a simple block list of unrelated id rows and at most one canonical trailing model selection; use a separate --patch overlay")
	}
	return prefix, prior, nil
}

func safePrefix(data []byte) bool {
	if len(bytes.TrimSpace(data)) == 0 {
		return true
	}
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if dec.Decode(&doc) != nil || dec.Decode(new(yaml.Node)) != io.EOF || bytes.Contains(data, []byte("...")) {
		return false
	}
	root := doc.Content[0]
	if root.Kind != yaml.SequenceNode || root.Style != 0 || root.Column != 1 {
		return false
	}
	for _, row := range root.Content {
		if !unrelatedRow(row) {
			return false
		}
	}
	return true
}

func unrelatedRow(row *yaml.Node) bool {
	if row.Kind != yaml.MappingNode || row.Style != 0 || row.Anchor != "" {
		return false
	}
	seen := map[string]bool{}
	for i := 0; i < len(row.Content); i += 2 {
		key, value := row.Content[i], row.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Style != 0 || seen[key.Value] {
			return false
		}
		seen[key.Value] = true
		switch key.Value {
		case "id":
			if value.Kind != yaml.ScalarNode || value.Style != 0 || value.Tag != "!!str" || value.Value == "agent-default-model" {
				return false
			}
		case "name", "config", "disabled":
		default:
			return false
		}
	}
	return seen["id"]
}
