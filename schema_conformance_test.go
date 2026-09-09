package a2ui_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/satorunooshie/a2ui-go"
)

func TestBundledClientToServerSchemaContract(t *testing.T) {
	raw, err := os.ReadFile("internal/schema/client_to_server.json")
	if err != nil {
		t.Fatalf("read bundled schema: %v", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled schema: %v", err)
	}

	if got := schema["type"]; got != "object" {
		t.Fatalf("schema.type = %v, want object", got)
	}
	if got := schemaNumber(t, schema, "minProperties"); got != 2 {
		t.Fatalf("schema.minProperties = %v, want 2", got)
	}
	if got := schemaNumber(t, schema, "maxProperties"); got != 2 {
		t.Fatalf("schema.maxProperties = %v, want 2", got)
	}

	properties := schemaObject(t, schema, "properties")
	version := schemaObject(t, properties, "version")
	if got := schemaStringSet(version, "enum"); !sameStringSet(got, []string{"v0.9", "v0.9.1"}) {
		t.Fatalf("version enum = %v", got)
	}

	action := schemaObject(t, properties, "action")
	if got, ok := action["additionalProperties"]; ok && got != true {
		t.Fatalf("action.additionalProperties = %v, want true or omitted", got)
	}
	if got := schemaStringSet(action, "required"); !sameStringSet(got, []string{
		"name",
		"surfaceId",
		"sourceComponentId",
		"timestamp",
		"context",
	}) {
		t.Fatalf("action.required = %v", got)
	}
	actionProperties := schemaObject(t, action, "properties")
	for _, property := range []string{"name", "surfaceId", "sourceComponentId", "timestamp"} {
		propertySchema := schemaObject(t, actionProperties, property)
		if got := propertySchema["type"]; got != "string" {
			t.Fatalf("action.%s.type = %v, want string", property, got)
		}
	}
	timestamp := schemaObject(t, actionProperties, "timestamp")
	if got := timestamp["format"]; got != "date-time" {
		t.Fatalf("action.timestamp.format = %v, want date-time", got)
	}
	actionContext := schemaObject(t, actionProperties, "context")
	if got := actionContext["type"]; got != "object" {
		t.Fatalf("action.context.type = %v, want object", got)
	}
	if got := actionContext["additionalProperties"]; got != true {
		t.Fatalf("action.context.additionalProperties = %v, want true", got)
	}

	errorSchema := schemaObject(t, properties, "error")
	errorBranches := schemaObjectArray(t, errorSchema, "oneOf")
	if len(errorBranches) != 2 {
		t.Fatalf("error.oneOf has %d branches, want 2", len(errorBranches))
	}

	validationFailed := schemaObjectByStringField(t, errorBranches, "title", "Validation Failed Error")
	if got := validationFailed["additionalProperties"]; got != false {
		t.Fatalf("validation error additionalProperties = %v, want false", got)
	}
	if got := schemaStringSet(validationFailed, "required"); !sameStringSet(got, []string{
		"code",
		"path",
		"message",
		"surfaceId",
	}) {
		t.Fatalf("validation error required = %v", got)
	}
	validationProperties := schemaObject(t, validationFailed, "properties")
	validationCode := schemaObject(t, validationProperties, "code")
	if got := validationCode["const"]; got != "VALIDATION_FAILED" {
		t.Fatalf("validation error code const = %v, want VALIDATION_FAILED", got)
	}
	for _, property := range []string{"path", "message", "surfaceId"} {
		propertySchema := schemaObject(t, validationProperties, property)
		if got := propertySchema["type"]; got != "string" {
			t.Fatalf("validation error %s.type = %v, want string", property, got)
		}
	}

	genericError := schemaObjectByStringField(t, errorBranches, "title", "Generic Error")
	if got := genericError["additionalProperties"]; got != true {
		t.Fatalf("generic error additionalProperties = %v, want true", got)
	}
	if got := schemaStringSet(genericError, "required"); !sameStringSet(got, []string{
		"code",
		"surfaceId",
		"message",
	}) {
		t.Fatalf("generic error required = %v", got)
	}
	genericProperties := schemaObject(t, genericError, "properties")
	genericCode := schemaObject(t, genericProperties, "code")
	genericCodeNot := schemaObject(t, genericCode, "not")
	if got := genericCodeNot["const"]; got != "VALIDATION_FAILED" {
		t.Fatalf("generic error code not.const = %v, want VALIDATION_FAILED", got)
	}
	for _, property := range []string{"message", "surfaceId"} {
		propertySchema := schemaObject(t, genericProperties, property)
		if got := propertySchema["type"]; got != "string" {
			t.Fatalf("generic error %s.type = %v, want string", property, got)
		}
	}
}

func TestBundledClientToServerListSchemaContract(t *testing.T) {
	raw, err := os.ReadFile("internal/schema/client_to_server_list.json")
	if err != nil {
		t.Fatalf("read bundled list schema: %v", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled list schema: %v", err)
	}

	if got := schema["type"]; got != "array" {
		t.Fatalf("list schema.type = %v, want array", got)
	}
	items := schemaObject(t, schema, "items")
	if got := items["$ref"]; got != "client_to_server.json" {
		t.Fatalf("list schema.items.$ref = %v, want client_to_server.json", got)
	}

	raw, err = os.ReadFile("internal/schema/client_to_server_list_wrapper.json")
	if err != nil {
		t.Fatalf("read bundled wrapper schema: %v", err)
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled wrapper schema: %v", err)
	}

	if got := schema["type"]; got != "object" {
		t.Fatalf("wrapper schema.type = %v, want object", got)
	}
	if got := schema["additionalProperties"]; got != false {
		t.Fatalf("wrapper schema.additionalProperties = %v, want false", got)
	}
	if got := schemaStringSet(schema, "required"); !sameStringSet(got, []string{"messages"}) {
		t.Fatalf("wrapper schema.required = %v, want [messages]", got)
	}
	properties := schemaObject(t, schema, "properties")
	messages := schemaObject(t, properties, "messages")
	if got := messages["$ref"]; got != "client_to_server_list.json" {
		t.Fatalf("wrapper schema.messages.$ref = %v, want client_to_server_list.json", got)
	}
}

func TestBundledClientDataModelSchemaContract(t *testing.T) {
	raw, err := os.ReadFile("internal/schema/client_data_model.json")
	if err != nil {
		t.Fatalf("read bundled client data model schema: %v", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled client data model schema: %v", err)
	}

	if got := schema["type"]; got != "object" {
		t.Fatalf("client data model schema.type = %v, want object", got)
	}
	if got := schema["additionalProperties"]; got != false {
		t.Fatalf("client data model schema.additionalProperties = %v, want false", got)
	}
	if got := schemaStringSet(schema, "required"); !sameStringSet(got, []string{"version", "surfaces"}) {
		t.Fatalf("client data model schema.required = %v, want [version surfaces]", got)
	}

	properties := schemaObject(t, schema, "properties")
	version := schemaObject(t, properties, "version")
	if got := schemaStringSet(version, "enum"); !sameStringSet(got, []string{"v0.9", "v0.9.1"}) {
		t.Fatalf("client data model version enum = %v", got)
	}
	surfaces := schemaObject(t, properties, "surfaces")
	if got := surfaces["type"]; got != "object" {
		t.Fatalf("client data model surfaces.type = %v, want object", got)
	}
	additionalSurface := schemaObject(t, surfaces, "additionalProperties")
	if got := additionalSurface["type"]; got != "object" {
		t.Fatalf("client data model surface value type = %v, want object", got)
	}
}

func TestBundledCapabilitiesSchemaContracts(t *testing.T) {
	raw, err := os.ReadFile("internal/schema/client_capabilities.json")
	if err != nil {
		t.Fatalf("read bundled client capabilities schema: %v", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled client capabilities schema: %v", err)
	}
	if got := schema["type"]; got != "object" {
		t.Fatalf("client capabilities schema.type = %v, want object", got)
	}
	if got := schemaStringSet(schema, "required"); !sameStringSet(got, []string{"v0.9"}) {
		t.Fatalf("client capabilities required = %v, want [v0.9]", got)
	}
	v09 := schemaObject(t, schemaObject(t, schema, "properties"), "v0.9")
	if got := schemaStringSet(v09, "required"); !sameStringSet(got, []string{"supportedCatalogIds"}) {
		t.Fatalf("client capabilities v0.9.required = %v, want [supportedCatalogIds]", got)
	}
	inlineCatalogs := schemaObject(t, schemaObject(t, v09, "properties"), "inlineCatalogs")
	items := schemaObject(t, inlineCatalogs, "items")
	if got := items["$ref"]; got != "#/$defs/Catalog" {
		t.Fatalf("client capabilities inlineCatalogs.items.$ref = %v, want #/$defs/Catalog", got)
	}

	raw, err = os.ReadFile("internal/schema/server_capabilities.json")
	if err != nil {
		t.Fatalf("read bundled server capabilities schema: %v", err)
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled server capabilities schema: %v", err)
	}
	if got := schema["type"]; got != "object" {
		t.Fatalf("server capabilities schema.type = %v, want object", got)
	}
	if got := schemaStringSet(schema, "required"); !sameStringSet(got, []string{"v0.9"}) {
		t.Fatalf("server capabilities required = %v, want [v0.9]", got)
	}
	v09 = schemaObject(t, schemaObject(t, schema, "properties"), "v0.9")
	properties := schemaObject(t, v09, "properties")
	supportedCatalogIDs := schemaObject(t, properties, "supportedCatalogIds")
	if got := supportedCatalogIDs["type"]; got != "array" {
		t.Fatalf("server capabilities supportedCatalogIds.type = %v, want array", got)
	}
	acceptsInlineCatalogs := schemaObject(t, properties, "acceptsInlineCatalogs")
	if got := acceptsInlineCatalogs["type"]; got != "boolean" {
		t.Fatalf("server capabilities acceptsInlineCatalogs.type = %v, want boolean", got)
	}
}

func TestBundledServerToClientSchemaContract(t *testing.T) {
	raw, err := os.ReadFile("internal/schema/server_to_client.json")
	if err != nil {
		t.Fatalf("read bundled server-to-client schema: %v", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled server-to-client schema: %v", err)
	}

	if got := schema["type"]; got != "object" {
		t.Fatalf("server-to-client schema.type = %v, want object", got)
	}
	branches := schemaObjectArray(t, schema, "oneOf")
	if len(branches) != 4 {
		t.Fatalf("server-to-client oneOf has %d branches, want 4", len(branches))
	}

	defs := schemaObject(t, schema, "$defs")
	for _, tt := range []struct {
		defName string
		field   string
	}{
		{defName: "CreateSurfaceMessage", field: "createSurface"},
		{defName: "UpdateComponentsMessage", field: "updateComponents"},
		{defName: "UpdateDataModelMessage", field: "updateDataModel"},
		{defName: "DeleteSurfaceMessage", field: "deleteSurface"},
	} {
		def := schemaObject(t, defs, tt.defName)
		if got := def["additionalProperties"]; got != false {
			t.Fatalf("%s.additionalProperties = %v, want false", tt.defName, got)
		}
		if got := schemaStringSet(def, "required"); !sameStringSet(got, []string{"version", tt.field}) {
			t.Fatalf("%s.required = %v, want [version %s]", tt.defName, got, tt.field)
		}
		properties := schemaObject(t, def, "properties")
		version := schemaObject(t, properties, "version")
		if got := schemaStringSet(version, "enum"); !sameStringSet(got, []string{"v0.9", "v0.9.1"}) {
			t.Fatalf("%s.version enum = %v", tt.defName, got)
		}
	}

	createSurface := schemaObject(t, schemaObject(t, schemaObject(t, defs, "CreateSurfaceMessage"), "properties"), "createSurface")
	if got := schemaStringSet(createSurface, "required"); !sameStringSet(got, []string{"surfaceId", "catalogId"}) {
		t.Fatalf("createSurface.required = %v, want [surfaceId catalogId]", got)
	}
	createTheme := schemaObject(t, schemaObject(t, createSurface, "properties"), "theme")
	if got := createTheme["$ref"]; got != "catalog.json#/$defs/theme" {
		t.Fatalf("createSurface.theme.$ref = %v, want catalog.json#/$defs/theme", got)
	}

	updateComponents := schemaObject(t, schemaObject(t, schemaObject(t, defs, "UpdateComponentsMessage"), "properties"), "updateComponents")
	if got := schemaStringSet(updateComponents, "required"); !sameStringSet(got, []string{"surfaceId", "components"}) {
		t.Fatalf("updateComponents.required = %v, want [surfaceId components]", got)
	}
	components := schemaObject(t, schemaObject(t, updateComponents, "properties"), "components")
	if got := components["minItems"]; got != float64(1) {
		t.Fatalf("updateComponents.components.minItems = %v, want 1", got)
	}
	items := schemaObject(t, components, "items")
	if got := items["$ref"]; got != "catalog.json#/$defs/anyComponent" {
		t.Fatalf("updateComponents.components.items.$ref = %v, want catalog.json#/$defs/anyComponent", got)
	}
}

func TestBundledServerToClientListSchemaContract(t *testing.T) {
	raw, err := os.ReadFile("internal/schema/server_to_client_list.json")
	if err != nil {
		t.Fatalf("read bundled server-to-client list schema: %v", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled server-to-client list schema: %v", err)
	}
	if got := schema["type"]; got != "array" {
		t.Fatalf("server-to-client list schema.type = %v, want array", got)
	}
	items := schemaObject(t, schema, "items")
	if got := items["$ref"]; got != "server_to_client.json" {
		t.Fatalf("server-to-client list schema.items.$ref = %v, want server_to_client.json", got)
	}

	raw, err = os.ReadFile("internal/schema/server_to_client_list_wrapper.json")
	if err != nil {
		t.Fatalf("read bundled server-to-client wrapper schema: %v", err)
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode bundled server-to-client wrapper schema: %v", err)
	}
	if got := schema["type"]; got != "object" {
		t.Fatalf("server-to-client wrapper schema.type = %v, want object", got)
	}
	if got := schema["additionalProperties"]; got != false {
		t.Fatalf("server-to-client wrapper additionalProperties = %v, want false", got)
	}
	if got := schemaStringSet(schema, "required"); !sameStringSet(got, []string{"messages"}) {
		t.Fatalf("server-to-client wrapper required = %v, want [messages]", got)
	}
	messages := schemaObject(t, schemaObject(t, schema, "properties"), "messages")
	if got := messages["$ref"]; got != "server_to_client_list.json" {
		t.Fatalf("server-to-client wrapper messages.$ref = %v, want server_to_client_list.json", got)
	}
}

func TestDecoderConformsToBundledClientToServerSchema(t *testing.T) {
	decoder := a2ui.NewDecoder[a2ui.Extensions](
		a2ui.WithAcceptedVersions(a2ui.Version091, a2ui.Version09),
	)

	tests := []struct {
		name       string
		payload    string
		wantErr    error
		wantAnyErr bool
	}{
		{
			name: "schema-valid minimal action",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "checkout.submit",
			    "surfaceId": "checkout",
			    "sourceComponentId": "submit",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  }
			}`,
		},
		{
			name: "schema-valid v0.9 action when explicitly accepted",
			payload: `{
			  "version": "v0.9",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  }
			}`,
		},
		{
			name: "schema-valid action id and extensions",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "checkout.submit",
			    "surfaceId": "checkout",
			    "sourceComponentId": "submit",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {"orderId":"ord_123"},
			    "actionId": "onSubmit",
			    "sourceMessageId": "msg_123",
			    "metadata": {"traceId":"tr_123"}
			  }
			}`,
		},
		{
			name: "schema-valid arbitrary action extension values",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "debug.inspect",
			    "surfaceId": "debug",
			    "sourceComponentId": "button",
			    "timestamp": "2026-09-04T20:20:00+09:00",
			    "context": {"nested":{"ok":true}},
			    "number": 42,
			    "array": [1, 2, 3],
			    "object": {"enabled":true},
			    "nullValue": null
			  }
			}`,
		},
		{
			name: "schema-valid validation error",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "VALIDATION_FAILED",
			    "surfaceId": "checkout",
			    "path": "/components/0/text",
			    "message": "text must be a string"
			  }
			}`,
		},
		{
			name: "schema-valid generic error with extension fields",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "RENDER_FAILED",
			    "surfaceId": "checkout",
			    "message": "renderer failed",
			    "renderer": "ios",
			    "retryable": true
			  }
			}`,
		},
		{
			name: "schema-valid generic error with non-string code",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": {"category":"render"},
			    "surfaceId": "checkout",
			    "message": "renderer failed"
			  }
			}`,
		},
		{
			name: "schema-valid generic error with null code",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": null,
			    "surfaceId": "checkout",
			    "message": "renderer failed"
			  }
			}`,
		},
		{
			name: "schema-valid generic error with path extension",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "RENDER_FAILED",
			    "surfaceId": "checkout",
			    "message": "renderer failed",
			    "path": "/components/0/text"
			  }
			}`,
		},
		{
			name: "schema-invalid root is not object",
			payload: `[
			  "v0.9.1"
			]`,
			wantAnyErr: true,
		},
		{
			name:    "schema-invalid empty root object",
			payload: `{}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid missing version",
			payload: `{
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid missing action or error",
			payload: `{
			  "version": "v0.9.1",
			  "metadata": {}
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid extra root property",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  },
			  "traceId": "tr_123"
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid action and error together",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  },
			  "error": {
			    "code": "RENDER_FAILED",
			    "surfaceId": "main",
			    "message": "renderer failed"
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid unknown version",
			payload: `{
			  "version": "v1.0",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid action is null",
			payload: `{
			  "version": "v0.9.1",
			  "action": null
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid missing action context",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z"
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid non-string surface id",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "save",
			    "surfaceId": false,
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid non-string source component id",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": 42,
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid non-object action context",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": []
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid non-string action name",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": 42,
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "2026-09-04T11:20:00Z",
			    "context": {}
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid timestamp format",
			payload: `{
			  "version": "v0.9.1",
			  "action": {
			    "name": "save",
			    "surfaceId": "main",
			    "sourceComponentId": "save-button",
			    "timestamp": "not-a-date-time",
			    "context": {}
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid error is array",
			payload: `{
			  "version": "v0.9.1",
			  "error": []
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid validation error missing path",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "VALIDATION_FAILED",
			    "surfaceId": "main",
			    "message": "invalid payload"
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid validation error path is not string",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "VALIDATION_FAILED",
			    "surfaceId": "main",
			    "path": 42,
			    "message": "invalid payload"
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid validation error message is not string",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "VALIDATION_FAILED",
			    "surfaceId": "main",
			    "path": "/components/0/text",
			    "message": false
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid validation error with extra field",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "VALIDATION_FAILED",
			    "surfaceId": "main",
			    "path": "/components/0/text",
			    "message": "invalid payload",
			    "renderer": "ios"
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid generic error missing message",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "RENDER_FAILED",
			    "surfaceId": "main"
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid generic error non-string surface id",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "RENDER_FAILED",
			    "surfaceId": 42,
			    "message": "renderer failed"
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
		{
			name: "schema-invalid generic error non-string message",
			payload: `{
			  "version": "v0.9.1",
			  "error": {
			    "code": "RENDER_FAILED",
			    "surfaceId": "main",
			    "message": false
			  }
			}`,
			wantErr: a2ui.ErrInvalidMessage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decoder.Decode([]byte(tt.payload))
			if tt.wantAnyErr {
				if err == nil {
					t.Fatal("Decode() error = nil, want error")
				}
				return
			}
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("Decode() error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Decode() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDecoderRejectsMissingRequiredSchemaFields(t *testing.T) {
	decoder := a2ui.NewDecoder[a2ui.Extensions](
		a2ui.WithAcceptedVersions(a2ui.Version091, a2ui.Version09),
	)

	for _, field := range []string{"name", "surfaceId", "sourceComponentId", "timestamp", "context"} {
		t.Run("action missing "+field, func(t *testing.T) {
			payload := validActionMessage()
			delete(payload["action"].(map[string]any), field)

			_, err := decoder.Decode(mustJSON(t, payload))
			if !errors.Is(err, a2ui.ErrInvalidMessage) {
				t.Fatalf("Decode() error = %v, want ErrInvalidMessage", err)
			}
		})
	}

	for _, field := range []string{"code", "surfaceId", "message"} {
		t.Run("generic error missing "+field, func(t *testing.T) {
			payload := validGenericErrorMessage()
			delete(payload["error"].(map[string]any), field)

			_, err := decoder.Decode(mustJSON(t, payload))
			if !errors.Is(err, a2ui.ErrInvalidMessage) {
				t.Fatalf("Decode() error = %v, want ErrInvalidMessage", err)
			}
		})
	}

	for _, field := range []string{"code", "surfaceId", "message", "path"} {
		t.Run("validation error missing "+field, func(t *testing.T) {
			payload := validValidationErrorMessage()
			delete(payload["error"].(map[string]any), field)

			_, err := decoder.Decode(mustJSON(t, payload))
			if !errors.Is(err, a2ui.ErrInvalidMessage) {
				t.Fatalf("Decode() error = %v, want ErrInvalidMessage", err)
			}
		})
	}
}

func TestValidateFunctionsUseBundledSchemas(t *testing.T) {
	if err := a2ui.CompileSchemas(); err != nil {
		t.Fatalf("CompileSchemas() error = %v", err)
	}

	action := mustJSON(t, validActionMessage())
	if err := a2ui.ValidateClientMessage(action); err != nil {
		t.Fatalf("ValidateClientMessage() error = %v", err)
	}

	if err := a2ui.ValidateClientList(mustJSON(t, []json.RawMessage{action})); err != nil {
		t.Fatalf("ValidateClientList() error = %v", err)
	}

	if err := a2ui.ValidateClientWrapper(mustJSON(t, map[string]any{
		"messages": []json.RawMessage{action},
	})); err != nil {
		t.Fatalf("ValidateClientWrapper() error = %v", err)
	}

	if err := a2ui.ValidateClientDataModel([]byte(`{
	  "version": "v0.9.1",
	  "surfaces": {
	    "checkout": {}
	  }
	}`)); err != nil {
		t.Fatalf("ValidateClientDataModel() error = %v", err)
	}

	err := a2ui.ValidateClientDataModel([]byte(`{
	  "version": "v0.9.1",
	  "surfaces": {
	    "checkout": []
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("ValidateClientDataModel() error = %v, want ErrInvalidMessage", err)
	}

	if err := a2ui.ValidateClientCapabilities([]byte(`{
	  "v0.9": {
	    "supportedCatalogIds": [
	      "https://a2ui.org/specification/v0_9/catalogs/basic/catalog.json"
	    ]
	  }
	}`)); err != nil {
		t.Fatalf("ValidateClientCapabilities() error = %v", err)
	}

	err = a2ui.ValidateClientCapabilities([]byte(`{
	  "v0.9": {}
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("ValidateClientCapabilities() error = %v, want ErrInvalidMessage", err)
	}

	if err := a2ui.ValidateServerCapabilities([]byte(`{
	  "v0.9": {
	    "supportedCatalogIds": [
	      "https://a2ui.org/specification/v0_9/catalogs/basic/catalog.json"
	    ],
	    "acceptsInlineCatalogs": true
	  }
	}`)); err != nil {
		t.Fatalf("ValidateServerCapabilities() error = %v", err)
	}

	err = a2ui.ValidateServerCapabilities([]byte(`{
	  "v0.9": {
	    "acceptsInlineCatalogs": "yes"
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("ValidateServerCapabilities() error = %v, want ErrInvalidMessage", err)
	}

	if err := a2ui.ValidateServerMessage([]byte(`{
	  "version": "v0.9.1",
	  "updateDataModel": {
	    "surfaceId": "checkout",
	    "path": "/orderId",
	    "value": "ord_123"
	  }
	}`)); err != nil {
		t.Fatalf("ValidateServerMessage() error = %v", err)
	}

	err = a2ui.ValidateServerMessage([]byte(`{
	  "version": "v0.9.1",
	  "deleteSurface": {
	    "surfaceId": "checkout",
	    "extra": true
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("ValidateServerMessage() error = %v, want ErrInvalidMessage", err)
	}

	if err := a2ui.ValidateServerList([]byte(`[
	  {
	    "version": "v0.9.1",
	    "deleteSurface": {
	      "surfaceId": "checkout"
	    }
	  }
	]`)); err != nil {
		t.Fatalf("ValidateServerList() error = %v", err)
	}

	if err := a2ui.ValidateServerWrapper([]byte(`{
	  "messages": [
	    {
	      "version": "v0.9.1",
	      "deleteSurface": {
	        "surfaceId": "checkout"
	      }
	    }
	  ]
	}`)); err != nil {
		t.Fatalf("ValidateServerWrapper() error = %v", err)
	}

	err = a2ui.ValidateServerWrapper([]byte(`{
	  "messages": {}
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("ValidateServerWrapper() error = %v, want ErrInvalidMessage", err)
	}
}

func schemaObject(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := parent[key].(map[string]any)
	if !ok {
		t.Fatalf("schema.%s is %T, want object", key, parent[key])
	}
	return value
}

func schemaObjectArray(t *testing.T, parent map[string]any, key string) []map[string]any {
	t.Helper()
	values, ok := parent[key].([]any)
	if !ok {
		t.Fatalf("schema.%s is %T, want array", key, parent[key])
	}

	out := make([]map[string]any, 0, len(values))
	for i, value := range values {
		object, ok := value.(map[string]any)
		if !ok {
			t.Fatalf("schema.%s[%d] is %T, want object", key, i, value)
		}
		out = append(out, object)
	}
	return out
}

func schemaObjectByStringField(t *testing.T, values []map[string]any, key, want string) map[string]any {
	t.Helper()
	for _, value := range values {
		if value[key] == want {
			return value
		}
	}
	t.Fatalf("schema object with %s=%q not found", key, want)
	return nil
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	out, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal JSON: %v", err)
	}
	return out
}

func validActionMessage() map[string]any {
	return map[string]any{
		"version": "v0.9.1",
		"action": map[string]any{
			"name":              "checkout.submit",
			"surfaceId":         "checkout",
			"sourceComponentId": "submit",
			"timestamp":         "2026-09-04T11:20:00Z",
			"context":           map[string]any{},
		},
	}
}

func validGenericErrorMessage() map[string]any {
	return map[string]any{
		"version": "v0.9.1",
		"error": map[string]any{
			"code":      "RENDER_FAILED",
			"surfaceId": "checkout",
			"message":   "renderer failed",
		},
	}
}

func validValidationErrorMessage() map[string]any {
	return map[string]any{
		"version": "v0.9.1",
		"error": map[string]any{
			"code":      "VALIDATION_FAILED",
			"surfaceId": "checkout",
			"path":      "/components/0/text",
			"message":   "text must be a string",
		},
	}
}

func schemaNumber(t *testing.T, parent map[string]any, key string) float64 {
	t.Helper()
	value, ok := parent[key].(float64)
	if !ok {
		t.Fatalf("schema.%s is %T, want number", key, parent[key])
	}
	return value
}

func schemaStringSet(parent map[string]any, key string) []string {
	values, _ := parent[key].([]any)
	out := make([]string, 0, len(values))
	for _, value := range values {
		s, ok := value.(string)
		if ok {
			out = append(out, s)
		}
	}
	return out
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]struct{}, len(a))
	for _, value := range a {
		seen[value] = struct{}{}
	}
	for _, value := range b {
		if _, ok := seen[value]; !ok {
			return false
		}
	}
	return true
}
