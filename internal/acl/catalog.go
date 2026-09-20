package acl

import (
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const (
	AccessPublic        = "public"
	AccessAuthenticated = "authenticated"
	AccessSelf          = "self"

	ScopeOrg      = "org"
	ScopePlatform = "platform"

	RoleAdmin         = "admin"
	RoleMember        = "member"
	RoleGeneralAdmin  = "general_admin"
	ScopeOrganization = "ORGANIZATION"
	ScopePLATFORM     = "PLATFORM"
)

type RoleDef struct {
	Scope       string   `koanf:"scope"`
	Description string   `koanf:"description"`
	Permissions []string `koanf:"permissions"`
}

type rolesFile struct {
	Permissions []string           `koanf:"permissions"`
	Roles       map[string]RoleDef `koanf:"roles"`
}

type RouteRule struct {
	Method     string `koanf:"method"`
	Path       string `koanf:"path"`
	Access     string `koanf:"access"`
	Permission string `koanf:"permission"`
	Scope      string `koanf:"scope"`
}

type routesFile struct {
	Routes []RouteRule `koanf:"routes"`
}

// Catalog is the startup-loaded ACL config.
type Catalog struct {
	permissions map[string]struct{}
	roles       map[string]RoleDef
	routes      []compiledRoute
}

type compiledRoute struct {
	method     string
	segments   []string
	access     string
	permission string
	scope      string
}

// Membership is an effective org grant for nav / Authorize.
type Membership struct {
	OrgID   uuid.UUID
	OrgSlug string
	Role    string
}

// Principal carries identity used by Authorize.
type Principal struct {
	UserID                  uuid.UUID
	IsPlatformAdministrator bool
	IsGeneralAdmin          bool
	Memberships             []Membership
}

// Load reads roles.yaml and routes.yaml, validates cross-references, and fails on duplicates.
func Load(rolesPath, routesPath string) (*Catalog, error) {
	rolesK := koanf.New(".")
	if err := rolesK.Load(file.Provider(rolesPath), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load roles: %w", err)
	}
	var rf rolesFile
	if err := rolesK.Unmarshal("", &rf); err != nil {
		return nil, fmt.Errorf("decode roles: %w", err)
	}

	routesK := koanf.New(".")
	if err := routesK.Load(file.Provider(routesPath), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load routes: %w", err)
	}
	var rtf routesFile
	if err := routesK.Unmarshal("", &rtf); err != nil {
		return nil, fmt.Errorf("decode routes: %w", err)
	}

	return NewCatalog(rf.Permissions, rf.Roles, rtf.Routes)
}

// NewCatalog builds a catalog from already-decoded config (tests).
func NewCatalog(permissions []string, roles map[string]RoleDef, routes []RouteRule) (*Catalog, error) {
	c := &Catalog{
		permissions: make(map[string]struct{}, len(permissions)),
		roles:       make(map[string]RoleDef, len(roles)),
	}

	for _, p := range permissions {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, fmt.Errorf("empty permission name")
		}
		if _, ok := c.permissions[p]; ok {
			return nil, fmt.Errorf("duplicate permission %q", p)
		}
		c.permissions[p] = struct{}{}
	}

	for name, role := range roles {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("empty role name")
		}
		if role.Scope != ScopeOrganization && role.Scope != ScopePLATFORM {
			return nil, fmt.Errorf("role %q: invalid scope %q", name, role.Scope)
		}
		for _, p := range role.Permissions {
			if _, ok := c.permissions[p]; !ok {
				return nil, fmt.Errorf("role %q references unknown permission %q", name, p)
			}
		}
		c.roles[name] = role
	}

	seen := make(map[string]struct{}, len(routes))
	for i, rule := range routes {
		method := strings.ToUpper(strings.TrimSpace(rule.Method))
		path := normalizePath(rule.Path)
		if method == "" || path == "" {
			return nil, fmt.Errorf("route[%d]: method and path are required", i)
		}
		key := method + " " + path
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("duplicate route %s", key)
		}
		seen[key] = struct{}{}

		access := strings.TrimSpace(rule.Access)
		permission := strings.TrimSpace(rule.Permission)
		scope := strings.TrimSpace(rule.Scope)

		if permission != "" {
			if _, ok := c.permissions[permission]; !ok {
				return nil, fmt.Errorf("route %s: unknown permission %q", key, permission)
			}
			if access == "" {
				access = "permission"
			}
			if scope == "" {
				scope = ScopeOrg
			}
			if scope != ScopeOrg && scope != ScopePlatform {
				return nil, fmt.Errorf("route %s: invalid scope %q", key, scope)
			}
		} else {
			switch access {
			case AccessPublic, AccessAuthenticated, AccessSelf:
			default:
				return nil, fmt.Errorf("route %s: access must be public, authenticated, or self when permission is unset", key)
			}
		}

		c.routes = append(c.routes, compiledRoute{
			method:     method,
			segments:   splitPath(path),
			access:     access,
			permission: permission,
			scope:      scope,
		})
	}

	return c, nil
}

// Match finds the route rule for method+path. Path may include the /api/v1 prefix.
func (c *Catalog) Match(method, path string) (RouteRule, bool) {
	method = strings.ToUpper(strings.TrimSpace(method))
	path = stripAPIPrefix(normalizePath(path))
	segs := splitPath(path)

	for _, route := range c.routes {
		if route.method != method {
			continue
		}
		if !matchSegments(route.segments, segs) {
			continue
		}
		return RouteRule{
			Method:     route.method,
			Path:       "/" + strings.Join(route.segments, "/"),
			Access:     route.access,
			Permission: route.permission,
			Scope:      route.scope,
		}, true
	}
	return RouteRule{}, false
}

// RolePermissions returns the permission set for a role name.
func (c *Catalog) RolePermissions(roleName string) map[string]struct{} {
	role, ok := c.roles[roleName]
	if !ok {
		return nil
	}
	out := make(map[string]struct{}, len(role.Permissions))
	for _, p := range role.Permissions {
		out[p] = struct{}{}
	}
	return out
}

// HasPermission reports whether roleName lists permission.
func (c *Catalog) HasPermission(roleName, permission string) bool {
	role, ok := c.roles[roleName]
	if !ok {
		return false
	}
	for _, p := range role.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// Authorize decides whether principal may use permission on resourceOrgID.
// Super admin always passes. General admin passes for any ops permission in general_admin.
// Org-scoped checks require a membership whose org matches resourceOrgID.
func (c *Catalog) Authorize(principal Principal, permission string, resourceOrgID *uuid.UUID) bool {
	if permission == "" {
		return false
	}
	if _, ok := c.permissions[permission]; !ok {
		return false
	}
	if principal.IsPlatformAdministrator {
		return true
	}
	if principal.IsGeneralAdmin && c.HasPermission(RoleGeneralAdmin, permission) {
		return true
	}
	if resourceOrgID == nil {
		return false
	}
	for _, m := range principal.Memberships {
		if m.OrgID != *resourceOrgID {
			continue
		}
		if c.HasPermission(m.Role, permission) {
			return true
		}
	}
	return false
}

// Permissions returns the sorted permission catalog (for seed / introspection).
func (c *Catalog) Permissions() []string {
	out := make([]string, 0, len(c.permissions))
	for p := range c.permissions {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// Roles returns the role map.
func (c *Catalog) Roles() map[string]RoleDef {
	return c.roles
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	for strings.Contains(path, "//") {
		path = strings.ReplaceAll(path, "//", "/")
	}
	if len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	return path
}

func stripAPIPrefix(path string) string {
	const prefix = "/api/v1"
	if strings.HasPrefix(path, prefix+"/") || path == prefix {
		path = strings.TrimPrefix(path, prefix)
		if path == "" {
			return "/"
		}
		return path
	}
	return path
}

func splitPath(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func matchSegments(pattern, actual []string) bool {
	if len(pattern) != len(actual) {
		return false
	}
	for i := range pattern {
		if strings.HasPrefix(pattern[i], ":") {
			continue
		}
		if pattern[i] != actual[i] {
			return false
		}
	}
	return true
}
