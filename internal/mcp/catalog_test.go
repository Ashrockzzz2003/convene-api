package mcp

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	convenemcp "github.com/IAmRiteshKoushik/convene-platform/mcp"
)

func TestCatalogMatchesSessionGetsAndWriteRoutes(t *testing.T) {
	t.Parallel()

	tools, err := Load(convenemcp.CatalogYAML)
	if err != nil {
		t.Fatal(err)
	}
	gotGets := map[string]string{}
	gotWrites := map[string]string{}
	for _, tool := range tools {
		if tool.Method == "GET" {
			gotGets[tool.Path] = tool.Name
		} else {
			if tool.Method == "DELETE" {
				t.Fatalf("write tool %s uses DELETE, which must remain UI-only", tool.Name)
			}
			if IsForbiddenWritePath(tool.Path) {
				t.Fatalf("write tool %s targets forbidden path %s", tool.Name, tool.Path)
			}
			gotWrites[tool.Method+" "+tool.Path] = tool.Name
		}
	}

	root := filepath.Join("..", "..", "internal", "controller")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	endpointRE := regexp.MustCompile(`Endpoint:\s+"([^"]+)"`)
	methodRE := regexp.MustCompile(`Method:\s+http\.Method([A-Za-z]+)`)
	wantGets := map[string]struct{}{}
	allControllerRoutes := map[string]struct{}{}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "devutil" {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, entry.Name(), "routes.go"))
		if err != nil {
			t.Fatal(err)
		}
		endpoints := endpointRE.FindAllStringSubmatch(string(body), -1)
		methods := methodRE.FindAllStringSubmatch(string(body), -1)
		if len(endpoints) != len(methods) {
			t.Fatalf("%s has %d endpoints and %d methods", entry.Name(), len(endpoints), len(methods))
		}
		for i := range endpoints {
			method := strings.ToUpper(methods[i][1])
			endpoint := endpoints[i][1]
			if strings.Contains(endpoint, "/partner/") {
				continue
			}
			path := "/" + entry.Name()
			if endpoint != "/" {
				path += endpoint
			}
			allControllerRoutes[method+" "+path] = struct{}{}
			if method == "GET" {
				wantGets[path] = struct{}{}
			}
		}
	}

	// Verify all controller GET routes (except devutil and partner) are in catalog.
	for path := range wantGets {
		if _, ok := gotGets[path]; !ok {
			t.Errorf("missing GET %s", path)
		}
	}
	for path := range gotGets {
		if _, ok := wantGets[path]; !ok {
			t.Errorf("catalog has extra GET %s", path)
		}
	}

	// Verify every write tool in the catalog maps to a real controller route.
	if len(gotWrites) == 0 {
		t.Fatal("expected write tools in catalog")
	}
	for route, name := range gotWrites {
		if _, ok := allControllerRoutes[route]; !ok {
			t.Errorf("write tool %s points to non-existent controller route %s", name, route)
		}
	}
}

func TestLoadRejectsForbiddenWritePrefixes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		method string
		path   string
	}{
		{"sync_registrations", "POST", "/users/sync"},
		{"create_pool", "POST", "/accommodation/pool"},
		{"update_room", "PATCH", "/accommodation/pool/{id}/rooms/{roomId}"},
		{"delete_venue", "DELETE", "/venue/{id}"},
		{"delete_event", "DELETE", "/event/{id}"},
		{"login_user", "POST", "/auth/login"},
		{"approve_ai", "POST", "/aiaction/{id}/approve"},
		{"reject_ai", "POST", "/aiaction/{id}/reject"},
		{"upsert_release", "PUT", "/apprelease"},
		{"devutil_post", "POST", "/devutil/probe"},
	}

	for _, tc := range cases {
		raw := "tools:\n  - name: " + tc.name + "\n    method: " + tc.method + "\n    path: " + tc.path + "\n    description: test\n"
		if _, err := Load([]byte(raw)); err == nil {
			t.Errorf("expected Load to reject forbidden write %s %s", tc.method, tc.path)
		}
	}
}
