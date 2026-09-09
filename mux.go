package a2ui

import (
	"context"
	"fmt"
	"sync"
)

// ActionHandler handles one decoded A2UI action.
type ActionHandler[E any] interface {
	// HandleAction handles a route-matched action. Returning an error fails the
	// dispatch.
	HandleAction(context.Context, Action[E]) error
}

// ActionHandlerFunc adapts a function to ActionHandler.
type ActionHandlerFunc[E any] func(context.Context, Action[E]) error

// HandleAction calls f(ctx, action).
func (f ActionHandlerFunc[E]) HandleAction(ctx context.Context, action Action[E]) error {
	return f(ctx, action)
}

// TypedActionHandler handles one decoded A2UI action with a typed context.
type TypedActionHandler[C, E any] interface {
	// HandleTypedAction handles a route-matched action after context decoding.
	// Returning an error fails the dispatch.
	HandleTypedAction(context.Context, TypedAction[C, E]) error
}

// TypedActionHandlerFunc adapts a function to TypedActionHandler.
type TypedActionHandlerFunc[C, E any] func(context.Context, TypedAction[C, E]) error

// HandleTypedAction calls f(ctx, action).
func (f TypedActionHandlerFunc[C, E]) HandleTypedAction(ctx context.Context, action TypedAction[C, E]) error {
	return f(ctx, action)
}

// ErrorHandler handles one A2UI client error reported by the renderer.
type ErrorHandler[E any] interface {
	// HandleClientError handles err. Returning an error fails the dispatch.
	HandleClientError(context.Context, ClientError[E]) error
}

// ErrorHandlerFunc adapts a function to ErrorHandler.
type ErrorHandlerFunc[E any] func(context.Context, ClientError[E]) error

// HandleClientError calls f(ctx, err).
func (f ErrorHandlerFunc[E]) HandleClientError(ctx context.Context, err ClientError[E]) error {
	return f(ctx, err)
}

// Middleware wraps action handlers. It is intentionally action-specific:
// transport request identity should be attached to context.Context by the
// transport adapter before calling Processor.Process.
type Middleware[E any] func(ActionHandler[E]) ActionHandler[E]

// Mux routes decoded inbound actions by Action.Name.
//
// Its shape intentionally resembles net/http's ServeMux: registrations are
// explicit, duplicate registrations return an error, and an unhandled action is
// an error.
//
// Mux is commonly used behind Processor for transport handlers, or directly
// after Decode when the application needs to perform authorization or optional
// inbound semantic validation before dispatch.
//
// A Mux can be used concurrently. Registrations may also happen concurrently,
// but applications should usually finish registration before processing
// messages so route changes are not observed mid-flight.
type Mux[E any] struct {
	mu sync.RWMutex

	routes       map[ActionName]ActionHandler[E]
	middleware   []Middleware[E]
	errorHandler ErrorHandler[E]
	notFound     ActionHandler[E]
}

// NewMux creates an empty Mux.
func NewMux[E any]() *Mux[E] {
	return &Mux[E]{routes: make(map[ActionName]ActionHandler[E])}
}

// Handle registers handler for name.
//
// Handle returns an error wrapping ErrInvalidRegistration when name is empty,
// handler is nil, or name was already registered.
func (m *Mux[E]) Handle(name ActionName, handler ActionHandler[E]) error {
	if name == "" {
		return fmt.Errorf("%w: empty action name", ErrInvalidRegistration)
	}
	if handler == nil {
		return fmt.Errorf("%w: nil ActionHandler", ErrInvalidRegistration)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.routes[name]; exists {
		return fmt.Errorf("%w: action %q already registered", ErrInvalidRegistration, name)
	}
	m.routes[name] = handler
	return nil
}

// HandleFunc registers fn for name.
//
// HandleFunc returns an error wrapping ErrInvalidRegistration when fn is nil or
// when Handle rejects the registration.
func (m *Mux[E]) HandleFunc(name ActionName, fn func(context.Context, Action[E]) error) error {
	if fn == nil {
		return fmt.Errorf("%w: nil action handler func", ErrInvalidRegistration)
	}
	return m.Handle(name, ActionHandlerFunc[E](fn))
}

// HandleTyped registers handler for name after strict context decoding.
//
// When an action is dispatched, Action.Context is decoded into C before handler
// is called. Decode failures are returned instead of calling handler.
func (m *Mux[E]) HandleTyped[C any](name ActionName, handler TypedActionHandler[C, E]) error {
	if handler == nil {
		return fmt.Errorf("%w: nil TypedActionHandler", ErrInvalidRegistration)
	}
	return m.Handle(name, ActionHandlerFunc[E](func(ctx context.Context, action Action[E]) error {
		typed, err := action.WithContext[C]()
		if err != nil {
			return err
		}
		return handler.HandleTypedAction(ctx, typed)
	}))
}

// HandleTypedFunc registers fn for name after strict context decoding.
//
// When an action is dispatched, Action.Context is decoded into C before fn is
// called. Decode failures are returned instead of calling fn.
func (m *Mux[E]) HandleTypedFunc[C any](name ActionName, fn func(context.Context, TypedAction[C, E]) error) error {
	if fn == nil {
		return fmt.Errorf("%w: nil typed action handler func", ErrInvalidRegistration)
	}
	return m.Handle(name, ActionHandlerFunc[E](func(ctx context.Context, action Action[E]) error {
		typed, err := action.WithContext[C]()
		if err != nil {
			return err
		}
		return fn(ctx, typed)
	}))
}

// HandleError registers the handler used for client error messages.
//
// Registering a new error handler replaces the previous one. If no error
// handler is registered, Mux returns the ClientError as the dispatch error.
func (m *Mux[E]) HandleError(handler ErrorHandler[E]) error {
	if handler == nil {
		return fmt.Errorf("%w: nil ErrorHandler", ErrInvalidRegistration)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errorHandler = handler
	return nil
}

// HandleErrorFunc registers fn as the handler used for client error messages.
//
// HandleErrorFunc returns an error wrapping ErrInvalidRegistration when fn is
// nil.
func (m *Mux[E]) HandleErrorFunc(fn func(context.Context, ClientError[E]) error) error {
	if fn == nil {
		return fmt.Errorf("%w: nil error handler func", ErrInvalidRegistration)
	}
	return m.HandleError(ErrorHandlerFunc[E](fn))
}

// HandleNotFound registers the fallback handler for unregistered actions.
//
// If no fallback is registered, an unregistered action returns an error
// wrapping ErrUnhandledAction.
func (m *Mux[E]) HandleNotFound(handler ActionHandler[E]) error {
	if handler == nil {
		return fmt.Errorf("%w: nil not-found ActionHandler", ErrInvalidRegistration)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.notFound = handler
	return nil
}

// Use appends action middleware to the Mux.
//
// Middleware wraps only action handlers, not client error handlers. Middleware
// is applied in registration order, so the first middleware passed to Use is
// the outermost wrapper at dispatch time.
func (m *Mux[E]) Use(middleware ...Middleware[E]) error {
	for _, mw := range middleware {
		if mw == nil {
			return fmt.Errorf("%w: nil Middleware", ErrInvalidRegistration)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.middleware = append(m.middleware, middleware...)
	return nil
}

// HandleA2UI dispatches msg to the registered action or client error handler.
//
// Unregistered actions use the not-found handler when one is registered, or
// otherwise return an error wrapping ErrUnhandledAction. Client errors are
// returned directly when no error handler is registered.
func (m *Mux[E]) HandleA2UI(ctx context.Context, msg Message[E]) error {
	switch msg.Kind() {
	case KindAction:
		action, _ := msg.Action()
		return m.dispatchAction(ctx, action)
	case KindError:
		clientErr, _ := msg.ClientError()
		return m.dispatchError(ctx, clientErr)
	default:
		return fmt.Errorf("a2ui: unsupported message type %T", msg)
	}
}

func (m *Mux[E]) dispatchAction(ctx context.Context, action Action[E]) error {
	m.mu.RLock()
	handler, ok := m.routes[action.Name]
	notFound := m.notFound
	middleware := append([]Middleware[E](nil), m.middleware...)
	m.mu.RUnlock()

	if !ok {
		if notFound == nil {
			return &UnhandledActionError{Name: action.Name}
		}
		handler = notFound
	}

	for i := len(middleware) - 1; i >= 0; i-- {
		handler = middleware[i](handler)
	}
	return handler.HandleAction(ctx, action)
}

func (m *Mux[E]) dispatchError(ctx context.Context, clientErr ClientError[E]) error {
	m.mu.RLock()
	handler := m.errorHandler
	m.mu.RUnlock()

	if handler == nil {
		return clientErr
	}
	return handler.HandleClientError(ctx, clientErr)
}
