package a2ui

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ClientDataModel models the A2UI client data model metadata.
//
// A2UI carries this outside the action envelope through transport metadata.
// Transport adapters can decode their metadata field into this type and attach
// it to context.Context or pass it alongside application commands.
type ClientDataModel struct {
	// Version is the A2UI client data model metadata version.
	Version Version `json:"version"`

	// Surfaces maps surface IDs to host-defined surface data model JSON.
	Surfaces map[SurfaceID]json.RawMessage `json:"surfaces"`
}

// DecodeClientDataModel decodes A2UI client data model metadata.
//
// The payload must match client_data_model.json: exactly version and surfaces
// properties, v0.9-family version, and object-valued surface data models.
func DecodeClientDataModel(payload []byte) (ClientDataModel, error) {
	if err := ValidateClientDataModel(payload); err != nil {
		return ClientDataModel{}, err
	}

	var fields map[string]json.RawMessage
	if err := decodeObject(payload, &fields); err != nil {
		return ClientDataModel{}, &DecodeError{Stage: "parse JSON", Err: err}
	}

	if len(fields) != 2 {
		return ClientDataModel{}, invalid("/", "expected exactly 2 client data model properties")
	}

	rawVersion, ok := fields["version"]
	if !ok {
		return ClientDataModel{}, invalid("/version", "required property is missing")
	}
	var version Version
	if err := json.Unmarshal(rawVersion, &version); err != nil {
		return ClientDataModel{}, invalid("/version", "expected string")
	}
	if version != Version09 && version != Version091 {
		return ClientDataModel{}, invalid("/version", `expected "v0.9" or "v0.9.1"`)
	}

	rawSurfaces, ok := fields["surfaces"]
	if !ok {
		return ClientDataModel{}, invalid("/surfaces", "required property is missing")
	}
	var rawSurfaceMap map[string]json.RawMessage
	if err := decodeObject(rawSurfaces, &rawSurfaceMap); err != nil {
		return ClientDataModel{}, invalid("/surfaces", "expected object")
	}

	surfaces := make(map[SurfaceID]json.RawMessage, len(rawSurfaceMap))
	for id, rawSurface := range rawSurfaceMap {
		var surfaceObject map[string]json.RawMessage
		if err := decodeObject(rawSurface, &surfaceObject); err != nil {
			return ClientDataModel{}, invalid("/surfaces/"+jsonPointerToken(id), "expected object")
		}
		surfaces[SurfaceID(id)] = append(json.RawMessage(nil), rawSurface...)
	}

	return ClientDataModel{
		Version:  version,
		Surfaces: surfaces,
	}, nil
}

// DecodeSurface decodes the data model for id into dst.
func (m ClientDataModel) DecodeSurface(id SurfaceID, dst any) error {
	raw, ok := m.Surfaces[id]
	if !ok {
		return fmt.Errorf("a2ui: data model for surface %q not found", id)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("a2ui: decode surface %q data model: %w", id, err)
	}
	return nil
}

func jsonPointerToken(s string) string {
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(s)
}
