package goose

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ariel-frischer/profile-mango/pkg/profilemango"
	"gopkg.in/yaml.v3"
)

var errSyntax = errors.New("expected one unambiguous Goose block YAML mapping with simple route strings")
var routeLine = regexp.MustCompile(`^(GOOSE_PROVIDER|GOOSE_MODEL)( *: +)("[^"\\]*"|'[^']*'|[a-zA-Z0-9_./:-]+)([ \t]*(?:#.*)?)$`)

// Parse the whole document for structure, but never reserialize extension or
// provider data, or include YAML parser messages in public diagnostics.
func parse(data []byte) (*yaml.Node, error) {
	if !utf8.Valid(data) || bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) {
		return nil, errSyntax
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err == io.EOF {
		return &yaml.Node{Kind: yaml.MappingNode}, nil
	} else if err != nil || decoder.Decode(new(yaml.Node)) != io.EOF {
		return nil, errSyntax
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode || root.Style != 0 || root.Column != 1 || !unambiguous(root) {
		return nil, errSyntax
	}
	return root, nil
}

func unambiguous(node *yaml.Node) bool {
	if node.Anchor != "" || node.Kind == yaml.AliasNode || node.Style&yaml.TaggedStyle != 0 {
		return false
	}
	seen := map[string]bool{}
	for i, child := range node.Content {
		if node.Kind == yaml.MappingNode && i%2 == 0 {
			if child.Tag != "!!str" || seen[child.Value] {
				return false
			}
			seen[child.Value] = true
		}
		if !unambiguous(child) {
			return false
		}
	}
	return true
}

func OwnedConfigValues(data []byte) (map[string]string, error) {
	root, err := parse(data)
	if err != nil {
		return nil, err
	}
	return edit(root, strings.Split(string(data), "\n"), nil)
}

func edit(root *yaml.Node, lines []string, desired map[string]string) (map[string]string, error) {
	before := map[string]string{}
	for i := 0; i < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		if key.Value != Provider && key.Value != Model {
			continue
		}
		if key.Line != value.Line || key.Line > len(lines) || value.Tag != "!!str" || !identifier.MatchString(value.Value) {
			return nil, errSyntax
		}
		line := lines[key.Line-1]
		match := routeLine.FindStringSubmatch(strings.TrimSuffix(line, "\r"))
		if match == nil || match[1] != key.Value || strings.Trim(match[3], `"'`) != value.Value {
			return nil, errSyntax
		}
		before[key.Value] = value.Value
		if next, ok := desired[key.Value]; ok && next != value.Value {
			lines[key.Line-1] = strings.Replace(line, match[1]+match[2]+match[3], match[1]+match[2]+strconv.Quote(next), 1)
		}
	}
	return before, nil
}

func PatchConfig(data []byte, route profilemango.RouteBinding) ([]byte, map[string]string, error) {
	if err := validateRoute(route); err != nil {
		return nil, nil, err
	}
	root, err := parse(data)
	if err != nil {
		return nil, nil, err
	}
	lines := strings.Split(string(data), "\n")
	desired := map[string]string{Provider: route.Provider, Model: route.Model}
	before, err := edit(root, lines, desired)
	if err != nil {
		return nil, nil, err
	}
	newline := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		newline = "\r\n"
	}
	at := max(root.Line-1, 0)
	if at >= len(lines) {
		return nil, nil, errSyntax
	}
	var missing string
	for _, key := range []string{Provider, Model} {
		if _, ok := before[key]; !ok {
			missing += fmt.Sprintf("%s: %q%s", key, desired[key], newline)
		}
	}
	lines[at] = missing + lines[at]
	out := []byte(strings.Join(lines, "\n"))
	if check, err := OwnedConfigValues(out); err != nil || check[Provider] != route.Provider || check[Model] != route.Model {
		return nil, nil, errSyntax
	}
	return out, before, nil
}
