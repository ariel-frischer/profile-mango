package profilemango

import (
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LaunchBrief combines a resolved profile's portable instructions with one
// explicit role for a single launch. Project is display text, never a path.
func LaunchBrief(root string, profile ResolvedProfile, role, project string) (string, error) {
	def, ok := profile.Roles[role]
	if !ok || !ValidRoleName(role) {
		return "", fmt.Errorf("unknown role %q in profile %q", role, profile.Metadata.Name)
	}
	header := fmt.Sprintf("Profile: %s\nRole: %s", profile.Metadata.Name, role)
	if project != "" {
		unprintable := strings.IndexFunc(project, func(r rune) bool { return !unicode.IsPrint(r) })
		if strings.TrimSpace(project) == "" || !utf8.ValidString(project) || unprintable >= 0 {
			return "", fmt.Errorf("project must be a nonblank, single-line label")
		}
		header += "\nProject: " + project
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return "", fmt.Errorf("opening brief package: %w", err)
	}
	defer func() { _ = dir.Close() }()
	parts := []string{header}
	for _, path := range profile.Instructions {
		text, err := briefText(dir, path)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	parts = append(parts, strings.TrimSpace(def.Description))
	if def.Instructions != nil {
		text, err := briefText(dir, *def.Instructions)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "\n\n") + "\n", nil
}

func briefText(dir *os.Root, path string) (string, error) {
	if !safeGlobalResource(path) {
		return "", fmt.Errorf("unsafe brief resource %q", path)
	}
	info, err := dir.Stat(path)
	if err != nil {
		return "", fmt.Errorf("checking brief resource: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("brief resource %q must be a regular file", path)
	}
	data, err := dir.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading brief resource: %w", err)
	}
	if !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
		return "", fmt.Errorf("brief resource %q must be UTF-8 text", path)
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}
