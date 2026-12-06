package mcp

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Tool is one catalogued Convene API operation.
// GET tools execute directly; non-GET tools only propose HITL actions for
// out-of-band human approval.
type Tool struct {
	Name        string              `yaml:"name"`
	Method      string              `yaml:"method"`
	Path        string              `yaml:"path"`
	Description string              `yaml:"description"`
	Query       []string            `yaml:"query"`
	Destructive bool                `yaml:"destructive"`
	HasBody     *bool               `yaml:"has_body"`
	BodyHint    string              `yaml:"body_hint"`
	BodySchema  map[string]any      `yaml:"body_schema"`
	QueryEnums  map[string][]string `yaml:"query_enums"`
	PathParams  []string            `yaml:"-"`
	pathRE      *regexp.Regexp
}

func (t Tool) IsWrite() bool {
	return t.Method != "GET"
}

func (t Tool) AcceptsBody() bool {
	if !t.IsWrite() {
		return false
	}
	if t.HasBody != nil {
		return *t.HasBody
	}
	return t.Method == "POST" || t.Method == "PATCH" || t.Method == "PUT"
}

func (t Tool) IsDestructive() bool {
	return t.Destructive
}

func (t Tool) MatchesPath(filledPath string) bool {
	if t.pathRE == nil {
		return false
	}
	if filledPath == "" || strings.Contains(filledPath, "..") || strings.ContainsAny(filledPath, "?# \t\r\n") {
		return false
	}
	return t.pathRE.MatchString(filledPath)
}

type catalogFile struct {
	Tools []Tool `yaml:"tools"`
}

var (
	pathParamRE = regexp.MustCompile(`\{([A-Za-z][A-Za-z0-9]*)\}`)
	toolNameRE  = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

	// DELETE is intentionally excluded from MCP writes (UI-only).
	allowedMethods = map[string]struct{}{
		"GET":   {},
		"POST":  {},
		"PATCH": {},
		"PUT":   {},
	}

	// Hard-blocked write prefixes. Registrations (/users), accommodations
	// (/accommodation), auth, devutil, apprelease, and aiaction approval routes
	// are never permitted as MCP write tools, except present/kit on the
	// registrations desk.
	forbiddenWritePrefixes = []string{
		"/users",
		"/accommodation",
		"/auth",
		"/devutil",
		"/apprelease",
		"/aiaction",
		"/ai-actions",
	}

	allowedWritePaths = map[string]struct{}{
		"/users/registrations/desk": {},
	}
)

// IsForbiddenWritePath returns true if path belongs to a route prefix that is
// blocked from MCP write proposals.
func IsForbiddenWritePath(path string) bool {
	clean := strings.ToLower(strings.TrimSpace(path))
	if _, ok := allowedWritePaths[clean]; ok {
		return false
	}
	for _, prefix := range forbiddenWritePrefixes {
		if clean == prefix || strings.HasPrefix(clean, prefix+"/") {
			return true
		}
	}
	return false
}

// FindWriteTool validates that (name, method, filledPath) matches an allowed
// write tool in the catalog and is not under a forbidden write prefix.
func FindWriteTool(tools []Tool, name, method, filledPath string) (Tool, error) {
	wantMethod := strings.ToUpper(strings.TrimSpace(method))
	cleanPath := strings.TrimSpace(filledPath)
	if IsForbiddenWritePath(cleanPath) {
		return Tool{}, fmt.Errorf("write path %q is not allowed for MCP writes", cleanPath)
	}
	for _, tool := range tools {
		if tool.Name != name {
			continue
		}
		if !tool.IsWrite() {
			return Tool{}, fmt.Errorf("tool %s is read-only", tool.Name)
		}
		if tool.Method != wantMethod {
			return Tool{}, fmt.Errorf("tool %s requires method %s, got %s", tool.Name, tool.Method, wantMethod)
		}
		if !tool.MatchesPath(cleanPath) {
			return Tool{}, fmt.Errorf("path %q does not match tool %s (%s)", cleanPath, tool.Name, tool.Path)
		}
		return tool, nil
	}
	return Tool{}, fmt.Errorf("unknown write tool %q", name)
}

func compilePathRegex(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, loc := range pathParamRE.FindAllStringIndex(pattern, -1) {
		b.WriteString(regexp.QuoteMeta(pattern[last:loc[0]]))
		b.WriteString(`[^/]+`)
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(pattern[last:]))
	b.WriteString("$")
	return regexp.Compile(b.String())
}

// Load parses the MCP catalog and enforces route, method, and forbidden write
// prefix invariants.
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
		tool.BodyHint = strings.TrimSpace(tool.BodyHint)
		if !toolNameRE.MatchString(tool.Name) {
			return nil, fmt.Errorf("tool %q has an invalid name", tool.Name)
		}
		if _, ok := seenName[tool.Name]; ok {
			return nil, fmt.Errorf("duplicate tool %s", tool.Name)
		}
		seenName[tool.Name] = struct{}{}
		if _, ok := allowedMethods[tool.Method]; !ok {
			return nil, fmt.Errorf("tool %s has unsupported method %s", tool.Name, tool.Method)
		}
		if tool.Path == "" || !strings.HasPrefix(tool.Path, "/") || strings.HasSuffix(tool.Path, "/") {
			return nil, fmt.Errorf("tool %s has invalid path %q", tool.Name, tool.Path)
		}
		if tool.IsWrite() && IsForbiddenWritePath(tool.Path) {
			return nil, fmt.Errorf("tool %s targets forbidden write path %q", tool.Name, tool.Path)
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
		re, err := compilePathRegex(tool.Path)
		if err != nil {
			return nil, fmt.Errorf("tool %s path regex: %w", tool.Name, err)
		}
		tool.pathRE = re
		for _, key := range tool.Query {
			if key == "" || strings.ContainsAny(key, " \t{}") {
				return nil, fmt.Errorf("tool %s has invalid query key %q", tool.Name, key)
			}
		}
		if err := validateBodySchema(tool); err != nil {
			return nil, err
		}
		if err := validateQueryEnums(tool); err != nil {
			return nil, err
		}
		out = append(out, tool)
	}
	return out, nil
}

func validateQueryEnums(tool Tool) error {
	if len(tool.QueryEnums) == 0 {
		return nil
	}
	allowed := map[string]struct{}{}
	for _, key := range tool.Query {
		allowed[key] = struct{}{}
	}
	for key, vals := range tool.QueryEnums {
		if _, ok := allowed[key]; !ok {
			return fmt.Errorf("tool %s query enum %q is not a query key", tool.Name, key)
		}
		if len(vals) == 0 {
			return fmt.Errorf("tool %s query enum %q is empty", tool.Name, key)
		}
		for _, val := range vals {
			if strings.TrimSpace(val) == "" {
				return fmt.Errorf("tool %s query enum %q has a blank value", tool.Name, key)
			}
		}
	}
	return nil
}

func validateBodySchema(tool Tool) error {
	if len(tool.BodySchema) == 0 {
		return nil
	}
	if !tool.AcceptsBody() {
		return fmt.Errorf("tool %s has a body schema but does not accept a body", tool.Name)
	}
	return validateSchemaNode(tool.Name, "body", tool.BodySchema, true)
}

func validateSchemaNode(toolName, path string, node map[string]any, top bool) error {
	typ, _ := node["type"].(string)
	if typ == "" {
		return fmt.Errorf("tool %s %s needs a type", toolName, path)
	}
	if raw, ok := node["enum"]; ok {
		list, ok := raw.([]any)
		if !ok || len(list) == 0 {
			return fmt.Errorf("tool %s %s enum is empty", toolName, path)
		}
		for _, item := range list {
			if _, ok := item.(string); !ok {
				return fmt.Errorf("tool %s %s enum values must be strings", toolName, path)
			}
		}
	}
	if typ != "object" {
		if typ == "array" {
			if items, ok := node["items"].(map[string]any); ok {
				return validateSchemaNode(toolName, path+"[]", items, false)
			}
		}
		return nil
	}
	additional, ok := node["additionalProperties"]
	if !ok {
		return fmt.Errorf("tool %s %s must set additionalProperties", toolName, path)
	}
	allowed, isBool := additional.(bool)
	if !isBool {
		return fmt.Errorf("tool %s %s additionalProperties must be a boolean", toolName, path)
	}
	if top && allowed {
		return fmt.Errorf("tool %s body must set additionalProperties false", toolName)
	}
	props, _ := node["properties"].(map[string]any)
	for key, raw := range props {
		child, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("tool %s %s.%s is not a schema", toolName, path, key)
		}
		if err := validateSchemaNode(toolName, path+"."+key, child, false); err != nil {
			return err
		}
	}
	return nil
}
