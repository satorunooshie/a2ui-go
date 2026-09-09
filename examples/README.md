# Examples

Run each example with `go run`:

```bash
go run ./examples/typed_action
go run ./examples/raw_extensions
go run ./examples/client_error_handler
go run ./examples/http_adapter
```

## typed_action

Shows the usual typed action dispatch path:

- choose a typed action extension struct
- register a typed context handler on `Mux`
- process one A2UI action payload

## raw_extensions

Uses `a2ui.Extensions` to preserve action extension fields as
`map[string]json.RawMessage`.

## client_error_handler

Registers an A2UI client error handler and reads generic error extension fields.

## http_adapter

Shows one production-minded transport boundary. HTTP-specific method, media
type, and status mapping stays inside the adapter rather than the core package.
