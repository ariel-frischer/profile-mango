package install

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ariel-frischer/profile-mango/pkg/adapters/goose"
	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
)

type gooseAdapter struct{}

func missingGooseVersion(plan TargetPlan) bool {
	return plan.Target.Name == goose.TargetName && (plan.VersionCheck == nil || plan.VersionCheck.Status != VersionInRange)
}

func (gooseAdapter) Metadata() AdapterMetadata {
	return AdapterMetadata{
		Target: goose.TargetName, Version: goose.TargetVersion, EvidenceSHA256: goose.EvidenceSHA256,
		AdapterVersion: "profilemango.dev/goose-install/v1alpha1", CompatibleRange: ">=1.64.0 <1.64.1",
		Installable: true, Status: StatusReady, Reason: goose.Limits,
	}
}

func (gooseAdapter) DefaultConfigPath(env PathEnv) (string, error) {
	if root := env.Getenv("GOOSE_PATH_ROOT"); root != "" {
		if !filepath.IsAbs(root) {
			return "", fmt.Errorf("GOOSE_PATH_ROOT must be an absolute path")
		}
		return filepath.Join(root, "config", "config.yaml"), nil
	}
	dir, err := env.dirOrHome("XDG_CONFIG_HOME", ".config")
	return filepath.Join(dir, "goose", "config.yaml"), err
}

func (gooseAdapter) EffortSupport(string) (bool, string) {
	return false, "Goose has no qualified provider-independent effort setting"
}

func (gooseAdapter) Plan(input AdapterInput) (Patch, error) {
	if runtime.GOOS != "linux" || input.Target.Name != goose.TargetName || input.Target.Version != goose.TargetVersion {
		return Patch{}, fmt.Errorf("requires Linux Goose CLI %s", goose.TargetVersion)
	}
	if input.Profile.Permissions != nil || input.Profile.Tools != nil || len(input.Profile.Instructions)+len(input.Profile.Skills)+len(input.Resources) != 0 {
		return Patch{}, fmt.Errorf("only provider and model selection are supported for Goose")
	}
	content, before, err := goose.PatchConfig(input.Config.Content, input.Route)
	if err != nil {
		return Patch{}, err
	}
	fields := []FieldChange{
		{Path: "config." + goose.Provider, Before: before[goose.Provider], After: input.Route.Provider},
		{Path: "config." + goose.Model, Before: before[goose.Model], After: input.Route.Model},
	}
	patch := Patch{Fields: fields, OverrideAllowed: true, Files: []FilePatch{{Content: content, Fields: fieldNames(fields), LiveFields: true}}}
	patch.Diagnostics.Add(profilemango.SeverityWarning, "goose.install.config_only", "target.config", goose.Limits, 0, 0)
	return patch, nil
}

func (gooseAdapter) OwnedFieldValues(content []byte, fields []string) (map[string]FieldChange, error) {
	values, err := goose.OwnedConfigValues(content)
	if err != nil {
		return nil, err
	}
	result := make(map[string]FieldChange)
	for _, field := range fields {
		if value, ok := values[strings.TrimPrefix(field, "config.")]; ok {
			result[field] = FieldChange{Path: field, Before: value}
		}
	}
	return result, nil
}
