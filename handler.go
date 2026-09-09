package a2ui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Handler receives already validated client-to-server A2UI messages.
type Handler[E any] interface {
	// HandleA2UI handles one decoded Message. Process returns handler errors
	// directly; batched processors collect them in MessageListError.
	HandleA2UI(context.Context, Message[E]) error
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc[E any] func(context.Context, Message[E]) error

// HandleA2UI calls f(ctx, msg).
func (f HandlerFunc[E]) HandleA2UI(ctx context.Context, msg Message[E]) error {
	return f(ctx, msg)
}

// Processor is the recommended inbound entry point when the application wants
// decode, validation, and dispatch in one step.
//
// It composes A2UI client-to-server decoding with a transport-independent
// Handler. Transport adapters remain responsible for extracting payload bytes
// and attaching request or session state to context.Context.
//
// A Processor can be reused by concurrent callers after construction. The
// supplied Handler must be safe for the concurrency pattern used by the host
// transport.
type Processor[E any] struct {
	decoder *Decoder[E]
	handler Handler[E]
}

// NewProcessor creates a Processor that decodes client-to-server messages and
// dispatches them to handler.
//
// Decoder options are passed to NewDecoder. A nil handler is rejected with an
// error wrapping ErrInvalidRegistration.
func NewProcessor[E any](handler Handler[E], opts ...DecoderOption) (*Processor[E], error) {
	if handler == nil {
		return nil, fmt.Errorf("%w: nil Handler", ErrInvalidRegistration)
	}
	return &Processor[E]{
		decoder: NewDecoder[E](opts...),
		handler: handler,
	}, nil
}

// Process decodes and handles one A2UI client-to-server message from payload.
//
// Decode failures are returned before the handler is called. Handler errors are
// returned unchanged.
func (p *Processor[E]) Process(ctx context.Context, payload []byte) error {
	msg, err := p.decoder.Decode(payload)
	if err != nil {
		return err
	}
	return p.handler.HandleA2UI(ctx, msg)
}

// ProcessList decodes and handles an A2UI client-to-server message list from
// payload.
//
// Messages are handled in payload order. Per-message decode and handler errors
// are collected while later messages continue processing. A non-nil result wraps
// ErrMessageListFailed and can be inspected as MessageListError.
func (p *Processor[E]) ProcessList(ctx context.Context, payload []byte) error {
	raws, err := decodeMessageArray(payload, p.decoder.maxMessages)
	if err != nil {
		return err
	}
	return p.processRawMessages(ctx, raws, "")
}

// ProcessWrapper decodes and handles a wrapped A2UI client-to-server message
// list from payload.
//
// Messages are handled in payload order. Per-message decode and handler errors
// are collected while later messages continue processing. A malformed wrapper
// itself is returned before any message is handled.
func (p *Processor[E]) ProcessWrapper(ctx context.Context, payload []byte) error {
	rawMessages, err := decodeWrapperMessages(payload)
	if err != nil {
		return err
	}

	raws, err := decodeMessageArray(rawMessages, p.decoder.maxMessages)
	if err != nil {
		return prefixValidationPath(err, "/messages")
	}
	return p.processRawMessages(ctx, raws, "/messages")
}

// ProcessReader decodes and handles one A2UI client-to-server message from r.
//
// The reader is bounded by Decoder's max message size, which can be configured
// with WithMaxMessageBytes. Handler errors are returned unchanged.
func (p *Processor[E]) ProcessReader(ctx context.Context, r io.Reader) error {
	msg, err := p.decoder.DecodeReader(r)
	if err != nil {
		return err
	}
	return p.handler.HandleA2UI(ctx, msg)
}

// ProcessListReader decodes and handles an A2UI client-to-server message list
// from r.
//
// The reader is bounded by Decoder's max message size. The decoded list is also
// bounded by Decoder's max message count.
func (p *Processor[E]) ProcessListReader(ctx context.Context, r io.Reader) error {
	payload, err := p.decoder.readPayload(r)
	if err != nil {
		return err
	}
	return p.ProcessList(ctx, payload)
}

// ProcessWrapperReader decodes and handles a wrapped A2UI client-to-server
// message list from r.
//
// The reader is bounded by Decoder's max message size. The decoded list is also
// bounded by Decoder's max message count.
func (p *Processor[E]) ProcessWrapperReader(ctx context.Context, r io.Reader) error {
	payload, err := p.decoder.readPayload(r)
	if err != nil {
		return err
	}
	return p.ProcessWrapper(ctx, payload)
}

func (p *Processor[E]) processRawMessages(ctx context.Context, raws []json.RawMessage, prefix string) error {
	failures := make([]MessageItemError, 0)
	for i, raw := range raws {
		msg, err := p.decoder.Decode(raw)
		if err != nil {
			failures = append(failures, MessageItemError{
				Index: i,
				Err:   prefixValidationPath(err, joinJSONPointer(prefix, fmt.Sprintf("/%d", i))),
			})
			continue
		}
		if err := p.handler.HandleA2UI(ctx, msg); err != nil {
			failures = append(failures, MessageItemError{Index: i, Err: err})
		}
	}
	if len(failures) > 0 {
		return &MessageListError{Items: failures}
	}
	return nil
}
