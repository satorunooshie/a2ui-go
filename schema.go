package a2ui

import (
	"bytes"
	_ "embed"
	"fmt"
	"sync"

	"github.com/satorunooshie/a2ui-go/internal/jsonschema"
)

const (
	// The v0.9.1 schema documents keep v0_9 $id values for compatibility.
	// Register resources under those canonical IDs so relative $ref values
	// resolve exactly as the official documents declare.
	clientCapabilitiesSchemaURL        = "https://a2ui.org/specification/v0_9/client_capabilities.json"
	clientToServerSchemaURL            = "https://a2ui.org/specification/v0_9/client_to_server.json"
	clientToServerListSchemaURL        = "https://a2ui.org/specification/v0_9/client_to_server_list.json"
	clientToServerListWrapperSchemaURL = "https://a2ui.org/specification/v0_9/client_to_server_list_wrapper.json"
	clientDataModelSchemaURL           = "https://a2ui.org/specification/v0_9/client_data_model.json"
	serverCapabilitiesSchemaURL        = "https://a2ui.org/specification/v0_9/server_capabilities.json"
	serverToClientSchemaURL            = "https://a2ui.org/specification/v0_9/server_to_client.json"
	serverToClientListSchemaURL        = "https://a2ui.org/specification/v0_9/server_to_client_list.json"
	serverToClientListWrapperSchemaURL = "https://a2ui.org/specification/v0_9/server_to_client_list_wrapper.json"
)

//go:embed internal/schema/client_capabilities.json
var clientCapabilitiesSchemaJSON []byte

//go:embed internal/schema/client_to_server.json
var clientToServerSchemaJSON []byte

//go:embed internal/schema/client_to_server_list.json
var clientToServerListSchemaJSON []byte

//go:embed internal/schema/client_to_server_list_wrapper.json
var clientToServerListWrapperSchemaJSON []byte

//go:embed internal/schema/client_data_model.json
var clientDataModelSchemaJSON []byte

//go:embed internal/schema/server_capabilities.json
var serverCapabilitiesSchemaJSON []byte

//go:embed internal/schema/server_to_client.json
var serverToClientSchemaJSON []byte

//go:embed internal/schema/server_to_client_list.json
var serverToClientListSchemaJSON []byte

//go:embed internal/schema/server_to_client_list_wrapper.json
var serverToClientListWrapperSchemaJSON []byte

type protocolSchemas struct {
	clientCapabilities        *jsonschema.Schema
	clientToServer            *jsonschema.Schema
	clientToServerList        *jsonschema.Schema
	clientToServerListWrapper *jsonschema.Schema
	clientDataModel           *jsonschema.Schema
	serverCapabilities        *jsonschema.Schema
	serverToClient            *jsonschema.Schema
	serverToClientList        *jsonschema.Schema
	serverToClientListWrapper *jsonschema.Schema
}

var compiledProtocolSchemas = sync.OnceValues(compileProtocolSchemas)

// CompileSchemas checks that all bundled A2UI JSON Schemas are ready to use.
//
// Calling CompileSchemas during service startup makes schema setup failures
// visible before the first payload is decoded or validated.
func CompileSchemas() error {
	_, err := compiledProtocolSchemas()
	return err
}

// ValidateClientMessage validates payload against the bundled A2UI
// client_to_server.json schema.
//
// Use Decode when the application also needs a Message, Action, or ClientError.
// Use ValidateClientMessage directly at boundaries that only need a conformance
// check.
func ValidateClientMessage(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.clientToServer
	})
}

// ValidateClientList validates payload against the bundled A2UI
// client_to_server_list.json schema.
//
// Use DecodeList when the application also needs decoded Message values.
func ValidateClientList(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.clientToServerList
	})
}

// ValidateClientWrapper validates payload against the bundled A2UI
// client_to_server_list_wrapper.json schema.
//
// Use DecodeWrapper when the application also needs decoded Message values.
func ValidateClientWrapper(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.clientToServerListWrapper
	})
}

// ValidateClientDataModel validates payload against the bundled A2UI
// client_data_model.json schema.
//
// Use DecodeClientDataModel when the application also needs to read surface data
// model JSON.
func ValidateClientDataModel(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.clientDataModel
	})
}

// ValidateClientCapabilities validates payload against the bundled A2UI
// client_capabilities.json schema.
//
// Client capabilities are metadata describing what a renderer can accept. They
// are usually validated during connection setup or catalog negotiation.
func ValidateClientCapabilities(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.clientCapabilities
	})
}

// ValidateServerCapabilities validates payload against the bundled A2UI
// server_capabilities.json schema.
//
// Server capabilities are metadata describing what a server can emit. They are
// usually validated when advertising or accepting transport-level capabilities.
func ValidateServerCapabilities(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.serverCapabilities
	})
}

// ValidateServerMessage validates payload against the bundled A2UI
// server_to_client.json schema.
//
// This checks the transport-independent server-to-client message shape.
// Catalog-specific theme and component constraints require a registered catalog.
// Use CatalogRegistry.ValidateOutbound when those constraints should also be
// checked.
func ValidateServerMessage(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.serverToClient
	})
}

// ValidateServerList validates payload against the bundled A2UI
// server_to_client_list.json schema.
//
// This checks only the list container and each message's base shape.
// Catalog-specific theme and component constraints are still per-message
// concerns. Use CatalogRegistry.ValidateOutbound with the catalog selected for
// each surface when those constraints should also be checked.
func ValidateServerList(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.serverToClientList
	})
}

// ValidateServerWrapper validates payload against the bundled A2UI
// server_to_client_list_wrapper.json schema.
//
// This checks only the wrapper container and each message's base shape.
// Catalog-specific theme and component constraints are still per-message
// concerns. Use CatalogRegistry.ValidateOutbound with the catalog selected for
// each surface when those constraints should also be checked.
func ValidateServerWrapper(payload []byte) error {
	return validateProtocolJSON(payload, func(s *protocolSchemas) *jsonschema.Schema {
		return s.serverToClientListWrapper
	})
}

func validateProtocolJSON(payload []byte, pick func(*protocolSchemas) *jsonschema.Schema) error {
	inst, err := unmarshalProtocolJSON(payload)
	if err != nil {
		return err
	}
	return validateProtocolValue(inst, pick)
}

func validateProtocolValue(inst any, pick func(*protocolSchemas) *jsonschema.Schema) error {
	schemas, err := compiledProtocolSchemas()
	if err != nil {
		return &DecodeError{Stage: "compile schema", Err: err}
	}
	if err := pick(schemas).Validate(inst); err != nil {
		issue := jsonschema.FirstIssue(err)
		return invalid(issue.Path, issue.Message)
	}
	return nil
}

func unmarshalProtocolJSON(payload []byte) (any, error) {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(payload))
	if err != nil {
		return nil, &DecodeError{Stage: "parse JSON", Err: err}
	}
	return inst, nil
}

func compileProtocolSchemas() (*protocolSchemas, error) {
	clientCapabilities, err := unmarshalSchemaDocument("client_capabilities.json", clientCapabilitiesSchemaJSON)
	if err != nil {
		return nil, err
	}
	clientToServer, err := unmarshalSchemaDocument("client_to_server.json", clientToServerSchemaJSON)
	if err != nil {
		return nil, err
	}
	clientToServerList, err := unmarshalSchemaDocument("client_to_server_list.json", clientToServerListSchemaJSON)
	if err != nil {
		return nil, err
	}
	clientToServerListWrapper, err := unmarshalSchemaDocument("client_to_server_list_wrapper.json", clientToServerListWrapperSchemaJSON)
	if err != nil {
		return nil, err
	}
	clientDataModel, err := unmarshalSchemaDocument("client_data_model.json", clientDataModelSchemaJSON)
	if err != nil {
		return nil, err
	}
	serverCapabilities, err := unmarshalSchemaDocument("server_capabilities.json", serverCapabilitiesSchemaJSON)
	if err != nil {
		return nil, err
	}
	serverToClient, err := unmarshalSchemaDocument("server_to_client.json", serverToClientSchemaJSON)
	if err != nil {
		return nil, err
	}
	serverToClientList, err := unmarshalSchemaDocument("server_to_client_list.json", serverToClientListSchemaJSON)
	if err != nil {
		return nil, err
	}
	serverToClientListWrapper, err := unmarshalSchemaDocument("server_to_client_list_wrapper.json", serverToClientListWrapperSchemaJSON)
	if err != nil {
		return nil, err
	}

	compiled, err := jsonschema.CompileAll([]jsonschema.Resource{
		{URL: clientCapabilitiesSchemaURL, Document: clientCapabilities},
		{URL: clientToServerSchemaURL, Document: clientToServer},
		{URL: clientToServerListSchemaURL, Document: clientToServerList},
		{URL: clientToServerListWrapperSchemaURL, Document: clientToServerListWrapper},
		{URL: clientDataModelSchemaURL, Document: clientDataModel},
		{URL: serverCapabilitiesSchemaURL, Document: serverCapabilities},
		{URL: serverToClientSchemaURL, Document: serverToClient},
		{URL: serverToClientListSchemaURL, Document: serverToClientList},
		{URL: serverToClientListWrapperSchemaURL, Document: serverToClientListWrapper},
		{URL: catalogAliasURL, Document: permissiveCatalogSchema()},
	}, []string{
		clientCapabilitiesSchemaURL,
		clientToServerSchemaURL,
		clientToServerListSchemaURL,
		clientToServerListWrapperSchemaURL,
		clientDataModelSchemaURL,
		serverCapabilitiesSchemaURL,
		serverToClientSchemaURL,
		serverToClientListSchemaURL,
		serverToClientListWrapperSchemaURL,
	})
	if err != nil {
		return nil, fmt.Errorf("a2ui: compile bundled schemas: %w", err)
	}

	return &protocolSchemas{
		clientCapabilities:        compiled[clientCapabilitiesSchemaURL],
		clientToServer:            compiled[clientToServerSchemaURL],
		clientToServerList:        compiled[clientToServerListSchemaURL],
		clientToServerListWrapper: compiled[clientToServerListWrapperSchemaURL],
		clientDataModel:           compiled[clientDataModelSchemaURL],
		serverCapabilities:        compiled[serverCapabilitiesSchemaURL],
		serverToClient:            compiled[serverToClientSchemaURL],
		serverToClientList:        compiled[serverToClientListSchemaURL],
		serverToClientListWrapper: compiled[serverToClientListWrapperSchemaURL],
	}, nil
}

func unmarshalSchemaDocument(name string, raw []byte) (any, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("a2ui: parse bundled schema %s: %w", name, err)
	}
	return doc, nil
}

func permissiveCatalogSchema() any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"$id":     catalogAliasURL,
		"$defs": map[string]any{
			"anyComponent": true,
			"theme": map[string]any{
				"type": "object",
			},
		},
	}
}
