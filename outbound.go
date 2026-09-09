package a2ui

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ValidateOutbound validates one A2UI server-to-client message against the
// catalog selected for a surface.
//
// Pass the catalog ID chosen by the application for the target surface. For a
// createSurface message, that ID should match createSurface.catalogId. For later
// messages such as updateComponents, the application usually derives the ID from
// its surface state.
//
// ValidateOutbound checks the official server-to-client message shape and the
// catalog-specific fields that can be validated without owning surface state.
func (r *CatalogRegistry) ValidateOutbound(catalogID CatalogID, payload []byte) error {
	if err := ValidateServerMessage(payload); err != nil {
		return err
	}
	if _, err := r.lookupCatalog(catalogID); err != nil {
		return err
	}

	root, err := decodeRawObject(payload)
	if err != nil {
		return &DecodeError{Stage: "parse JSON", Err: err}
	}

	if raw, ok := root["createSurface"]; ok {
		return r.validateOutboundCreateSurface(catalogID, raw)
	}
	if raw, ok := root["updateComponents"]; ok {
		return r.validateOutboundUpdateComponents(catalogID, raw)
	}
	return nil
}

func (r *CatalogRegistry) validateOutboundCreateSurface(catalogID CatalogID, raw json.RawMessage) error {
	fields, err := decodeRawObject(raw)
	if err != nil {
		return &DecodeError{Stage: "parse JSON", Err: err}
	}

	var got CatalogID
	if err := decodeString(fields["catalogId"], &got); err != nil {
		return invalid("/createSurface/catalogId", "expected string")
	}
	if got != catalogID {
		return &CatalogValidationError{
			Kind:      ErrUnknownCatalog,
			CatalogID: got,
			Path:      "/createSurface/catalogId",
			Message:   fmt.Sprintf("expected catalog %q", catalogID),
		}
	}

	if theme, ok := fields["theme"]; ok {
		if err := r.ValidateTheme(catalogID, theme); err != nil {
			return prefixCatalogPath(err, "/createSurface/theme")
		}
	}
	return nil
}

func (r *CatalogRegistry) validateOutboundUpdateComponents(catalogID CatalogID, raw json.RawMessage) error {
	fields, err := decodeRawObject(raw)
	if err != nil {
		return &DecodeError{Stage: "parse JSON", Err: err}
	}

	var components []json.RawMessage
	if err := json.Unmarshal(fields["components"], &components); err != nil {
		return invalid("/updateComponents/components", "expected array")
	}
	for i, component := range components {
		if err := r.ValidateComponent(catalogID, component); err != nil {
			return prefixCatalogPath(err, fmt.Sprintf("/updateComponents/components/%d", i))
		}
	}
	return nil
}

func prefixCatalogPath(err error, prefix string) error {
	var catalogErr *CatalogValidationError
	if !errors.As(err, &catalogErr) {
		return err
	}
	out := *catalogErr
	out.Path = joinJSONPointer(prefix, out.Path)
	return &out
}
