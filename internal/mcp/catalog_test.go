package mcp

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	convenemcp "github.com/IAmRiteshKoushik/convene-platform/mcp"
)

func TestCatalogMatchesSessionGets(t *testing.T) {
	t.Parallel()

	tools, err := Load(convenemcp.CatalogYAML)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, tool := range tools {
		got[tool.Path] = tool.Name
	}

	root := filepath.Join("..", "..", "internal", "controller")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	endpointRE := regexp.MustCompile(`Endpoint:\s+"([^"]+)"`)
	methodRE := regexp.MustCompile(`Method:\s+http\.Method([A-Za-z]+)`)
	want := map[string]struct{}{}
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
			if methods[i][1] != "Get" {
				continue
			}
			endpoint := endpoints[i][1]
			if strings.Contains(endpoint, "/partner/") {
				continue
			}
			path := "/" + entry.Name()
			if endpoint != "/" {
				path += endpoint
			}
			want[path] = struct{}{}
		}
	}

	for path := range want {
		if _, ok := got[path]; !ok {
			t.Errorf("missing GET %s", path)
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("catalog has extra GET %s", path)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("catalog has %d tools, controllers have %d session GETs", len(got), len(want))
	}
}
