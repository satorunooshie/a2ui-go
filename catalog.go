package a2ui

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"github.com/satorunooshie/a2ui-go/internal/jsonschema"
)

const (
	commonTypesSchemaURL = "https://a2ui.org/specification/v0_9/common_types.json"
	catalogAliasURL      = "https://a2ui.org/specification/v0_9/catalog.json"
)

//go:embed internal/schema/common_types.json
var commonTypesSchemaJSON []byte

// CatalogID identifies an A2UI catalog agreed on by the server and renderer.
type CatalogID string

// CatalogRegistry stores registered A2UI catalogs for validation.
//
// Register catalogs during startup or catalog negotiation, then use the registry
// to validate outbound components, themes, and catalog-backed server-to-client
// messages. A registry does not decide which catalog belongs to a surface; the
// application passes that catalog ID when it asks for validation.
type CatalogRegistry struct {
	mu       sync.RWMutex
	catalogs map[CatalogID]*registeredCatalog
}

type registeredCatalog struct {
	id         CatalogID
	components map[string]*jsonschema.Schema
	theme      *jsonschema.Schema
}

// NewCatalogRegistry creates an empty catalog registry.
//
// The registry is safe to reuse across requests after catalogs are registered.
func NewCatalogRegistry() *CatalogRegistry {
	return &CatalogRegistry{catalogs: make(map[CatalogID]*registeredCatalog)}
}

// RegisterCatalog registers catalogJSON by its catalogId.
//
// The catalog document must contain a non-empty catalogId. Component schemas are
// read from "components" when present. Function schemas are read from a schema
// map or A2UI inline function definitions in "functions". Theme schemas are
// read from "$defs.theme" or the top-level "theme" schema; when neither exists,
// themes must be empty JSON objects.
func (r *CatalogRegistry) RegisterCatalog(catalogJSON []byte) (CatalogID, error) {
	if r == nil {
		return "", invalidCatalog("/", "nil CatalogRegistry")
	}

	catalog, err := compileCatalog(catalogJSON)
	if err != nil {
		return "", err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.catalogs == nil {
		r.catalogs = make(map[CatalogID]*registeredCatalog)
	}
	r.catalogs[catalog.id] = catalog
	return catalog.id, nil
}

// HasCatalog reports whether id has been registered.
func (r *CatalogRegistry) HasCatalog(id CatalogID) bool {
	if r == nil {
		return false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.catalogs[id]
	return ok
}

// ValidateComponent validates one flat A2UI component object against catalogID.
//
// Use this when building or accepting individual components outside a full
// server-to-client message. For complete outbound messages, prefer
// ValidateOutbound.
func (r *CatalogRegistry) ValidateComponent(catalogID CatalogID, raw []byte) error {
	catalog, err := r.lookupCatalog(catalogID)
	if err != nil {
		return err
	}

	inst, err := unmarshalCatalogJSON(raw)
	if err != nil {
		return invalidCatalogValue(ErrInvalidComponent, catalogID, "/", fmt.Sprintf("component is not valid JSON: %v", err))
	}
	obj, ok := inst.(map[string]any)
	if !ok {
		return invalidCatalogValue(ErrInvalidComponent, catalogID, "/", fmt.Sprintf("component must be a JSON object, got %T", inst))
	}
	componentType, ok := obj["component"].(string)
	if !ok {
		return invalidCatalogValue(ErrInvalidComponent, catalogID, "/component", `component must contain a string "component" field`)
	}
	schema, ok := catalog.components[componentType]
	if !ok {
		return invalidCatalogValue(ErrInvalidComponent, catalogID, "/component", fmt.Sprintf("component type %q is not in the catalog", componentType))
	}
	if err := schema.Validate(inst); err != nil {
		issue := jsonschema.FirstIssue(err)
		return invalidCatalogValue(ErrInvalidComponent, catalogID, issue.Path, issue.Message)
	}
	return nil
}

// ValidateTheme validates one theme object against catalogID.
//
// Use this when building or accepting a theme outside a full createSurface
// message. For complete outbound messages, prefer ValidateOutbound.
func (r *CatalogRegistry) ValidateTheme(catalogID CatalogID, raw []byte) error {
	catalog, err := r.lookupCatalog(catalogID)
	if err != nil {
		return err
	}

	inst, err := unmarshalCatalogJSON(raw)
	if err != nil {
		return invalidCatalogValue(ErrInvalidTheme, catalogID, "/", fmt.Sprintf("theme is not valid JSON: %v", err))
	}
	if _, ok := inst.(map[string]any); !ok {
		return invalidCatalogValue(ErrInvalidTheme, catalogID, "/", fmt.Sprintf("theme must be a JSON object, got %T", inst))
	}
	if err := catalog.theme.Validate(inst); err != nil {
		issue := jsonschema.FirstIssue(err)
		return invalidCatalogValue(ErrInvalidTheme, catalogID, issue.Path, issue.Message)
	}
	return nil
}

func (r *CatalogRegistry) lookupCatalog(id CatalogID) (*registeredCatalog, error) {
	if r == nil {
		return nil, invalidCatalogValue(ErrUnknownCatalog, id, "/", "nil CatalogRegistry")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	catalog, ok := r.catalogs[id]
	if !ok {
		return nil, invalidCatalogValue(ErrUnknownCatalog, id, "/", "catalog is not registered")
	}
	return catalog, nil
}

func compileCatalog(raw []byte) (*registeredCatalog, error) {
	doc, err := unmarshalCatalogJSON(raw)
	if err != nil {
		return nil, invalidCatalog("/", fmt.Sprintf("catalog is not valid JSON: %v", err))
	}
	root, ok := doc.(map[string]any)
	if !ok {
		return nil, invalidCatalog("/", fmt.Sprintf("catalog must be a JSON object, got %T", doc))
	}

	id, ok := root["catalogId"].(string)
	if !ok || id == "" {
		return nil, invalidCatalog("/catalogId", `catalog must contain a non-empty string "catalogId"`)
	}
	resourceURL := id
	if schemaID, ok := root["$id"].(string); ok && schemaID != "" {
		resourceURL = schemaID
	}

	components := map[string]any{}
	if rawComponents, ok := root["components"]; ok {
		var componentsOK bool
		components, componentsOK = rawComponents.(map[string]any)
		if !componentsOK {
			return nil, invalidCatalog("/components", "components must be a JSON object")
		}
	}

	functions, err := catalogFunctionSchemas(root["functions"])
	if err != nil {
		return nil, err
	}
	if functions != nil {
		root["functions"] = functions
	}

	defs, ok := root["$defs"].(map[string]any)
	if !ok {
		defs = map[string]any{}
		root["$defs"] = defs
	}
	if _, ok := defs["anyComponent"]; !ok {
		defs["anyComponent"] = catalogRefUnion("components", components)
	}
	if _, ok := defs["theme"]; !ok {
		if theme, ok := root["theme"]; ok {
			defs["theme"] = catalogThemeSchema(theme)
		} else {
			defs["theme"] = map[string]any{
				"type":                 "object",
				"additionalProperties": false,
			}
		}
	} else {
		defs["theme"] = catalogThemeSchema(defs["theme"])
	}
	if _, ok := defs["anyFunction"]; !ok {
		if len(functions) > 0 {
			defs["anyFunction"] = catalogRefUnion("functions", functions)
		} else {
			defs["anyFunction"] = map[string]any{
				"not": map[string]any{},
			}
		}
	}

	commonTypes, err := unmarshalSchemaDocument("common_types.json", commonTypesSchemaJSON)
	if err != nil {
		return nil, err
	}

	componentLocations := make(map[string]string, len(components))
	locations := make([]string, 0, len(components)+1)
	for typ := range components {
		loc := resourceURL + "#/components/" + jsonPointerToken(typ)
		componentLocations[typ] = loc
		locations = append(locations, loc)
	}
	locations = append(locations, resourceURL+"#/$defs/anyComponent")
	locations = append(locations, resourceURL+"#/$defs/theme")

	compiled, err := jsonschema.CompileAll([]jsonschema.Resource{
		{URL: commonTypesSchemaURL, Document: commonTypes},
		{URL: resourceURL, Document: doc},
		{URL: catalogAliasURL, Document: doc},
	}, locations)
	if err != nil {
		return nil, fmt.Errorf("%w: compile catalog %q: %w", ErrInvalidCatalog, id, err)
	}

	schemas := make(map[string]*jsonschema.Schema, len(components))
	for typ, loc := range componentLocations {
		schemas[typ] = compiled[loc]
	}
	return &registeredCatalog{
		id:         CatalogID(id),
		components: schemas,
		theme:      compiled[resourceURL+"#/$defs/theme"],
	}, nil
}

func catalogRefUnion(section string, schemas map[string]any) map[string]any {
	if len(schemas) == 0 {
		return map[string]any{"not": map[string]any{}}
	}

	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	sort.Strings(names)

	refs := make([]any, 0, len(names))
	for _, name := range names {
		refs = append(refs, map[string]any{
			"$ref": "#/" + section + "/" + jsonPointerToken(name),
		})
	}
	return map[string]any{"oneOf": refs}
}

func catalogFunctionSchemas(raw any) (map[string]any, error) {
	if raw == nil {
		return nil, nil
	}

	if schemas, ok := raw.(map[string]any); ok {
		return schemas, nil
	}

	definitions, ok := raw.([]any)
	if !ok {
		return nil, invalidCatalog("/functions", "functions must be a JSON object or array")
	}

	schemas := make(map[string]any, len(definitions))
	for i, rawDefinition := range definitions {
		definition, ok := rawDefinition.(map[string]any)
		if !ok {
			return nil, invalidCatalog(fmt.Sprintf("/functions/%d", i), "function definition must be a JSON object")
		}
		for key := range definition {
			switch key {
			case "name", "description", "parameters", "returnType":
			default:
				return nil, invalidCatalog(fmt.Sprintf("/functions/%d/%s", i, jsonPointerToken(key)), "function definition field is not allowed")
			}
		}

		name, ok := definition["name"].(string)
		if !ok || name == "" {
			return nil, invalidCatalog(fmt.Sprintf("/functions/%d/name", i), `function definition must contain a non-empty string "name"`)
		}
		if _, exists := schemas[name]; exists {
			return nil, invalidCatalog(fmt.Sprintf("/functions/%d/name", i), fmt.Sprintf("duplicate function %q", name))
		}

		parameters, ok := definition["parameters"]
		if !ok {
			return nil, invalidCatalog(fmt.Sprintf("/functions/%d/parameters", i), "function definition must contain parameters")
		}
		parametersObject, ok := parameters.(map[string]any)
		if !ok {
			return nil, invalidCatalog(fmt.Sprintf("/functions/%d/parameters", i), "function definition parameters must be a JSON Schema object")
		}
		returnType, ok := definition["returnType"].(string)
		if !ok || returnType == "" {
			return nil, invalidCatalog(fmt.Sprintf("/functions/%d/returnType", i), `function definition must contain a non-empty string "returnType"`)
		}
		if !isA2UIReturnType(returnType) {
			return nil, invalidCatalog(fmt.Sprintf("/functions/%d/returnType", i), fmt.Sprintf("unsupported function return type %q", returnType))
		}

		schemas[name] = inlineFunctionSchema(name, parametersObject, returnType)
	}
	return schemas, nil
}

func isA2UIReturnType(value string) bool {
	switch value {
	case "string", "number", "boolean", "array", "object", "any", "void":
		return true
	default:
		return false
	}
}

func inlineFunctionSchema(name string, parameters map[string]any, returnType string) map[string]any {
	required := []any{"call"}
	if functionParametersRequireArgs(parameters) {
		required = append(required, "args")
	}

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"call": map[string]any{
				"const": name,
			},
			"args": parameters,
			"returnType": map[string]any{
				"const": returnType,
			},
		},
		"required":             required,
		"additionalProperties": false,
	}
}

func functionParametersRequireArgs(parameters map[string]any) bool {
	if required, ok := parameters["required"].([]any); ok && len(required) > 0 {
		return true
	}

	switch minProperties := parameters["minProperties"].(type) {
	case float64:
		return minProperties > 0
	case int:
		return minProperties > 0
	default:
		return false
	}
}

func catalogThemeSchema(raw any) any {
	obj, ok := raw.(map[string]any)
	if !ok || looksLikeSchema(obj) {
		return raw
	}
	return map[string]any{
		"type":                 "object",
		"properties":           obj,
		"additionalProperties": false,
	}
}

func looksLikeSchema(obj map[string]any) bool {
	for _, key := range []string{
		"$ref",
		"type",
		"properties",
		"additionalProperties",
		"unevaluatedProperties",
		"required",
		"oneOf",
		"anyOf",
		"allOf",
		"not",
		"const",
		"enum",
	} {
		if _, ok := obj[key]; ok {
			return true
		}
	}
	return false
}

func unmarshalCatalogJSON(raw []byte) (any, error) {
	return jsonschema.UnmarshalJSON(bytes.NewReader(raw))
}

func invalidCatalog(path, message string) error {
	return &CatalogValidationError{
		Kind:    ErrInvalidCatalog,
		Path:    path,
		Message: message,
	}
}

func invalidCatalogValue(kind error, catalogID CatalogID, path, message string) error {
	return &CatalogValidationError{
		Kind:      kind,
		CatalogID: catalogID,
		Path:      path,
		Message:   message,
	}
}

func decodeRawObject(raw json.RawMessage) (map[string]json.RawMessage, error) {
	var out map[string]json.RawMessage
	if err := decodeObject(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}
