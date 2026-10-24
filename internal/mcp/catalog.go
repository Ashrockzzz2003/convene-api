package mcp

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Tool is one read-only call against a live staff GET.
type Tool struct {
	Name        string   `yaml:"name"`
	Method      string   `yaml:"method"`
	Path        string   `yaml:"path"`
	Description string   `yaml:"description"`
	Query       []string `yaml:"query"`
	PathParams  []string `yaml:"-"`
}

type catalogFile struct {
	Tools []Tool `yaml:"tools"`
}

var pathParamRE = regexp.MustCompile(`\{([A-Za-z][A-Za-z0-9]*)\}`)
var toolNameRE = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

// Load parses the read-only catalog. Any method other than GET is rejected.
func Load(raw []byte) ([]Tool, error) {
	var file catalogFile
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("parse catalog: %w", err)
	}
	if len(file.Tools) == 0 {
		return nil, fmt.Errorf("catalog has no tools")
	}

	seenName := map[string]struct{}{}
	seenRoute := map[string]struct{}{}
	out := make([]Tool, 0, len(file.Tools))
	for _, tool := range file.Tools {
		tool.Method = strings.ToUpper(strings.TrimSpace(tool.Method))
		tool.Path = strings.TrimSpace(tool.Path)
		tool.Name = strings.TrimSpace(tool.Name)
		tool.Description = strings.TrimSpace(tool.Description)
		if !toolNameRE.MatchString(tool.Name) {
			return nil, fmt.Errorf("tool %q has an invalid name", tool.Name)
		}
		if _, ok := seenName[tool.Name]; ok {
			return nil, fmt.Errorf("duplicate tool %s", tool.Name)
		}
		seenName[tool.Name] = struct{}{}
		if tool.Method != "GET" {
			return nil, fmt.Errorf("tool %s is %s; this MCP is read-only", tool.Name, tool.Method)
		}
		if tool.Path == "" || !strings.HasPrefix(tool.Path, "/") || strings.HasSuffix(tool.Path, "/") {
			return nil, fmt.Errorf("tool %s has invalid path %q", tool.Name, tool.Path)
		}
		routeKey := tool.Method + " " + tool.Path
		if _, ok := seenRoute[routeKey]; ok {
			return nil, fmt.Errorf("duplicate route %s", routeKey)
		}
		seenRoute[routeKey] = struct{}{}
		if tool.Description == "" {
			return nil, fmt.Errorf("tool %s has no description", tool.Name)
		}
		matches := pathParamRE.FindAllStringSubmatch(tool.Path, -1)
		for _, match := range matches {
			tool.PathParams = append(tool.PathParams, match[1])
		}
		if strings.Contains(tool.Path, "{") {
			rebuilt := pathParamRE.ReplaceAllString(tool.Path, "")
			if strings.ContainsAny(rebuilt, "{}") {
				return nil, fmt.Errorf("tool %s has a malformed path", tool.Name)
			}
		}
		for _, key := range tool.Query {
			if key == "" || strings.ContainsAny(key, " \t{}") {
				return nil, fmt.Errorf("tool %s has invalid query key %q", tool.Name, key)
			}
		}
		out = append(out, tool)
	}
	return out, nil
}
