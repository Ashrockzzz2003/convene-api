package mcp

import (
	"reflect"
	"testing"

	convenemcp "github.com/IAmRiteshKoushik/convene-platform/mcp"
)

func TestWriteBodiesAreClosedSchemas(t *testing.T) {
	t.Parallel()

	tools, err := Load(convenemcp.CatalogYAML)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Tool{}
	for _, tool := range tools {
		byName[tool.Name] = tool
		if !tool.AcceptsBody() {
			if len(tool.BodySchema) != 0 {
				t.Errorf("%s has a body schema but does not accept a body", tool.Name)
			}
			continue
		}
		schema := bodyInputSchema(tool)
		if schema["additionalProperties"] != false {
			t.Errorf("%s body is an open object", tool.Name)
		}
		if _, ok := schema["properties"].(map[string]any); !ok {
			t.Errorf("%s body has no properties", tool.Name)
		}
	}

	allot := byName["allot_transport"]
	cab := prop(t, allot.BodySchema, "cab_type")
	if got, want := stringEnums(t, cab), []string{"COLLEGE", "PRIVATE"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("cab_type enum = %v, want %v", got, want)
	}
	car := prop(t, allot.BodySchema, "car_model")
	if _, ok := car["enum"]; ok {
		t.Fatal("car_model must stay a free vehicle name, not an enum")
	}

	created := byName["create_transport"]
	pickup := prop(t, created.BodySchema, "pickup")
	location := prop(t, pickup, "location")
	got := stringEnums(t, location)
	for _, token := range []string{"AIRPORT", "RAILWAY_STATION", "GOOGLE_MAPS_URL", "AB3_FRONT_DESK", "AB2_FRONT_DESK"} {
		if !contains(got, token) {
			t.Errorf("pickup.location missing %s", token)
		}
	}
	if contains(got, "COLLEGE") {
		t.Fatal("COLLEGE is a campus_location, not a location")
	}

	if notes := prop(t, byName["update_transport"].BodySchema, "notes"); notes["type"] != "string" {
		t.Fatalf("update_transport notes type = %#v, want string", notes["type"])
	}
	desk := byName["update_registration_desk"]
	if prop(t, desk.BodySchema, "email")["type"] != "string" {
		t.Fatal("update_registration_desk email must be a string")
	}
	if prop(t, desk.BodySchema, "present")["type"] != "boolean" {
		t.Fatal("update_registration_desk present must be a boolean")
	}
	if prop(t, desk.BodySchema, "kit_issued")["type"] != "boolean" {
		t.Fatal("update_registration_desk kit_issued must be a boolean")
	}

	status := queryEnum(t, byName["list_transport"], "status")
	if !contains(status, "OPEN") || !contains(status, "CANCELLED") {
		t.Fatalf("list_transport status enum = %v", status)
	}
	platform := queryEnum(t, byName["check_app_release"], "platform")
	if got, want := platform, []string{"android", "ios"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("platform enum = %v", got)
	}
}

func prop(t *testing.T, schema map[string]any, name string) map[string]any {
	t.Helper()
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("no properties on schema")
	}
	child, ok := props[name].(map[string]any)
	if !ok {
		t.Fatalf("property %s missing", name)
	}
	return child
}

func stringEnums(t *testing.T, schema map[string]any) []string {
	t.Helper()
	raw, ok := schema["enum"].([]any)
	if !ok {
		t.Fatalf("enum missing: %#v", schema["enum"])
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("enum value %v is not a string", item)
		}
		out = append(out, text)
	}
	return out
}

func queryEnum(t *testing.T, tool Tool, key string) []string {
	t.Helper()
	vals, ok := tool.QueryEnums[key]
	if !ok {
		t.Fatalf("%s has no query enum %s", tool.Name, key)
	}
	return vals
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
