package a2ui

import (
	"encoding/json"
	"fmt"
	"time"
)

// Kind identifies which branch of the client-to-server envelope a Message
// contains.
type Kind uint8

const (
	// KindUnknown is the zero value for Kind. Successfully decoded messages
	// always report KindAction or KindError.
	KindUnknown Kind = iota

	// KindAction reports a message containing an Action.
	KindAction

	// KindError reports a message containing a ClientError.
	KindError
)

// String returns the lowercase name of k.
func (k Kind) String() string {
	switch k {
	case KindAction:
		return "action"
	case KindError:
		return "error"
	default:
		return "unknown"
	}
}

// Message is a validated client-to-server A2UI message.
//
// E is the action extension type chosen by the Decoder, Processor, or Mux.
type Message[E any] struct {
	kind      Kind
	version   Version
	action    Action[E]
	clientErr ClientError[E]
}

func newActionMessage[E any](action Action[E]) Message[E] {
	return Message[E]{
		kind:    KindAction,
		version: action.version,
		action:  action,
	}
}

func newClientErrorMessage[E any](clientErr ClientError[E]) Message[E] {
	return Message[E]{
		kind:      KindError,
		version:   clientErr.version,
		clientErr: clientErr,
	}
}

// Kind reports whether the message contains an Action or ClientError.
func (m Message[E]) Kind() Kind { return m.kind }

// Version reports the A2UI protocol version carried by the source envelope.
func (m Message[E]) Version() Version { return m.version }

// Action returns the message's action when Kind reports KindAction.
func (m Message[E]) Action() (Action[E], bool) {
	if m.kind != KindAction {
		return Action[E]{}, false
	}
	return m.action, true
}

// ClientError returns the message's client error when Kind reports KindError.
func (m Message[E]) ClientError() (ClientError[E], bool) {
	if m.kind != KindError {
		return ClientError[E]{}, false
	}
	return m.clientErr, true
}

// ActionName is the value of an A2UI action.name field and is used by Mux as
// the route key.
type ActionName string

// SurfaceID identifies the rendered A2UI surface that emitted a message.
type SurfaceID string

// ComponentID identifies the rendered component that emitted an action.
type ComponentID string

// Extensions preserves action-level fields that are not part of the required
// A2UI action envelope as raw JSON values.
type Extensions map[string]json.RawMessage

// NoExtensions discards action-level extension fields.
//
// Use it only when extension fields are intentionally irrelevant to the host.
type NoExtensions struct{}

// Action is a user interaction emitted by an A2UI renderer.
//
// Name, SurfaceID, SourceComponentID, Timestamp, and Context come from the
// required A2UI client-to-server action envelope. Host-owned fields that are
// not required by A2UI are decoded into Extensions.
type Action[E any] struct {
	// Name is the action.name route key emitted by the renderer.
	Name ActionName

	// SurfaceID is the action.surfaceId value identifying the active surface.
	SurfaceID SurfaceID

	// SourceComponentID is the action.sourceComponentId value identifying the
	// component that emitted the action.
	SourceComponentID ComponentID

	// Timestamp is the action.timestamp value parsed as RFC3339 or RFC3339Nano.
	Timestamp time.Time

	// Context contains the renderer-resolved action.context object.
	Context Context

	// Extensions contains host-owned action fields decoded according to E.
	Extensions E

	version Version
}

// TypedAction is an Action with Context decoded into a handler-specific type.
type TypedAction[C, E any] struct {
	// Name is the action.name route key emitted by the renderer.
	Name ActionName

	// SurfaceID is the action.surfaceId value identifying the active surface.
	SurfaceID SurfaceID

	// SourceComponentID is the action.sourceComponentId value identifying the
	// component that emitted the action.
	SourceComponentID ComponentID

	// Timestamp is the action.timestamp value parsed as RFC3339 or RFC3339Nano.
	Timestamp time.Time

	// Context is the typed action context decoded from Action.Context.
	Context C

	// Extensions contains host-owned action fields decoded according to E.
	Extensions E

	version Version
}

// Kind reports KindAction.
func (Action[E]) Kind() Kind { return KindAction }

// Version reports the A2UI protocol version carried by the source envelope.
func (a Action[E]) Version() Version { return a.version }

// Kind reports KindAction.
func (TypedAction[C, E]) Kind() Kind { return KindAction }

// Version reports the A2UI protocol version carried by the source envelope.
func (a TypedAction[C, E]) Version() Version { return a.version }

// WithContext strictly decodes Action.Context into the handler-specific type C.
//
// Unknown context fields are rejected. Use Action.Context.DecodeLoose when a
// handler intentionally accepts extra context fields.
func (a Action[E]) WithContext[C any]() (TypedAction[C, E], error) {
	var context C
	if err := a.Context.Decode(&context); err != nil {
		return TypedAction[C, E]{}, &ActionContextError{
			Name:        a.Name,
			SurfaceID:   a.SurfaceID,
			ComponentID: a.SourceComponentID,
			Err:         err,
		}
	}
	return TypedAction[C, E]{
		Name:              a.Name,
		SurfaceID:         a.SurfaceID,
		SourceComponentID: a.SourceComponentID,
		Timestamp:         a.Timestamp,
		Context:           context,
		Extensions:        a.Extensions,
		version:           a.version,
	}, nil
}

// ClientError is an error reported by the renderer.
//
// Validation-failed errors additionally carry Path. Generic errors may include
// extra fields, preserved in Extra. E keeps ClientError aligned with the
// surrounding Message and Handler type; error extension fields are not decoded
// into E.
type ClientError[E any] struct {
	// Code is the normalized error code. Schema-valid non-string codes are
	// represented as compact JSON text.
	Code string

	// RawCode is an exact copy of the original error.code JSON value.
	RawCode json.RawMessage

	// SurfaceID identifies the rendered A2UI surface that reported the error.
	SurfaceID SurfaceID

	// Path is set only for VALIDATION_FAILED errors.
	Path string

	// Message is the renderer-provided human-readable error message.
	Message string

	// Extra preserves generic-error fields that are not code, surfaceId, or
	// message. It is nil when the renderer supplied no extra fields.
	Extra map[string]json.RawMessage

	version Version
}

// Kind reports KindError.
func (ClientError[E]) Kind() Kind { return KindError }

// Version reports the A2UI protocol version carried by the source envelope.
func (e ClientError[E]) Version() Version { return e.version }

// Error formats the client error for logs and error returns.
func (e ClientError[E]) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("a2ui client error %s on surface %q at %s: %s",
			e.Code, e.SurfaceID, e.Path, e.Message)
	}
	return fmt.Sprintf("a2ui client error %s on surface %q: %s",
		e.Code, e.SurfaceID, e.Message)
}

// ValidationFailed reports whether Code is VALIDATION_FAILED.
func (e ClientError[E]) ValidationFailed() bool {
	return e.Code == "VALIDATION_FAILED"
}
