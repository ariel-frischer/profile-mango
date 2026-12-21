package opencode

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
)

// variantEfforts are the effort names OpenCode 2.4.5 provider models use as variant IDs
// (for example claude-agent low through max). An agent's variant applies only when its
// configured model defines that variant.
var variantEfforts = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}

// EffortSupport reports whether effort is installable as a named agent variant,
// and why not otherwise.
func EffortSupport(effort string) (bool, string) {
	if slices.Contains(variantEfforts, effort) {
		return true, ""
	}
	return false, "OpenCode " + TargetVersion + " model variants are only " + strings.Join(variantEfforts, ", ")
}

// ModelRef is the native V2 model reference "provider/model#variant" of an agent file
// (packages/core/src/config/plugin/agent.ts); an empty effort leaves the model default.
func ModelRef(model, effort string) string {
	if model == "" || effort == "" {
		return model
	}
	return model + "#" + effort
}

// AgentDefinition renders a native named Markdown definition whose body becomes the
// agent's system prompt. A supported route effort becomes the model's variant.
func AgentDefinition(route profilemango.RouteBinding, mode string, instructions []string) ([]byte, error) {
	model, err := validateInstallRoute(route)
	if err != nil {
		return nil, fmt.Errorf("render OpenCode agent model: %w", err)
	}
	if mode != "primary" && mode != "subagent" {
		return nil, fmt.Errorf("OpenCode agent mode must be primary or subagent")
	}
	if supported, _ := EffortSupport(route.Effort); supported {
		model = ModelRef(model, route.Effort)
	}
	var body strings.Builder
	body.WriteString("---\nmode: " + mode + "\nmodel: " + strconv.Quote(model) + "\n---\n")
	for _, instruction := range instructions {
		if strings.TrimSpace(instruction) == "" {
			return nil, fmt.Errorf("OpenCode agent instruction must not be blank")
		}
		body.WriteString("\n")
		body.WriteString(strings.TrimSpace(instruction))
		body.WriteString("\n")
	}
	return []byte(body.String()), nil
}
