package a2ui

import (
	"encoding/json"
	"fmt"
)

// InboundAction is the catalog- and surface-relevant subset of an A2UI action.
//
// Use InboundActionFrom to derive this value from a decoded Action.
type InboundAction struct {
	// Name is the inbound action.name value.
	Name ActionName

	// SurfaceID identifies the surface that emitted the action.
	SurfaceID SurfaceID

	// SourceComponentID identifies the component that emitted the action.
	SourceComponentID ComponentID

	// Context is the raw inbound action.context object.
	Context json.RawMessage
}

// InboundActionFrom returns the semantic-validation view of action.
func InboundActionFrom[E any](action Action[E]) InboundAction {
	return InboundAction{
		Name:              action.Name,
		SurfaceID:         action.SurfaceID,
		SourceComponentID: action.SourceComponentID,
		Context:           action.Context.RawJSON(),
	}
}

// SurfaceSnapshot is the application-provided view of a rendered A2UI surface.
//
// The package does not store or look up surfaces. Applications pass the snapshot
// they previously sent to the client when validating an inbound action. The
// snapshot only needs the fields required for A2UI semantic validation.
type SurfaceSnapshot struct {
	// SurfaceID identifies the rendered surface.
	SurfaceID SurfaceID

	// CatalogID identifies the catalog used to validate Components.
	CatalogID CatalogID

	// Components contains the flat component objects most recently sent for the
	// surface.
	Components []json.RawMessage
}

// Component returns a copy of the component with id.
func (s SurfaceSnapshot) Component(id ComponentID) (json.RawMessage, bool, error) {
	component, _, ok, err := findSnapshotComponent(s, id)
	return component, ok, err
}

// InboundValidator validates decoded client-origin actions against an
// application-provided surface snapshot and registered catalogs.
//
// This validator is optional. Use it when the server wants to check that an
// action matches a component declaration it previously sent. Authorization,
// session ownership, replay protection, and business validation remain
// application responsibilities.
type InboundValidator struct {
	catalogs *CatalogRegistry
}

// NewInboundValidator creates an inbound validator.
//
// catalogs is required because A2UI surfaces are validated against the catalog
// selected when the surface was created.
func NewInboundValidator(catalogs *CatalogRegistry) (*InboundValidator, error) {
	if catalogs == nil {
		return nil, fmt.Errorf("%w: nil CatalogRegistry", ErrInvalidRegistration)
	}
	return &InboundValidator{catalogs: catalogs}, nil
}

// ValidateAction validates action against snapshot.
//
// Call this after Decode and after the application has loaded the surface
// snapshot for action.SurfaceID. Validation is intentionally limited to A2UI
// semantics: the surface and source component must match the supplied snapshot,
// the component must validate against the snapshot catalog, action.name must
// match the component's action.event.name, and action.context must contain
// exactly the keys declared by action.event.context.
func (v *InboundValidator) ValidateAction(snapshot SurfaceSnapshot, action InboundAction) error {
	if v == nil {
		return fmt.Errorf("%w: nil InboundValidator", ErrInvalidRegistration)
	}
	if v.catalogs == nil {
		return fmt.Errorf("%w: nil CatalogRegistry", ErrInvalidRegistration)
	}

	if snapshot.SurfaceID == "" {
		return inboundInvalid(action, ErrInvalidAction, "/surfaceId", "surface snapshot has no surface id")
	}
	if snapshot.SurfaceID != action.SurfaceID {
		return inboundInvalid(action, ErrInvalidAction, "/action/surfaceId", fmt.Sprintf("surface snapshot is %q", snapshot.SurfaceID))
	}
	if snapshot.CatalogID == "" {
		return inboundInvalid(action, ErrUnknownCatalog, "/catalogId", "surface snapshot has no catalog id")
	}
	if !v.catalogs.HasCatalog(snapshot.CatalogID) {
		return inboundInvalid(action, ErrUnknownCatalog, "/catalogId", fmt.Sprintf("catalog %q is not registered", snapshot.CatalogID))
	}

	component, index, ok, err := findSnapshotComponent(snapshot, action.SourceComponentID)
	if err != nil {
		return inboundInvalid(action, ErrInvalidComponent, fmt.Sprintf("/components/%d", index), err.Error())
	}
	if !ok {
		return inboundInvalid(action, ErrInvalidAction, "/action/sourceComponentId", "source component is not in the surface snapshot")
	}
	if err := v.catalogs.ValidateComponent(snapshot.CatalogID, component); err != nil {
		return inboundInvalid(action, ErrInvalidComponent, "/action/sourceComponentId", err.Error())
	}

	event, err := componentServerEvent(component)
	if err != nil {
		return inboundInvalid(action, ErrInvalidAction, "/action/sourceComponentId", err.Error())
	}
	if event.Name != action.Name {
		return inboundInvalid(action, ErrInvalidAction, "/action/name", fmt.Sprintf("source component defines action %q", event.Name))
	}
	return validateInboundContextKeys(action, event.Context)
}

func validateInboundContextKeys(action InboundAction, expected map[string]json.RawMessage) error {
	actual, err := decodeRawObject(action.Context)
	if err != nil {
		return inboundInvalid(action, ErrInvalidAction, "/action/context", "context must be a JSON object")
	}
	if expected == nil {
		expected = map[string]json.RawMessage{}
	}

	for key := range expected {
		if _, ok := actual[key]; !ok {
			return inboundInvalid(action, ErrInvalidAction, "/action/context/"+jsonPointerToken(key), "context key defined by the source component is missing")
		}
	}
	for key := range actual {
		if _, ok := expected[key]; !ok {
			return inboundInvalid(action, ErrInvalidAction, "/action/context/"+jsonPointerToken(key), "context key was not defined by the source component")
		}
	}
	return nil
}

type serverEvent struct {
	Name    ActionName
	Context map[string]json.RawMessage
}

func componentServerEvent(raw json.RawMessage) (serverEvent, error) {
	component, err := decodeRawObject(raw)
	if err != nil {
		return serverEvent{}, fmt.Errorf("component must be a JSON object")
	}

	rawAction, ok := component["action"]
	if !ok {
		return serverEvent{}, fmt.Errorf("source component does not define an action")
	}
	action, err := decodeRawObject(rawAction)
	if err != nil {
		return serverEvent{}, fmt.Errorf("component action must be a JSON object")
	}

	rawEvent, ok := action["event"]
	if !ok {
		return serverEvent{}, fmt.Errorf("component action does not define a server event")
	}
	event, err := decodeRawObject(rawEvent)
	if err != nil {
		return serverEvent{}, fmt.Errorf("component action event must be a JSON object")
	}

	rawName, ok := event["name"]
	if !ok {
		return serverEvent{}, fmt.Errorf("component action event has no name")
	}
	var name ActionName
	if err := decodeString(rawName, &name); err != nil {
		return serverEvent{}, fmt.Errorf("component action event name must be a string")
	}

	context := map[string]json.RawMessage{}
	if rawContext, ok := event["context"]; ok {
		context, err = decodeRawObject(rawContext)
		if err != nil {
			return serverEvent{}, fmt.Errorf("component action event context must be a JSON object")
		}
	}
	return serverEvent{Name: name, Context: context}, nil
}

func findSnapshotComponent(snapshot SurfaceSnapshot, id ComponentID) (json.RawMessage, int, bool, error) {
	var found json.RawMessage
	foundIndex := -1
	for i, raw := range snapshot.Components {
		component, err := decodeRawObject(raw)
		if err != nil {
			return nil, i, false, fmt.Errorf("component must be a JSON object")
		}
		rawID, ok := component["id"]
		if !ok {
			return nil, i, false, fmt.Errorf("component has no id")
		}
		var componentID ComponentID
		if err := decodeString(rawID, &componentID); err != nil {
			return nil, i, false, fmt.Errorf("component id must be a string")
		}
		if componentID != id {
			continue
		}
		if found != nil {
			return nil, i, false, fmt.Errorf("duplicate component id %q", id)
		}
		found = append(json.RawMessage(nil), raw...)
		foundIndex = i
	}
	if found == nil {
		return nil, -1, false, nil
	}
	return found, foundIndex, true, nil
}

func inboundInvalid(action InboundAction, kind error, path, message string) error {
	return &InboundValidationError{
		Kind:        kind,
		SurfaceID:   action.SurfaceID,
		ComponentID: action.SourceComponentID,
		ActionName:  action.Name,
		Path:        path,
		Message:     message,
	}
}
