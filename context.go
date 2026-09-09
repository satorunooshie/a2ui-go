package a2ui

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Context contains the renderer-resolved action context as raw JSON.
//
// Keeping the full object raw lets applications decode directly into their own
// strongly typed command/input struct instead of traversing map[string]any.
type Context struct {
	raw json.RawMessage
}

func newContext(raw json.RawMessage) Context {
	return Context{raw: append(json.RawMessage(nil), raw...)}
}

// Decode unmarshals the whole action context into dst.
//
// Decode rejects context fields that are not represented in dst. dst should be
// a pointer accepted by encoding/json.
//
// Example:
//
//	var input struct {
//	    OrderID string `json:"orderId"`
//	    Confirm bool   `json:"confirm"`
//	}
//	if err := action.Context.Decode(&input); err != nil { ... }
func (c Context) Decode(dst any) error {
	if len(c.raw) == 0 {
		return fmt.Errorf("a2ui: empty action context")
	}
	dec := json.NewDecoder(bytes.NewReader(c.raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("a2ui: decode action context: %w", err)
	}
	return nil
}

// DecodeLoose is like Decode but allows fields not represented in dst.
//
// Use DecodeLoose when the application intentionally tolerates forward-compatible
// context additions.
func (c Context) DecodeLoose(dst any) error {
	if len(c.raw) == 0 {
		return fmt.Errorf("a2ui: empty action context")
	}
	if err := json.Unmarshal(c.raw, dst); err != nil {
		return fmt.Errorf("a2ui: decode action context: %w", err)
	}
	return nil
}

// RawJSON returns a copy of the original context JSON object.
func (c Context) RawJSON() []byte {
	return append([]byte(nil), c.raw...)
}

// As is the generic form of Context.Decode.
//
// Unknown context fields are rejected.
func (c Context) As[T any]() (T, error) {
	var out T
	if err := c.Decode(&out); err != nil {
		return out, err
	}
	return out, nil
}
