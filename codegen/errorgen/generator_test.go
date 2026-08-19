package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadErrorKindsRejectsDuplicateNames verifies duplicate kind names fail validation.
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

	configs, err := loadErrorKindConfigs(configPath)
	if err != nil {
		t.Fatalf("load error kinds: %v", err)
	}
	_, err = validateErrorKinds(configs)
	if err == nil {
		t.Fatal("expected duplicate error kind name to fail")
	}
	if !strings.Contains(err.Error(), `duplicate error kind name "invalid"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestLoadErrorKindsAllowsMissingHTTPStatus verifies HTTP status is optional for a kind.
func TestLoadErrorKindsAllowsMissingHTTPStatus(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "err_kind.yaml")
	config := `version: 1
kinds:
  - name: internal
`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	configs, err := loadErrorKindConfigs(configPath)
	if err != nil {
		t.Fatalf("load error kinds: %v", err)
	}
	errorKinds, err := validateErrorKinds(configs)
	if err != nil {
		t.Fatalf("validate error kinds: %v", err)
	}
	if len(errorKinds) != 1 {
		t.Fatalf("got %d error kinds, want 1", len(errorKinds))
	}
	if errorKinds[0].HTTPStatus != "" {
		t.Fatalf("got HTTP status %q, want empty", errorKinds[0].HTTPStatus)
	}
}

// TestLoadErrorCodesRejectsDuplicateNames verifies code names are unique across config files.
func TestLoadErrorCodesRejectsDuplicateNames(t *testing.T) {
	configDir := t.TempDir()
	firstConfigPath := filepath.Join(configDir, "err_code_app.yaml")
	secondConfigPath := filepath.Join(configDir, "err_code_redis.yaml")
	firstConfig := `domain: AppErrors
codes:
  - name: json_marshal
    app_error_name: ReqMarshalError
    kind: internal
`
	secondConfig := `domain: RedisErrors
codes:
  - name: json_marshal
    app_error_name: RedisMarshalError
    kind: internal
`
	if err := os.WriteFile(firstConfigPath, []byte(firstConfig), 0o600); err != nil {
		t.Fatalf("write first config: %v", err)
	}
	if err := os.WriteFile(secondConfigPath, []byte(secondConfig), 0o600); err != nil {
		t.Fatalf("write second config: %v", err)
	}

	configs, err := loadErrorCodeConfigs(configDir)
	if err != nil {
		t.Fatalf("load error codes: %v", err)
	}
	_, err = validateErrorCodes(configs, []ErrorKind{{Name: "internal", ConstantName: "ERR_KIND_INTERNAL"}})
	if err == nil {
		t.Fatal("expected duplicate error code name to fail")
	}
	if !strings.Contains(err.Error(), `duplicate error code name "json_marshal"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestLoadErrorCodesRejectsUndefinedKind verifies every code references a configured kind.
func TestLoadErrorCodesRejectsUndefinedKind(t *testing.T) {
	configDir := t.TempDir()
	configPath := filepath.Join(configDir, "err_code_app.yaml")
	config := `domain: AppErrors
codes:
  - name: json_marshal
    app_error_name: ReqMarshalError
    kind: serialization
`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	configs, err := loadErrorCodeConfigs(configDir)
	if err != nil {
		t.Fatalf("load error codes: %v", err)
	}
	_, err = validateErrorCodes(configs, []ErrorKind{{Name: "internal", ConstantName: "ERR_KIND_INTERNAL"}})
	if err == nil {
		t.Fatal("expected undefined error kind to fail")
	}
	if !strings.Contains(err.Error(), `undefined error kind "serialization"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}
