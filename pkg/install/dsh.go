package install

import (
	"bytes"
	"fmt"
	"path/filepath"

	"github.com/ariel-frischer/profile-mango/pkg/adapters/dsh"
	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
	"github.com/ariel-frischer/profile-mango/pkg/render"
)

type dshAdapter struct{}

func (dshAdapter) Metadata() AdapterMetadata {
	return AdapterMetadata{Target: dsh.TargetName, Version: dsh.TargetVersion, AdapterVersion: dsh.AdapterVersion,
		EvidenceSHA256: dsh.EvidenceSHA256, Installable: true, Status: StatusReady, ExactVersion: true,
		Reason: "Isolated dsh headless --dump-config verified agent-default-model in the home patch and explicit --patch overlay"}
}

func (dshAdapter) DefaultConfigPath(env PathEnv) (string, error) {
	dir, err := env.dirOrHome("DSH_HOME", ".dsh")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cordis.patch.yml"), nil
}

func (dshAdapter) NamedProfileFile(name string) (string, error) {
	if !render.ValidName(name) {
		return "", fmt.Errorf("invalid dsh overlay name")
	}
	return "mango-" + name + ".patch.yml", nil
}

func (a dshAdapter) NamedProfileUse(name string) string {
	return a.NamedProfileUseFile("~/.dsh/mango-" + name + ".patch.yml")
}

func (dshAdapter) NamedProfileUseFile(path string) string {
	return "dsh --profile headless --patch " + path
}

func (dshAdapter) EffortSupport(value string) (bool, string) {
	return dsh.SupportsEffort(value), dsh.EffortReason
}

func (a dshAdapter) Plan(in AdapterInput) (Patch, error) {
	if in.Target != (Target{Name: dsh.TargetName, Version: dsh.TargetVersion}) || in.Install.Mode != InstallModeNamedProfile {
		return Patch{}, fmt.Errorf("dsh requires the pinned headless overlay installer")
	}
	path, err := a.NamedProfileFile(in.Install.ProfileName)
	if err != nil {
		return Patch{}, err
	}
	content, err := dsh.Overlay(in.Route)
	if err != nil {
		return Patch{}, err
	}
	var patch Patch
	if err := addDSHFile(&patch, path, "profile.", in.NamedFile.Content, content, in.Route); err != nil {
		return Patch{}, err
	}
	if in.Install.SetsDefault {
		if err := addDSHFile(&patch, "", "config.", in.Config.Content, content, in.Route); err != nil {
			return Patch{}, err
		}
	}
	patch.Diagnostics.Add(profilemango.SeverityWarning, "dsh.install.selection_only", "target.config", "Only headless model selection was verified. The home patch affects all profiles; later overlays can override it. Credentials, endpoints and runtime enforcement remain target-owned.", 0, 0)
	return patch, nil
}

func addDSHFile(p *Patch, path, prefix string, source, content []byte, route profilemango.RouteBinding) error {
	base, prior, err := dsh.Split(source)
	if err != nil {
		return err
	}
	if path != "" && len(base) != 0 {
		return fmt.Errorf("dsh named overlay contains unrelated data")
	}
	base = bytes.Clone(base)
	if len(base) > 0 && base[len(base)-1] != '\n' {
		base = append(base, '\n')
	}
	file := FilePatch{Path: path, Content: append(base, content...), NoOverride: path != "", Adoptable: path == ""}
	add := func(key, before, after string) {
		file.Fields = append(file.Fields, prefix+key)
		p.Fields = append(p.Fields, FieldChange{Path: prefix + key, Before: before, After: after})
	}
	add("provider", prior.Provider, route.Provider)
	add("model", prior.Model, route.Model)
	if dsh.SupportsEffort(route.Effort) {
		add("reasoningEffort", prior.Effort, route.Effort)
	} else if prior.Effort != "" {
		return fmt.Errorf("dsh cannot omit unsupported effort without removing the existing effort")
	}
	p.Files = append(p.Files, file)
	return nil
}
