package a2ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

const (
	defaultMaxMessageBytes int64 = 1 << 20 // 1 MiB
	defaultMaxMessages           = 1024
)

// Decoder validates A2UI client-to-server JSON payloads and projects them into
// Message values.
//
// E controls action extension decoding: use a host-defined struct for strict
// extension fields, Extensions to preserve raw extension fields, or
// NoExtensions to discard them.
type Decoder[E any] struct {
	acceptedVersions map[Version]struct{}
	maxBytes         int64
	maxMessages      int
}

// DecoderOption configures a Decoder created by NewDecoder.
type DecoderOption func(*decoderConfig)

type decoderConfig struct {
	acceptedVersions map[Version]struct{}
	maxBytes         int64
	maxMessages      int
}

// WithAcceptedVersions controls accepted protocol versions.
//
// The upstream v0.9.1 schema accepts both "v0.9" and "v0.9.1" for backward
// compatibility. Decoder defaults to accepting only Version091. Pass Version09
// to accept legacy v0.9 messages. Passing no versions configures the decoder to
// reject every schema-valid version.
func WithAcceptedVersions(versions ...Version) DecoderOption {
	return func(c *decoderConfig) {
		c.acceptedVersions = make(map[Version]struct{}, len(versions))
		for _, v := range versions {
			c.acceptedVersions[v] = struct{}{}
		}
	}
}

// WithMaxMessageBytes sets the DecodeReader input limit.
//
// Values less than or equal to zero are ignored, leaving the default limit of 1
// MiB unless another option changes it.
func WithMaxMessageBytes(n int64) DecoderOption {
	return func(c *decoderConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// WithMaxMessages sets the maximum number of messages accepted by DecodeList,
// DecodeWrapper, and their reader variants.
//
// Values less than or equal to zero are ignored, leaving the default limit of
// 1024 messages unless another option changes it.
func WithMaxMessages(n int) DecoderOption {
	return func(c *decoderConfig) {
		if n > 0 {
			c.maxMessages = n
		}
	}
}

// NewDecoder creates a Decoder with the supplied options.
//
// By default the decoder accepts Version091 and limits DecodeReader inputs to 1
// MiB and message lists to 1024 items. Decode is not size-limited because it
// receives an already materialized byte slice.
func NewDecoder[E any](opts ...DecoderOption) *Decoder[E] {
	cfg := decoderConfig{
		acceptedVersions: map[Version]struct{}{Version091: {}},
		maxBytes:         defaultMaxMessageBytes,
		maxMessages:      defaultMaxMessages,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	return &Decoder[E]{
		acceptedVersions: cfg.acceptedVersions,
		maxBytes:         cfg.maxBytes,
		maxMessages:      cfg.maxMessages,
	}
}

// Decode validates a client-to-server payload and projects it into a stable
// Message value.
//
// Use Decode when the application wants to inspect the decoded Action or
// ClientError itself. Use Processor when the next step is immediately dispatching
// the message to a Handler or Mux. Invalid messages return errors wrapping
// ErrInvalidMessage. Schema-valid unsupported versions return errors wrapping
// ErrUnsupportedVersion.
func (d *Decoder[E]) Decode(payload []byte) (Message[E], error) {
	if err := ValidateClientMessage(payload); err != nil {
		return Message[E]{}, err
	}

	var root map[string]json.RawMessage
	if err := decodeObject(payload, &root); err != nil {
		return Message[E]{}, &DecodeError{Stage: "parse JSON", Err: err}
	}

	// Upstream schema: minProperties=2, maxProperties=2.
	if len(root) != 2 {
		return Message[E]{}, invalid("/", "expected exactly 2 envelope properties")
	}

	rawVersion, ok := root["version"]
	if !ok {
		return Message[E]{}, invalid("/version", "required property is missing")
	}

	var version Version
	if err := json.Unmarshal(rawVersion, &version); err != nil {
		return Message[E]{}, invalid("/version", "expected string")
	}

	// Upstream v0.9.1 schema enum.
	if version != Version09 && version != Version091 {
		return Message[E]{}, invalid("/version", `expected "v0.9" or "v0.9.1"`)
	}
	if _, ok := d.acceptedVersions[version]; !ok {
		return Message[E]{}, &UnsupportedVersionError{Got: version}
	}

	if raw, ok := root["action"]; ok {
		if _, hasError := root["error"]; hasError {
			return Message[E]{}, invalid("/", "action and error are mutually exclusive")
		}
		action, err := decodeAction[E](version, raw)
		if err != nil {
			return Message[E]{}, err
		}
		return newActionMessage(action), nil
	}

	if raw, ok := root["error"]; ok {
		clientErr, err := decodeClientError[E](version, raw)
		if err != nil {
			return Message[E]{}, err
		}
		return newClientErrorMessage(clientErr), nil
	}

	return Message[E]{}, invalid("/", `expected "action" or "error"`)
}

// DecodeList validates a client-to-server message list and projects it into
// stable Message values.
//
// Use DecodeList for transports that frame a batch as a top-level JSON array.
// Messages are returned in payload order.
func (d *Decoder[E]) DecodeList(payload []byte) ([]Message[E], error) {
	raws, err := decodeMessageArray(payload, d.maxMessages)
	if err != nil {
		return nil, err
	}
	if err := ValidateClientList(payload); err != nil {
		return nil, err
	}
	return d.decodeRawMessageList(raws, "")
}

// DecodeWrapper validates a wrapped client-to-server message list and projects
// it into stable Message values.
//
// Use DecodeWrapper for transports that require a top-level object around a
// client-to-server message list, using the official {"messages":[...]} shape.
func (d *Decoder[E]) DecodeWrapper(payload []byte) ([]Message[E], error) {
	rawMessages, err := decodeWrapperMessages(payload)
	if err != nil {
		return nil, err
	}
	raws, err := decodeMessageArray(rawMessages, d.maxMessages)
	if err != nil {
		return nil, prefixValidationPath(err, "/messages")
	}
	if err := ValidateClientWrapper(payload); err != nil {
		return nil, err
	}
	return d.decodeRawMessageList(raws, "/messages")
}

// DecodeReader reads, validates, and decodes one A2UI message from r.
//
// DecodeReader rejects payloads larger than the configured limit with an error
// wrapping ErrMessageTooLarge.
func (d *Decoder[E]) DecodeReader(r io.Reader) (Message[E], error) {
	payload, err := d.readPayload(r)
	if err != nil {
		return Message[E]{}, err
	}
	return d.Decode(payload)
}

// DecodeListReader reads, validates, and decodes one A2UI message list from r.
//
// DecodeListReader applies both WithMaxMessageBytes and WithMaxMessages.
func (d *Decoder[E]) DecodeListReader(r io.Reader) ([]Message[E], error) {
	payload, err := d.readPayload(r)
	if err != nil {
		return nil, err
	}
	return d.DecodeList(payload)
}

// DecodeWrapperReader reads, validates, and decodes one wrapped A2UI message
// list from r.
//
// DecodeWrapperReader applies both WithMaxMessageBytes and WithMaxMessages.
func (d *Decoder[E]) DecodeWrapperReader(r io.Reader) ([]Message[E], error) {
	payload, err := d.readPayload(r)
	if err != nil {
		return nil, err
	}
	return d.DecodeWrapper(payload)
}

// Decode uses a default Decoder that accepts only Version091.
func Decode[E any](payload []byte) (Message[E], error) {
	return NewDecoder[E]().Decode(payload)
}

// DecodeList uses a default Decoder that accepts only Version091.
func DecodeList[E any](payload []byte) ([]Message[E], error) {
	return NewDecoder[E]().DecodeList(payload)
}

// DecodeWrapper uses a default Decoder that accepts only Version091.
func DecodeWrapper[E any](payload []byte) ([]Message[E], error) {
	return NewDecoder[E]().DecodeWrapper(payload)
}

// DecodeListReader uses a default Decoder that accepts only Version091.
func DecodeListReader[E any](r io.Reader) ([]Message[E], error) {
	return NewDecoder[E]().DecodeListReader(r)
}

// DecodeWrapperReader uses a default Decoder that accepts only Version091.
func DecodeWrapperReader[E any](r io.Reader) ([]Message[E], error) {
	return NewDecoder[E]().DecodeWrapperReader(r)
}

func (d *Decoder[E]) readPayload(r io.Reader) ([]byte, error) {
	limited := io.LimitReader(r, d.maxBytes+1)
	payload, err := io.ReadAll(limited)
	if err != nil {
		return nil, &DecodeError{Stage: "read", Err: err}
	}
	if int64(len(payload)) > d.maxBytes {
		return nil, &DecodeError{
			Stage: "read",
			Err:   fmt.Errorf("%w: exceeds %d bytes", ErrMessageTooLarge, d.maxBytes),
		}
	}
	return payload, nil
}

func (d *Decoder[E]) decodeRawMessageList(raws []json.RawMessage, prefix string) ([]Message[E], error) {
	messages := make([]Message[E], 0, len(raws))
	for i, raw := range raws {
		msg, err := d.Decode(raw)
		if err != nil {
			return nil, prefixValidationPath(err, joinJSONPointer(prefix, fmt.Sprintf("/%d", i)))
		}
		messages = append(messages, msg)
	}
	return messages, nil
}

func decodeAction[E any](version Version, raw json.RawMessage) (Action[E], error) {
	var fields map[string]json.RawMessage
	if err := decodeObject(raw, &fields); err != nil {
		return Action[E]{}, invalid("/action", "expected object")
	}

	required := []string{"name", "surfaceId", "sourceComponentId", "timestamp", "context"}
	for _, key := range required {
		if _, ok := fields[key]; !ok {
			return Action[E]{}, invalid("/action/"+key, "required property is missing")
		}
	}

	var wire struct {
		Name              ActionName
		SurfaceID         SurfaceID
		SourceComponentID ComponentID
		Timestamp         string
	}

	if err := decodeString(fields["name"], &wire.Name); err != nil {
		return Action[E]{}, invalid("/action/name", "expected string")
	}
	if err := decodeString(fields["surfaceId"], &wire.SurfaceID); err != nil {
		return Action[E]{}, invalid("/action/surfaceId", "expected string")
	}
	if err := decodeString(fields["sourceComponentId"], &wire.SourceComponentID); err != nil {
		return Action[E]{}, invalid("/action/sourceComponentId", "expected string")
	}
	if err := decodeString(fields["timestamp"], &wire.Timestamp); err != nil {
		return Action[E]{}, invalid("/action/timestamp", "expected string")
	}

	ts, err := time.Parse(time.RFC3339Nano, wire.Timestamp)
	if err != nil {
		return Action[E]{}, invalid("/action/timestamp", "expected RFC3339 date-time")
	}

	var contextObject map[string]json.RawMessage
	if err := decodeObject(fields["context"], &contextObject); err != nil {
		return Action[E]{}, invalid("/action/context", "expected object")
	}

	extensions, err := decodeExtensions[E](fields)
	if err != nil {
		return Action[E]{}, invalid("/action", "invalid extensions")
	}

	return Action[E]{
		Name:              wire.Name,
		SurfaceID:         wire.SurfaceID,
		SourceComponentID: wire.SourceComponentID,
		Timestamp:         ts,
		Context:           newContext(fields["context"]),
		Extensions:        extensions,
		version:           version,
	}, nil
}

func decodeClientError[E any](version Version, raw json.RawMessage) (ClientError[E], error) {
	var fields map[string]json.RawMessage
	if err := decodeObject(raw, &fields); err != nil {
		return ClientError[E]{}, invalid("/error", "expected object")
	}

	for _, key := range []string{"code", "surfaceId", "message"} {
		if _, ok := fields[key]; !ok {
			return ClientError[E]{}, invalid("/error/"+key, "required property is missing")
		}
	}

	var out ClientError[E]
	out.version = version

	if err := decodeString(fields["surfaceId"], &out.SurfaceID); err != nil {
		return ClientError[E]{}, invalid("/error/surfaceId", "expected string")
	}
	if err := decodeString(fields["message"], &out.Message); err != nil {
		return ClientError[E]{}, invalid("/error/message", "expected string")
	}

	out.RawCode = append(json.RawMessage(nil), fields["code"]...)
	if err := json.Unmarshal(fields["code"], &out.Code); err != nil {
		// The upstream generic-error branch does not constrain code to string.
		// Preserve schema-valid non-string values as compact JSON for logging/API
		// ergonomics while retaining RawCode for exact inspection.
		var compact bytes.Buffer
		if err := json.Compact(&compact, fields["code"]); err != nil {
			return ClientError[E]{}, invalid("/error/code", "invalid JSON value")
		}
		out.Code = compact.String()
	}

	if out.Code == "VALIDATION_FAILED" {
		rawPath, ok := fields["path"]
		if !ok {
			return ClientError[E]{}, invalid("/error/path", "required property is missing")
		}
		if err := decodeString(rawPath, &out.Path); err != nil {
			return ClientError[E]{}, invalid("/error/path", "expected string")
		}
		// Upstream validation-failed branch has additionalProperties=false.
		if len(fields) != 4 {
			return ClientError[E]{}, invalid("/error", "VALIDATION_FAILED does not allow extra properties")
		}
		return out, nil
	}

	// Generic-error branch has additionalProperties=true. Preserve them.
	out.Extra = make(map[string]json.RawMessage)
	for key, value := range fields {
		switch key {
		case "code", "surfaceId", "message":
			continue
		default:
			out.Extra[key] = append(json.RawMessage(nil), value...)
		}
	}
	if len(out.Extra) == 0 {
		out.Extra = nil
	}
	return out, nil
}

func decodeExtensions[E any](fields map[string]json.RawMessage) (E, error) {
	var out E
	if _, ok := any(out).(NoExtensions); ok {
		return out, nil
	}

	extensions := make(map[string]json.RawMessage)
	for key, value := range fields {
		switch key {
		case "name", "surfaceId", "sourceComponentId", "timestamp", "context":
			continue
		default:
			extensions[key] = append(json.RawMessage(nil), value...)
		}
	}
	if len(extensions) == 0 {
		return out, nil
	}

	if raw, ok := any(&out).(*Extensions); ok {
		*raw = Extensions(extensions)
		return out, nil
	}

	raw, err := json.Marshal(extensions)
	if err != nil {
		return out, err
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return out, fmt.Errorf("multiple JSON values")
		}
		return out, err
	}
	return out, nil
}

func decodeObject(raw []byte, dst *map[string]json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Ensure the input is a JSON object. "null" decodes to nil map without error.
	if *dst == nil {
		return fmt.Errorf("expected object")
	}
	if dec.More() {
		return fmt.Errorf("multiple JSON values")
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return nil
}

func decodeMessageArray(raw []byte, maxMessages int) ([]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	token, err := dec.Token()
	if err != nil {
		return nil, &DecodeError{Stage: "parse JSON", Err: err}
	}

	start, ok := token.(json.Delim)
	if !ok || start != '[' {
		return nil, invalid("/", "expected array")
	}

	raws := make([]json.RawMessage, 0)
	for dec.More() {
		if len(raws) >= maxMessages {
			return nil, tooManyMessages(maxMessages)
		}
		var msg json.RawMessage
		if err := dec.Decode(&msg); err != nil {
			return nil, &DecodeError{Stage: "parse JSON", Err: err}
		}
		raws = append(raws, msg)
	}

	token, err = dec.Token()
	if err != nil {
		return nil, &DecodeError{Stage: "parse JSON", Err: err}
	}
	end, ok := token.(json.Delim)
	if !ok || end != ']' {
		return nil, &DecodeError{Stage: "parse JSON", Err: fmt.Errorf("expected array end")}
	}

	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, &DecodeError{Stage: "parse JSON", Err: fmt.Errorf("multiple JSON values")}
		}
		return nil, &DecodeError{Stage: "parse JSON", Err: err}
	}
	return raws, nil
}

func decodeWrapperMessages(payload []byte) (json.RawMessage, error) {
	var root map[string]json.RawMessage
	if err := decodeObject(payload, &root); err != nil {
		return nil, &DecodeError{Stage: "parse JSON", Err: err}
	}

	if len(root) != 1 {
		return nil, invalid("/", "expected exactly 1 wrapper property")
	}

	rawMessages, ok := root["messages"]
	if !ok {
		return nil, invalid("/messages", "required property is missing")
	}
	return rawMessages, nil
}

func decodeString[T ~string](raw json.RawMessage, dst *T) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	*dst = T(s)
	return nil
}

func invalid(path, message string) error {
	return &DecodeError{
		Stage: "schema validation",
		Err: &ValidationError{
			Path:    path,
			Message: message,
		},
	}
}
