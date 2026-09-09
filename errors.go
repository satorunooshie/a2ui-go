package a2ui

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidMessage reports a payload that does not satisfy a supported A2UI
	// message or metadata contract.
	ErrInvalidMessage = errors.New("a2ui: invalid message")

	// ErrInvalidCatalog reports a catalog document that cannot be registered.
	ErrInvalidCatalog = errors.New("a2ui: invalid catalog")

	// ErrUnknownCatalog reports a catalog ID that was not registered.
	ErrUnknownCatalog = errors.New("a2ui: unknown catalog")

	// ErrInvalidComponent reports a component that does not satisfy its catalog
	// schema.
	ErrInvalidComponent = errors.New("a2ui: invalid component")

	// ErrInvalidTheme reports a theme object that does not satisfy its catalog
	// schema.
	ErrInvalidTheme = errors.New("a2ui: invalid theme")

	// ErrInvalidAction reports an inbound action that does not match the
	// application-provided surface snapshot.
	ErrInvalidAction = errors.New("a2ui: invalid action")

	// ErrUnsupportedVersion reports a schema-valid A2UI version that the
	// decoder was not configured to accept.
	ErrUnsupportedVersion = errors.New("a2ui: unsupported protocol version")

	// ErrUnhandledAction reports a valid action with no matching Mux route.
	ErrUnhandledAction = errors.New("a2ui: unhandled action")

	// ErrMessageTooLarge reports that DecodeReader input exceeded its configured
	// maximum size.
	ErrMessageTooLarge = errors.New("a2ui: message too large")

	// ErrTooManyMessages reports that a client-to-server message list exceeded
	// its configured maximum message count.
	ErrTooManyMessages = errors.New("a2ui: too many messages")

	// ErrMessageListFailed reports that one or more messages in a list failed
	// validation, decoding, or handling.
	ErrMessageListFailed = errors.New("a2ui: message list failed")

	// ErrInvalidActionContext reports that an action context could not be decoded
	// into the handler-specific type.
	ErrInvalidActionContext = errors.New("a2ui: invalid action context")

	// ErrInvalidRegistration reports an application setup error, such as a nil
	// handler, empty action name, or duplicate action registration.
	ErrInvalidRegistration = errors.New("a2ui: invalid registration")
)

// ValidationError describes one schema validation failure.
//
// ValidationError unwraps to ErrInvalidMessage so callers can use errors.Is
// for broad handling and errors.As for path-specific diagnostics.
type ValidationError struct {
	// Path is a JSON Pointer-like path to the invalid field.
	Path string

	// Message describes the validation failure at Path.
	Message string
}

// Error formats the validation failure.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("%v at %s: %s", ErrInvalidMessage, e.Path, e.Message)
}

// Unwrap returns ErrInvalidMessage.
func (e *ValidationError) Unwrap() error { return ErrInvalidMessage }

// DecodeError wraps failures that occur while reading, parsing, or validating a
// payload.
//
// Stage is intended for diagnostics; callers should use errors.Is and
// errors.As rather than matching Stage text.
type DecodeError struct {
	// Stage identifies the decode phase that failed.
	Stage string

	// Err is the underlying read, parse, validation, or size-limit error.
	Err error
}

// Error formats the decode failure.
func (e *DecodeError) Error() string {
	return fmt.Sprintf("a2ui: %s: %v", e.Stage, e.Err)
}

// Unwrap returns the underlying error.
func (e *DecodeError) Unwrap() error { return e.Err }

// CatalogValidationError describes a catalog, component, or theme validation
// failure.
type CatalogValidationError struct {
	// Kind classifies the validation failure, such as ErrInvalidCatalog,
	// ErrUnknownCatalog, ErrInvalidComponent, or ErrInvalidTheme.
	Kind error

	// CatalogID identifies the catalog involved in the failure when known.
	CatalogID CatalogID

	// Path is a JSON Pointer-like path to the invalid field when known.
	Path string

	// Message describes the validation failure.
	Message string
}

// Error formats the catalog validation failure.
func (e *CatalogValidationError) Error() string {
	if e.CatalogID != "" {
		return fmt.Sprintf("%v for catalog %q at %s: %s", e.Kind, e.CatalogID, e.Path, e.Message)
	}
	return fmt.Sprintf("%v at %s: %s", e.Kind, e.Path, e.Message)
}

// Unwrap returns the failure kind.
func (e *CatalogValidationError) Unwrap() error { return e.Kind }

// ActionContextError wraps a failure to decode an action context into a
// handler-specific type.
type ActionContextError struct {
	// Name is the action name whose context failed to decode.
	Name ActionName

	// SurfaceID is the surface that emitted the action.
	SurfaceID SurfaceID

	// ComponentID is the component that emitted the action.
	ComponentID ComponentID

	// Err is the underlying context decode error.
	Err error
}

// Error formats the action-context decode failure.
func (e *ActionContextError) Error() string {
	return fmt.Sprintf("a2ui: decode context for action %q on surface %q component %q: %v",
		e.Name, e.SurfaceID, e.ComponentID, e.Err)
}

// Unwrap returns ErrInvalidActionContext and the underlying decode error.
func (e *ActionContextError) Unwrap() []error {
	return []error{ErrInvalidActionContext, e.Err}
}

// InboundValidationError describes a semantic validation failure for an inbound
// client-to-server action.
type InboundValidationError struct {
	// Kind classifies the validation failure, such as ErrUnknownCatalog,
	// ErrInvalidComponent, or ErrInvalidAction.
	Kind error

	// SurfaceID identifies the action surface involved in the failure.
	SurfaceID SurfaceID

	// ComponentID identifies the source component involved in the failure when
	// known.
	ComponentID ComponentID

	// ActionName identifies the inbound action involved in the failure when
	// known.
	ActionName ActionName

	// Path is a JSON Pointer-like path to the invalid inbound field.
	Path string

	// Message describes the validation failure.
	Message string
}

// Error formats the inbound validation failure.
func (e *InboundValidationError) Error() string {
	return fmt.Sprintf("a2ui: inbound action %q on surface %q component %q at %s: %s",
		e.ActionName, e.SurfaceID, e.ComponentID, e.Path, e.Message)
}

// Unwrap returns ErrInvalidMessage and the semantic failure kind.
func (e *InboundValidationError) Unwrap() []error {
	return []error{ErrInvalidMessage, e.Kind}
}

// MessageItemError describes a failure for one item in an A2UI message list.
type MessageItemError struct {
	// Index is the zero-based message index in the original list.
	Index int

	// Err is the validation, decode, or handler error for the message.
	Err error
}

// Error formats the message item failure.
func (e *MessageItemError) Error() string {
	return fmt.Sprintf("message %d: %v", e.Index, e.Err)
}

// Unwrap returns the underlying per-message error.
func (e *MessageItemError) Unwrap() error { return e.Err }

// MessageListError reports one or more per-message failures from processing a
// client-to-server message list.
//
// ProcessList and ProcessWrapper continue processing later messages after a
// per-item failure. They return MessageListError only after the whole list has
// been attempted.
type MessageListError struct {
	// Items contains failures in payload order.
	Items []MessageItemError
}

// Error formats the list failure.
func (e *MessageListError) Error() string {
	switch len(e.Items) {
	case 0:
		return ErrMessageListFailed.Error()
	case 1:
		return fmt.Sprintf("%v: %v", ErrMessageListFailed, &e.Items[0])
	default:
		return fmt.Sprintf("%v: %d messages failed; first failure: %v",
			ErrMessageListFailed, len(e.Items), &e.Items[0])
	}
}

// Unwrap returns ErrMessageListFailed plus the per-message errors.
func (e *MessageListError) Unwrap() []error {
	errs := make([]error, 0, len(e.Items)+1)
	errs = append(errs, ErrMessageListFailed)
	for i := range e.Items {
		errs = append(errs, &e.Items[i])
	}
	return errs
}

// UnsupportedVersionError reports a schema-valid protocol version that the
// Decoder was not configured to accept.
type UnsupportedVersionError struct {
	// Got is the rejected protocol version from the message envelope.
	Got Version
}

// Error formats the unsupported-version failure.
func (e *UnsupportedVersionError) Error() string {
	return fmt.Sprintf("%v: %q", ErrUnsupportedVersion, e.Got)
}

// Unwrap returns ErrUnsupportedVersion.
func (e *UnsupportedVersionError) Unwrap() error {
	return ErrUnsupportedVersion
}

// UnhandledActionError reports a valid action with no matching Mux route.
type UnhandledActionError struct {
	// Name is the unhandled action name.
	Name ActionName
}

// Error formats the unhandled-action failure.
func (e *UnhandledActionError) Error() string {
	return fmt.Sprintf("%v: %q", ErrUnhandledAction, e.Name)
}

// Unwrap returns ErrUnhandledAction.
func (e *UnhandledActionError) Unwrap() error {
	return ErrUnhandledAction
}

func tooManyMessages(limit int) error {
	return &DecodeError{
		Stage: "schema validation",
		Err:   fmt.Errorf("%w: exceeds %d messages", ErrTooManyMessages, limit),
	}
}

func prefixValidationPath(err error, prefix string) error {
	if prefix == "" {
		return err
	}

	var decodeErr *DecodeError
	if errors.As(err, &decodeErr) {
		var validationErr *ValidationError
		if errors.As(decodeErr.Err, &validationErr) {
			return &DecodeError{
				Stage: decodeErr.Stage,
				Err: &ValidationError{
					Path:    joinJSONPointer(prefix, validationErr.Path),
					Message: validationErr.Message,
				},
			}
		}
	}

	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		return &ValidationError{
			Path:    joinJSONPointer(prefix, validationErr.Path),
			Message: validationErr.Message,
		}
	}
	return err
}

func joinJSONPointer(prefix, path string) string {
	if path == "" || path == "/" {
		return prefix
	}
	if path[0] == '/' {
		return prefix + path
	}
	return prefix + "/" + path
}
