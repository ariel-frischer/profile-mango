package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
	"github.com/spf13/cobra"
)

func newBriefCmd() *cobra.Command {
	var role, project string
	cmd := &cobra.Command{
		Use:   "brief <profile> --role <name> [--project <label>]",
		Short: "Print a one-shot role brief without installing or launching an agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if role == "" {
				return fmt.Errorf("brief requires an explicit --role")
			}
			root, err := selectedHome()
			if err != nil {
				return err
			}
			text, err := renderBrief(root, args[0], role, project)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprint(cmd.OutOrStdout(), text); err != nil {
				return fmt.Errorf("writing brief: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&role, "role", "", "role defined by the profile or a parent (required)")
	cmd.Flags().StringVar(&project, "project", "", "display label only; never selects a role or directory")
	return cmd
}

func renderBrief(root, name, role, project string) (string, error) {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return "", fmt.Errorf("opening profile package: %w", err)
	}
	defer func() { _ = dir.Close() }()
	profiles, diagnostics := readSelectedProfiles(name, func(path string) ([]byte, error) {
		return dir.ReadFile(filepath.Join("profiles", path))
	})
	if diagnostics.HasErrors() {
		return "", fmt.Errorf("loading brief: %w", diagnostics)
	}
	profile, diagnostics := profilemango.Resolve(profiles, name)
	if diagnostics.HasErrors() {
		return "", fmt.Errorf("resolving brief: %w", diagnostics)
	}
	return profilemango.LaunchBrief(root, profile, role, project)
}
