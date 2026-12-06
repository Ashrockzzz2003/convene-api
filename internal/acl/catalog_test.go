package acl_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/IAmRiteshKoushik/convene-platform/internal/acl"
	"github.com/google/uuid"
)

func testCatalog(t *testing.T) *acl.Catalog {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Join(filepath.Dir(file), "..", "..")
	catalog, err := acl.Load(
		filepath.Join(root, "config", "acl", "roles.yaml"),
		filepath.Join(root, "config", "acl", "routes.yaml"),
	)
	if err != nil {
		t.Fatalf("load acl: %v", err)
	}
	return catalog
}

func TestLoadRejectsUnknownRoutePermission(t *testing.T) {
	_, err := acl.NewCatalog(
		[]string{"venue.read"},
		map[string]acl.RoleDef{
			"admin": {Scope: acl.ScopeOrganization, Permissions: []string{"venue.read"}},
		},
		[]acl.RouteRule{
			{Method: "GET", Path: "/venue", Permission: "venue.missing", Scope: acl.ScopeOrg},
		},
	)
	if err == nil {
		t.Fatal("expected error for unknown permission")
	}
}

func TestLoadRejectsDuplicateRoute(t *testing.T) {
	_, err := acl.NewCatalog(
		[]string{"venue.read"},
		map[string]acl.RoleDef{
			"admin": {Scope: acl.ScopeOrganization, Permissions: []string{"venue.read"}},
		},
		[]acl.RouteRule{
			{Method: "GET", Path: "/venue", Permission: "venue.read", Scope: acl.ScopeOrg},
			{Method: "GET", Path: "/venue", Permission: "venue.read", Scope: acl.ScopeOrg},
		},
	)
	if err == nil {
		t.Fatal("expected duplicate route error")
	}
}

func TestMatchAuthRoutes(t *testing.T) {
	c := testCatalog(t)

	rule, ok := c.Match("POST", "/api/v1/auth/login")
	if !ok || rule.Access != acl.AccessPublic {
		t.Fatalf("login: got ok=%v access=%q", ok, rule.Access)
	}

	rule, ok = c.Match("GET", "/auth/me")
	if !ok || rule.Access != acl.AccessAuthenticated {
		t.Fatalf("me: got ok=%v access=%q", ok, rule.Access)
	}

	rule, ok = c.Match("GET", "/transport/self")
	if !ok || rule.Access != acl.AccessSelf {
		t.Fatalf("transport self: got ok=%v access=%q", ok, rule.Access)
	}

	rule, ok = c.Match("POST", "/transport/0198c2d1-0000-7000-8000-000000000002/allot")
	if !ok || rule.Permission != "transport.allot" || rule.Scope != acl.ScopeOrg {
		t.Fatalf("transport allot: %+v ok=%v", rule, ok)
	}

	rule, ok = c.Match("GET", "/venue/0198c2d1-0000-7000-8000-000000000001")
	if !ok || rule.Permission != "venue.read" {
		t.Fatalf("venue detail: %+v ok=%v", rule, ok)
	}

	rule, ok = c.Match("POST", "/aiaction/uploads")
	if !ok || rule.Access != acl.AccessAuthenticated {
		t.Fatalf("aiaction uploads post: %+v ok=%v", rule, ok)
	}
	rule, ok = c.Match("GET", "/aiaction/uploads")
	if !ok || rule.Access != acl.AccessAuthenticated {
		t.Fatalf("aiaction uploads list: %+v ok=%v", rule, ok)
	}
	rule, ok = c.Match("GET", "/aiaction/uploads/0198c2d1-0000-7000-8000-0000000000aa")
	if !ok || rule.Access != acl.AccessAuthenticated {
		t.Fatalf("aiaction upload get: %+v ok=%v", rule, ok)
	}
}

func TestAuthorizeIdentities(t *testing.T) {
	c := testCatalog(t)

	transportOrg := uuid.MustParse("0198c2d1-0000-7000-8000-000000000002")
	financeOrg := uuid.MustParse("0198c2d1-0000-7000-8000-000000000006")

	guest := acl.Principal{UserID: uuid.New()}
	if c.Authorize(guest, "transport.allot", &transportOrg) {
		t.Fatal("guest must not allot transport")
	}

	verticalAdmin := acl.Principal{
		UserID: uuid.New(),
		Memberships: []acl.Membership{
			{OrgID: transportOrg, OrgSlug: "transport", Role: acl.RoleAdmin},
		},
	}
	if !c.Authorize(verticalAdmin, "transport.allot", &transportOrg) {
		t.Fatal("transport admin should allot in transport org")
	}
	if c.Authorize(verticalAdmin, "transport.allot", &financeOrg) {
		t.Fatal("transport admin must not allot in finance org")
	}
	if c.Authorize(verticalAdmin, "procurement.approve", &financeOrg) {
		t.Fatal("transport admin must not approve finance")
	}

	verticalMember := acl.Principal{
		UserID: uuid.New(),
		Memberships: []acl.Membership{
			{OrgID: transportOrg, OrgSlug: "transport", Role: acl.RoleMember},
		},
	}
	if c.Authorize(verticalMember, "transport.allot", &transportOrg) {
		t.Fatal("transport member must not allot")
	}
	if !c.Authorize(verticalMember, "transport.read", &transportOrg) {
		t.Fatal("transport member should read transport")
	}

	accomOrg := uuid.MustParse("0198c2d1-0000-7000-8000-000000000003")
	accomMember := acl.Principal{
		UserID: uuid.New(),
		Memberships: []acl.Membership{
			{OrgID: accomOrg, OrgSlug: "accommodation", Role: acl.RoleMember},
		},
	}
	if !c.Authorize(accomMember, "accommodation.room.move", &accomOrg) {
		t.Fatal("accommodation member should move rooms")
	}
	if c.Authorize(accomMember, "accommodation.room.write", &accomOrg) {
		t.Fatal("accommodation member must not create/delete rooms")
	}

	rule, ok := c.Match("POST", "/accommodation/pool/0198c2d1-0000-7000-8000-000000000003/rooms/x/move")
	if !ok || rule.Permission != "accommodation.room.move" {
		t.Fatalf("move room route: %+v ok=%v", rule, ok)
	}

	generalAdmin := acl.Principal{
		UserID:         uuid.New(),
		IsGeneralAdmin: true,
	}
	if !c.Authorize(generalAdmin, "transport.allot", &transportOrg) {
		t.Fatal("general admin should allot transport")
	}
	if !c.Authorize(generalAdmin, "procurement.approve", &financeOrg) {
		t.Fatal("general admin should approve finance")
	}

	superAdmin := acl.Principal{
		UserID:                  uuid.New(),
		IsPlatformAdministrator: true,
	}
	if !c.Authorize(superAdmin, "transport.allot", nil) {
		t.Fatal("super admin should pass with nil org")
	}
	if !c.Authorize(superAdmin, "procurement.approve", &financeOrg) {
		t.Fatal("super admin should approve finance")
	}

	hallOrg := uuid.MustParse("0198c2d1-0000-7000-8000-000000000001")
	hallAdmin := acl.Principal{
		UserID: uuid.New(),
		Memberships: []acl.Membership{
			{OrgID: hallOrg, OrgSlug: "hall", Role: acl.RoleAdmin},
		},
	}
	if c.Authorize(hallAdmin, "venue.write", &hallOrg) {
		t.Fatal("vertical admin must not have venue CUD")
	}
	if !c.Authorize(hallAdmin, "event.write", &hallOrg) {
		t.Fatal("hall admin should write events")
	}
	if !c.Authorize(generalAdmin, "venue.write", &hallOrg) {
		t.Fatal("general admin should have venue CUD")
	}
	if !c.Authorize(superAdmin, "venue.write", nil) {
		t.Fatal("super admin should have venue CUD")
	}

	registrationOrg := uuid.MustParse("0198c2d1-0000-7000-8000-000000000009")
	registrationMember := acl.Principal{
		UserID: uuid.New(),
		Memberships: []acl.Membership{
			{OrgID: registrationOrg, OrgSlug: "registration", Role: acl.RoleMember},
		},
	}
	if !c.Authorize(registrationMember, "registration.read", &registrationOrg) {
		t.Fatal("registration member should read the roster")
	}
	if c.Authorize(registrationMember, "registration.detail", &registrationOrg) {
		t.Fatal("registration member must not see detail")
	}
	if c.Authorize(registrationMember, "registration.sync", &registrationOrg) {
		t.Fatal("registration member must not sync")
	}
	if !c.Authorize(registrationMember, "registration.desk", &registrationOrg) {
		t.Fatal("registration member should mark present and kit")
	}
	registrationAdmin := acl.Principal{
		UserID: uuid.New(),
		Memberships: []acl.Membership{
			{OrgID: registrationOrg, OrgSlug: "registration", Role: acl.RoleAdmin},
		},
	}
	if !c.Authorize(registrationAdmin, "registration.detail", &registrationOrg) {
		t.Fatal("registration admin should see detail")
	}
	if !c.Authorize(registrationAdmin, "registration.sync", &registrationOrg) {
		t.Fatal("registration admin should sync")
	}
	if !c.Authorize(registrationAdmin, "registration.desk", &registrationOrg) {
		t.Fatal("registration admin should mark present and kit")
	}
	if c.Authorize(hallAdmin, "registration.read", &registrationOrg) {
		t.Fatal("hall admin must not read registrations")
	}
	if c.Authorize(hallAdmin, "registration.desk", &registrationOrg) {
		t.Fatal("hall admin must not mark present and kit")
	}
	if !c.Authorize(generalAdmin, "registration.detail", &registrationOrg) {
		t.Fatal("general admin should see registration detail")
	}
	if !c.Authorize(superAdmin, "registration.sync", nil) {
		t.Fatal("super admin should sync")
	}

	rule, ok = c.Match("GET", "/users/registrations")
	if !ok || rule.Permission != "registration.read" {
		t.Fatalf("registrations route: %+v ok=%v", rule, ok)
	}
	rule, ok = c.Match("GET", "/users/mentees")
	if !ok || rule.Permission != "registration.read" {
		t.Fatalf("mentees route: %+v ok=%v", rule, ok)
	}
	rule, ok = c.Match("GET", "/users/revenue")
	if !ok || rule.Permission != "registration.detail" {
		t.Fatalf("revenue route: %+v ok=%v", rule, ok)
	}
	rule, ok = c.Match("POST", "/users/sync")
	if !ok || rule.Permission != "registration.sync" {
		t.Fatalf("sync route: %+v ok=%v", rule, ok)
	}
	rule, ok = c.Match("PATCH", "/users/registrations/desk")
	if !ok || rule.Permission != "registration.desk" {
		t.Fatalf("desk route: %+v ok=%v", rule, ok)
	}
}
