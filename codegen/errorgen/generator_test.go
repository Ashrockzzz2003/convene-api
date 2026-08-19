package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadErrorKindsRejectsDuplicateNames(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "err_kind.yaml")
	config := `version: 1
kinds:
  - name: invalid
    http_status: http.StatusBadRequest
  - name: invalid
    http_status: http.StatusBadRequest
`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	_, err := loadErrorKinds(configPath)
	if err == nil {
		t.Fatal("expected duplicate error kind name to fail")
	}
	if !strings.Contains(err.Error(), `duplicate error kind name "invalid"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadErrorKindsAllowsMissingHTTPStatus(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "err_kind.yaml")
	config := `version: 1
kinds:
  - name: internal
`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	errorKinds, err := loadErrorKinds(configPath)
	if err != nil {
		t.Fatalf("load error kinds: %v", err)
	}
	if len(errorKinds) != 1 {
		t.Fatalf("got %d error kinds, want 1", len(errorKinds))
	}
	if errorKinds[0].HTTPStatus != "" {
		t.Fatalf("got HTTP status %q, want empty", errorKinds[0].HTTPStatus)
	}
}
