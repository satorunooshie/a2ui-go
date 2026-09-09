package a2ui_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/satorunooshie/a2ui-go"
)

const testCatalogID = a2ui.CatalogID("https://example.com/catalogs/test/v1/catalog.json")

func TestCatalogRegistryValidatesComponentsAndThemes(t *testing.T) {
	registry := a2ui.NewCatalogRegistry()
	id, err := registry.RegisterCatalog(testCatalogJSON())
	if err != nil {
		t.Fatal(err)
	}
	if id != testCatalogID {
		t.Fatalf("catalog id = %q, want %q", id, testCatalogID)
	}
	if !registry.HasCatalog(testCatalogID) {
		t.Fatal("HasCatalog() = false, want true")
	}

	if err := registry.ValidateComponent(testCatalogID, json.RawMessage(`{
	  "id": "select-button",
	  "component": "Button",
	  "action": {
	    "event": {
	      "name": "place.select",
	      "context": {
	        "placeId": {"path": "/selectedPlaceId"}
	      }
	    }
	  }
	}`)); err != nil {
		t.Fatalf("ValidateComponent() error = %v", err)
	}

	if err := registry.ValidateTheme(testCatalogID, json.RawMessage(`{
	  "primaryColor": "#334455"
	}`)); err != nil {
		t.Fatalf("ValidateTheme() error = %v", err)
	}

	err = registry.ValidateComponent(testCatalogID, json.RawMessage(`{
	  "id": "select-button",
	  "component": "Button",
	  "unknown": true,
	  "action": {
	    "event": {
	      "name": "place.select"
	    }
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidComponent) {
		t.Fatalf("ValidateComponent() error = %v, want ErrInvalidComponent", err)
	}

	err = registry.ValidateTheme(testCatalogID, json.RawMessage(`{
	  "primaryColor": 42
	}`))
	if !errors.Is(err, a2ui.ErrInvalidTheme) {
		t.Fatalf("ValidateTheme() error = %v, want ErrInvalidTheme", err)
	}
}

func TestCatalogRegistryRejectsInvalidCatalog(t *testing.T) {
	registry := a2ui.NewCatalogRegistry()

	_, err := registry.RegisterCatalog([]byte(`{
	  "components": {}
	}`))
	if !errors.Is(err, a2ui.ErrInvalidCatalog) {
		t.Fatalf("RegisterCatalog() error = %v, want ErrInvalidCatalog", err)
	}
}

func TestCatalogRegistryRegistersMinimalCatalog(t *testing.T) {
	const catalogID = a2ui.CatalogID("https://example.com/catalogs/minimal/v1/catalog.json")

	registry := a2ui.NewCatalogRegistry()
	id, err := registry.RegisterCatalog([]byte(`{
	  "catalogId": "https://example.com/catalogs/minimal/v1/catalog.json",
	  "components": {
	    "Banner": {
	      "type": "object",
	      "properties": {
	        "message": {"type": "string"}
	      },
	      "required": ["message"]
	    }
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if id != catalogID {
		t.Fatalf("catalog id = %q, want %q", id, catalogID)
	}

	if err := registry.ValidateComponent(catalogID, json.RawMessage(`{
	  "id": "root",
	  "component": "Banner",
	  "message": "hello"
	}`)); err != nil {
		t.Fatalf("ValidateComponent() error = %v", err)
	}
	if err := registry.ValidateTheme(catalogID, json.RawMessage(`{}`)); err != nil {
		t.Fatalf("ValidateTheme() error = %v", err)
	}
}

func TestCatalogRegistryWrapsThemePropertyMap(t *testing.T) {
	const catalogID = a2ui.CatalogID("https://example.com/catalogs/theme-map/v1/catalog.json")

	registry := a2ui.NewCatalogRegistry()
	_, err := registry.RegisterCatalog([]byte(`{
	  "catalogId": "https://example.com/catalogs/theme-map/v1/catalog.json",
	  "theme": {
	    "primaryColor": {
	      "type": "string",
	      "pattern": "^#[0-9A-Fa-f]{6}$"
	    }
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := registry.ValidateTheme(catalogID, json.RawMessage(`{
	  "primaryColor": "#334455"
	}`)); err != nil {
		t.Fatalf("ValidateTheme() error = %v", err)
	}

	err = registry.ValidateTheme(catalogID, json.RawMessage(`{
	  "primaryColor": "blue"
	}`))
	if !errors.Is(err, a2ui.ErrInvalidTheme) {
		t.Fatalf("ValidateTheme() error = %v, want ErrInvalidTheme", err)
	}
}

func TestCatalogRegistryRegistersInlineFunctionDefinitions(t *testing.T) {
	const catalogID = a2ui.CatalogID("https://example.com/catalogs/inline-functions/v1/catalog.json")

	registry := a2ui.NewCatalogRegistry()
	_, err := registry.RegisterCatalog([]byte(`{
	  "catalogId": "https://example.com/catalogs/inline-functions/v1/catalog.json",
	  "components": {
	    "Text": {
	      "type": "object",
	      "properties": {
	        "id": {
	          "$ref": "https://a2ui.org/specification/v0_9/common_types.json#/$defs/ComponentId"
	        },
	        "component": {
	          "const": "Text"
	        },
	        "text": {
	          "$ref": "https://a2ui.org/specification/v0_9/common_types.json#/$defs/DynamicString"
	        }
	      },
	      "required": ["id", "component", "text"],
	      "additionalProperties": false
	    }
	  },
	  "functions": [
	    {
	      "name": "formatName",
	      "parameters": {
	        "type": "object",
	        "properties": {
	          "value": {"type": "string"}
	        },
	        "required": ["value"],
	        "additionalProperties": false
	      },
	      "returnType": "string"
	    },
	    {
	      "name": "currentUserName",
	      "parameters": {
	        "type": "object",
	        "additionalProperties": false
	      },
	      "returnType": "string"
	    }
	  ]
	}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := registry.ValidateComponent(catalogID, json.RawMessage(`{
	  "id": "root",
	  "component": "Text",
	  "text": {
	    "call": "formatName",
	    "args": {
	      "value": "Ada Lovelace"
	    },
	    "returnType": "string"
	  }
	}`)); err != nil {
		t.Fatalf("ValidateComponent() error = %v", err)
	}

	err = registry.ValidateComponent(catalogID, json.RawMessage(`{
	  "id": "root",
	  "component": "Text",
	  "text": {
	    "call": "formatName",
	    "args": {
	      "value": 42
	    },
	    "returnType": "string"
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidComponent) {
		t.Fatalf("ValidateComponent() error = %v, want ErrInvalidComponent", err)
	}

	if err := registry.ValidateComponent(catalogID, json.RawMessage(`{
	  "id": "root",
	  "component": "Text",
	  "text": {
	    "call": "currentUserName",
	    "returnType": "string"
	  }
	}`)); err != nil {
		t.Fatalf("ValidateComponent() error = %v", err)
	}
}

func TestCatalogRegistryRejectsInvalidInlineFunctionDefinitions(t *testing.T) {
	tests := []struct {
		name      string
		functions string
	}{
		{
			name: "non object",
			functions: `[
			  "formatName"
			]`,
		},
		{
			name: "extra field",
			functions: `[
			  {
			    "name": "formatName",
			    "parameters": {"type": "object"},
			    "returnType": "string",
			    "unknown": true
			  }
			]`,
		},
		{
			name: "non schema parameters",
			functions: `[
			  {
			    "name": "formatName",
			    "parameters": true,
			    "returnType": "string"
			  }
			]`,
		},
		{
			name: "invalid return type",
			functions: `[
			  {
			    "name": "formatName",
			    "parameters": {"type": "object"},
			    "returnType": "date"
			  }
			]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := a2ui.NewCatalogRegistry()
			_, err := registry.RegisterCatalog([]byte(`{
			  "catalogId": "https://example.com/catalogs/invalid-inline-functions/v1/catalog.json",
			  "functions": ` + tt.functions + `
			}`))
			if !errors.Is(err, a2ui.ErrInvalidCatalog) {
				t.Fatalf("RegisterCatalog() error = %v, want ErrInvalidCatalog", err)
			}
		})
	}
}

func TestCatalogRegistryZeroValueCanRegister(t *testing.T) {
	var registry a2ui.CatalogRegistry
	if _, err := registry.RegisterCatalog(testCatalogJSON()); err != nil {
		t.Fatal(err)
	}
	if !registry.HasCatalog(testCatalogID) {
		t.Fatal("HasCatalog() = false, want true")
	}
}

func TestCatalogRegistryValidatesOutboundCreateSurface(t *testing.T) {
	registry := newTestCatalogRegistry(t)

	err := registry.ValidateOutbound(testCatalogID, json.RawMessage(`{
	  "version": "v0.9.1",
	  "createSurface": {
	    "surfaceId": "recommendations",
	    "catalogId": "https://example.com/catalogs/test/v1/catalog.json",
	    "theme": {
	      "primaryColor": "#334455"
	    },
	    "sendDataModel": true
	  }
	}`))
	if err != nil {
		t.Fatalf("ValidateOutbound() error = %v", err)
	}

	err = registry.ValidateOutbound(testCatalogID, json.RawMessage(`{
	  "version": "v0.9.1",
	  "createSurface": {
	    "surfaceId": "recommendations",
	    "catalogId": "https://example.com/catalogs/other/v1/catalog.json"
	  }
	}`))
	if !errors.Is(err, a2ui.ErrUnknownCatalog) {
		t.Fatalf("ValidateOutbound() error = %v, want ErrUnknownCatalog", err)
	}

	err = registry.ValidateOutbound(testCatalogID, json.RawMessage(`{
	  "version": "v0.9.1",
	  "createSurface": {
	    "surfaceId": "recommendations",
	    "catalogId": "https://example.com/catalogs/test/v1/catalog.json",
	    "theme": {
	      "primaryColor": 42
	    }
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidTheme) {
		t.Fatalf("ValidateOutbound() error = %v, want ErrInvalidTheme", err)
	}
}

func TestCatalogRegistryValidatesOutboundUpdateComponents(t *testing.T) {
	registry := newTestCatalogRegistry(t)

	err := registry.ValidateOutbound(testCatalogID, json.RawMessage(`{
	  "version": "v0.9.1",
	  "updateComponents": {
	    "surfaceId": "recommendations",
	    "components": [
	      {
	        "id": "select-button",
	        "component": "Button",
	        "action": {
	          "event": {
	            "name": "place.select",
	            "context": {
	              "placeId": {"path": "/selectedPlaceId"}
	            }
	          }
	        }
	      }
	    ]
	  }
	}`))
	if err != nil {
		t.Fatalf("ValidateOutbound() error = %v", err)
	}

	err = registry.ValidateOutbound(testCatalogID, json.RawMessage(`{
	  "version": "v0.9.1",
	  "updateComponents": {
	    "surfaceId": "recommendations",
	    "components": [
	      {
	        "id": "select-button",
	        "component": "Button",
	        "unknown": true,
	        "action": {
	          "event": {
	            "name": "place.select"
	          }
	        }
	      }
	    ]
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidComponent) {
		t.Fatalf("ValidateOutbound() error = %v, want ErrInvalidComponent", err)
	}
	var catalogErr *a2ui.CatalogValidationError
	if !errors.As(err, &catalogErr) {
		t.Fatalf("ValidateOutbound() error = %T, want CatalogValidationError", err)
	}
	if catalogErr.Path == "/" {
		t.Fatalf("CatalogValidationError.Path = %q, want component path prefix", catalogErr.Path)
	}
}

func TestCatalogRegistryValidatesOutboundDataModelAndDeleteSurface(t *testing.T) {
	registry := newTestCatalogRegistry(t)

	for _, payload := range []string{
		`{
		  "version": "v0.9.1",
		  "updateDataModel": {
		    "surfaceId": "recommendations",
		    "path": "/selectedPlaceId",
		    "value": "ippudo-ginza"
		  }
		}`,
		`{
		  "version": "v0.9.1",
		  "deleteSurface": {
		    "surfaceId": "recommendations"
		  }
		}`,
	} {
		if err := registry.ValidateOutbound(testCatalogID, json.RawMessage(payload)); err != nil {
			t.Fatalf("ValidateOutbound() error = %v", err)
		}
	}
}

func TestCatalogRegistryRejectsSchemaInvalidOutbound(t *testing.T) {
	registry := newTestCatalogRegistry(t)

	err := registry.ValidateOutbound(testCatalogID, json.RawMessage(`{
	  "version": "v0.9.1",
	  "updateComponents": {
	    "surfaceId": "recommendations",
	    "components": []
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("ValidateOutbound() error = %v, want ErrInvalidMessage", err)
	}
}

func TestInboundValidatorValidatesActionAgainstSurfaceSnapshot(t *testing.T) {
	validator := newTestInboundValidator(t)

	action := a2ui.InboundAction{
		Name:              "place.select",
		SurfaceID:         "recommendations",
		SourceComponentID: "select-button",
		Context:           json.RawMessage(`{"placeId":"ippudo-ginza"}`),
	}
	if err := validator.ValidateAction(testSurfaceSnapshot(), action); err != nil {
		t.Fatalf("ValidateAction() error = %v", err)
	}
}

func TestInboundValidatorRejectsMismatchedSurfaceSnapshot(t *testing.T) {
	validator := newTestInboundValidator(t)
	snapshot := testSurfaceSnapshot()
	snapshot.SurfaceID = "other-surface"

	err := validator.ValidateAction(snapshot, validInboundAction())
	if !errors.Is(err, a2ui.ErrInvalidAction) {
		t.Fatalf("ValidateAction() error = %v, want ErrInvalidAction", err)
	}
}

func TestInboundValidatorRejectsUnregisteredCatalog(t *testing.T) {
	validator, err := a2ui.NewInboundValidator(a2ui.NewCatalogRegistry())
	if err != nil {
		t.Fatal(err)
	}

	err = validator.ValidateAction(testSurfaceSnapshot(), validInboundAction())
	if !errors.Is(err, a2ui.ErrUnknownCatalog) {
		t.Fatalf("ValidateAction() error = %v, want ErrUnknownCatalog", err)
	}
}

func TestInboundValidatorRejectsUnknownComponent(t *testing.T) {
	validator := newTestInboundValidator(t)

	action := validInboundAction()
	action.SourceComponentID = "missing-button"
	err := validator.ValidateAction(testSurfaceSnapshot(), action)
	if !errors.Is(err, a2ui.ErrInvalidAction) {
		t.Fatalf("ValidateAction() error = %v, want ErrInvalidAction", err)
	}
}

func TestInboundValidatorRejectsMismatchedActionName(t *testing.T) {
	validator := newTestInboundValidator(t)

	action := validInboundAction()
	action.Name = "place.delete"
	err := validator.ValidateAction(testSurfaceSnapshot(), action)
	if !errors.Is(err, a2ui.ErrInvalidAction) {
		t.Fatalf("ValidateAction() error = %v, want ErrInvalidAction", err)
	}
}

func TestInboundValidatorRejectsContextKeyMismatch(t *testing.T) {
	validator := newTestInboundValidator(t)

	tests := []struct {
		name    string
		context json.RawMessage
	}{
		{name: "missing key", context: json.RawMessage(`{}`)},
		{name: "extra key", context: json.RawMessage(`{"placeId":"ippudo-ginza","extra":true}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action := validInboundAction()
			action.Context = tt.context

			err := validator.ValidateAction(testSurfaceSnapshot(), action)
			if !errors.Is(err, a2ui.ErrInvalidAction) {
				t.Fatalf("ValidateAction() error = %v, want ErrInvalidAction", err)
			}
		})
	}
}

func TestInboundValidatorRejectsMissingRequiredDependencies(t *testing.T) {
	var validator a2ui.InboundValidator
	err := validator.ValidateAction(testSurfaceSnapshot(), validInboundAction())
	if !errors.Is(err, a2ui.ErrInvalidRegistration) {
		t.Fatalf("ValidateAction() error = %v, want ErrInvalidRegistration", err)
	}
}

func newTestCatalogRegistry(t *testing.T) *a2ui.CatalogRegistry {
	t.Helper()
	registry := a2ui.NewCatalogRegistry()
	if _, err := registry.RegisterCatalog(testCatalogJSON()); err != nil {
		t.Fatal(err)
	}
	return registry
}

func newTestInboundValidator(t *testing.T) *a2ui.InboundValidator {
	t.Helper()
	registry := newTestCatalogRegistry(t)
	validator, err := a2ui.NewInboundValidator(registry)
	if err != nil {
		t.Fatal(err)
	}
	return validator
}

func validInboundAction() a2ui.InboundAction {
	return a2ui.InboundAction{
		Name:              "place.select",
		SurfaceID:         "recommendations",
		SourceComponentID: "select-button",
		Context:           json.RawMessage(`{"placeId":"ippudo-ginza"}`),
	}
}

func testSurfaceSnapshot() a2ui.SurfaceSnapshot {
	return a2ui.SurfaceSnapshot{
		SurfaceID: "recommendations",
		CatalogID: testCatalogID,
		Components: []json.RawMessage{
			json.RawMessage(`{
			  "id": "select-button",
			  "component": "Button",
			  "action": {
			    "event": {
			      "name": "place.select",
			      "context": {
			        "placeId": {"path": "/selectedPlaceId"}
			      }
			    }
			  }
			}`),
		},
	}
}

func testCatalogJSON() []byte {
	return []byte(`{
	  "$schema": "https://json-schema.org/draft/2020-12/schema",
	  "$id": "https://example.com/catalogs/test/v1/catalog.json",
	  "catalogId": "https://example.com/catalogs/test/v1/catalog.json",
	  "components": {
	    "Button": {
	      "type": "object",
	      "properties": {
	        "id": {
	          "$ref": "https://a2ui.org/specification/v0_9/common_types.json#/$defs/ComponentId"
	        },
	        "component": {
	          "const": "Button"
	        },
	        "action": {
	          "type": "object",
	          "properties": {
	            "event": {
	              "type": "object",
	              "properties": {
	                "name": {"type": "string"},
	                "context": {
	                  "type": "object",
	                  "additionalProperties": {
	                    "$ref": "https://a2ui.org/specification/v0_9/common_types.json#/$defs/DynamicValue"
	                  }
	                }
	              },
	              "required": ["name"],
	              "additionalProperties": false
	            }
	          },
	          "required": ["event"],
	          "additionalProperties": false
	        }
	      },
	      "required": ["id", "component", "action"],
	      "additionalProperties": false
	    }
	  },
	  "$defs": {
	    "anyComponent": {
	      "oneOf": [
	        {"$ref": "#/components/Button"}
	      ]
	    },
	    "theme": {
	      "type": "object",
	      "properties": {
	        "primaryColor": {"type": "string"}
	      },
	      "additionalProperties": false
	    }
	  }
	}`)
}
