# a2ui-go

Transport-agnostic server-side A2UI primitives for Go.

- Target: A2UI v0.9.1 client-to-server and server-to-client messages, with optional v0.9 compatibility
- Package: `a2ui`
- Module: `github.com/satorunooshie/a2ui-go`
- Requires Go 1.27 or later

This is a proposed library shape, not an official A2UI project.

## What It Does

`a2ui-go` validates A2UI payloads against the bundled official JSON Schemas,
decodes client-to-server messages into stable Go types, routes actions by
`action.name`, and validates catalog-backed server-to-client messages.

It does not render A2UI, negotiate catalogs, keep a component tree, or assume
HTTP/A2A/MCP/AG-UI/SSE or WebSocket.

```text
transport adapter
  -> a2ui.Processor
  -> a2ui.Mux
  -> application handler
```

## Recommended Flows

Most applications should use the high-level flows below. The standalone
`Validate...` functions are useful at transport boundaries or in tests when you
only need to check conformance.

Register catalogs once during startup or capability negotiation:

```go
catalogs := a2ui.NewCatalogRegistry()
catalogID, err := catalogs.RegisterCatalog(catalogJSON)
if err != nil {
    return err
}

validator, err := a2ui.NewInboundValidator(catalogs)
if err != nil {
    return err
}
```

Use the returned `catalogID` when the application records which catalog belongs
to a surface.

### Inbound Action Handling

Inbound messages are client-to-server messages from an A2UI renderer. Decode or
process the payload first, then run application-owned checks, then dispatch to
your handler.

```text
transport payload
  -> Decode or Processor
  -> application auth/session checks
  -> optional InboundValidator with the app's surface snapshot
  -> Mux or application handler
```

```go
msg, err := a2ui.Decode[AppExtensions](payload)
if err != nil {
    return err
}

if action, ok := msg.Action(); ok {
    if err := requireSession(ctx, action.SurfaceID); err != nil {
        return err
    }

    snapshot, err := loadSurfaceSnapshot(ctx, action.SurfaceID)
    if err != nil {
        return err
    }

    if err := validator.ValidateAction(snapshot, a2ui.InboundActionFrom(action)); err != nil {
        return err
    }
}

return mux.HandleA2UI(ctx, msg)
```

`loadSurfaceSnapshot` and `requireSession` are application functions. This
package intentionally does not define a surface-store interface.

### Outbound Message Sending

Outbound messages are server-to-client messages sent to an A2UI renderer.
Register catalogs once, build the outbound payload in your application, validate
it against the catalog selected for the target surface, then send it through your
transport.

```text
application payload
  -> catalogID for the target surface
  -> CatalogRegistry.ValidateOutbound
  -> transport send
```

```go
catalogID := catalogIDForSurface(surfaceID)

payload := buildA2UIMessage(surfaceID)
if err := catalogs.ValidateOutbound(catalogID, payload); err != nil {
    return err
}

return sendA2UI(ctx, payload)
```

`catalogIDForSurface`, `buildA2UIMessage`, and `sendA2UI` are application
functions. This package validates the A2UI message; it does not manage surface
state or transport delivery.

### Metadata Handling

Capabilities and client data models live in transport metadata rather than the
main A2UI stream. Validate or decode them at the transport edge.

```go
if err := a2ui.ValidateClientCapabilities(clientCapabilities); err != nil {
    return err
}

model, err := a2ui.DecodeClientDataModel(clientDataModel)
if err != nil {
    return err
}
```

## Inbound Quick Start

```go
type AppExtensions struct {
    ActionID        string `json:"actionId"`
    SourceMessageID string `json:"sourceMessageId"`
}

type SubmitContext struct {
    OrderID string `json:"orderId"`
    Confirm bool   `json:"confirm"`
}

mux := a2ui.NewMux[AppExtensions]()

if err := mux.HandleTypedFunc("checkout.submit", func(
    ctx context.Context,
    action a2ui.TypedAction[SubmitContext, AppExtensions],
) error {
    return checkout.Submit(ctx, checkout.Command{
        OrderID:     action.Context.OrderID,
        Confirm:     action.Context.Confirm,
        SurfaceID:   string(action.SurfaceID),
        ComponentID: string(action.SourceComponentID),
        ActionID:    action.Extensions.ActionID,
    })
}); err != nil {
    return err
}

processor, err := a2ui.NewProcessor(mux)
if err != nil {
    return err
}

return processor.Process(ctx, payload)
```

For stream/body payloads:

```go
processor, err := a2ui.NewProcessor(
    mux,
    a2ui.WithMaxMessageBytes(1<<20),
    a2ui.WithMaxMessages(1024),
)
if err != nil {
    return err
}

return processor.ProcessReader(ctx, r)
```

For batched stream/body payloads:

```go
err := processor.ProcessListReader(ctx, r)
err = processor.ProcessWrapperReader(ctx, r)
```

## Message Types

Most applications should use `Processor` and `Mux`. For lower-level decode
control:

```go
msg, err := a2ui.Decode[a2ui.Extensions](payload)
if err != nil {
    return err
}

if action, ok := msg.Action(); ok {
    return handleAction(ctx, action)
}
if clientErr, ok := msg.ClientError(); ok {
    return handleClientError(ctx, clientErr)
}
```

For transports that carry multiple A2UI client-to-server messages in one
payload:

```go
msgs, err := a2ui.DecodeList[a2ui.Extensions](payload)
msgs, err = a2ui.DecodeWrapper[a2ui.Extensions](payload) // {"messages":[...]}
```

Processors can dispatch the same batch formats:

```go
err := processor.ProcessList(ctx, payload)
err = processor.ProcessWrapper(ctx, payload)
```

Batch processors continue after per-message failures and return
`*a2ui.MessageListError` after the whole list has been attempted.

## Extensions

A2UI defines `name`, `surfaceId`, `sourceComponentId`, `timestamp`, and
`context` as the required action envelope. Other action fields are host-owned
extensions.

Use an application struct for strict extension decoding:

```go
type AppExtensions struct {
    ActionID        string `json:"actionId"`
    SourceMessageID string `json:"sourceMessageId"`
}

mux := a2ui.NewMux[AppExtensions]()
```

Use `a2ui.Extensions` to preserve extension fields as
`map[string]json.RawMessage`, or `a2ui.NoExtensions` to ignore them.

## Client Data Model Metadata

When a transport includes A2UI client data model metadata, decode it before
passing application state to handlers:

```go
model, err := a2ui.DecodeClientDataModel(metadata)
if err != nil {
    return err
}

var checkout CheckoutData
if err := model.DecodeSurface("checkout", &checkout); err != nil {
    return err
}
```

## Capabilities Metadata

Validate capabilities when you accept or advertise A2UI metadata:

```go
if err := a2ui.ValidateClientCapabilities(clientCapabilities); err != nil {
    return err
}

if err := a2ui.ValidateServerCapabilities(serverCapabilities); err != nil {
    return err
}
```

## Outbound Validation

For server-to-client messages, use `ValidateServerMessage` for the base
`server_to_client.json` envelope. Use `CatalogRegistry.ValidateOutbound` when
the message should also be checked against the catalog selected for the surface.

```go
catalogs := a2ui.NewCatalogRegistry()
catalogID, err := catalogs.RegisterCatalog(catalogJSON)
if err != nil {
    return err
}

if err := catalogs.ValidateOutbound(catalogID, payload); err != nil {
    return err
}
```

For transports that batch server-to-client messages, validate the official
container shape first:

```go
err := a2ui.ValidateServerList(payload)
err = a2ui.ValidateServerWrapper(payload) // {"messages":[...]}
```

Catalog-aware validation is still per message because `updateComponents` carries
only `surfaceId`; the application decides which catalog belongs to that surface
and calls `ValidateOutbound` with that catalog ID.

## Catalog-Aware Inbound Validation

Use `CatalogRegistry` and `InboundValidator` when the server keeps the surface
snapshot it previously sent to the client. This validates that an inbound action
came from a known surface, a known component, and the server-side event declared
on that component. Surface lookup, authorization, replay protection, and
business-level context checks stay in the application.

```go
catalogs := a2ui.NewCatalogRegistry()
if _, err := catalogs.RegisterCatalog(catalogJSON); err != nil {
    return err
}

validator, err := a2ui.NewInboundValidator(catalogs)
if err != nil {
    return err
}

msg, err := a2ui.Decode[AppExtensions](payload)
if err != nil {
    return err
}

if action, ok := msg.Action(); ok {
    snapshot, err := loadSurfaceSnapshot(ctx, action.SurfaceID)
    if err != nil {
        return err
    }
    if err := validator.ValidateAction(snapshot, a2ui.InboundActionFrom(action)); err != nil {
        return err
    }
}

return mux.HandleA2UI(ctx, msg)
```

## Compliance Boundary

The bundled schemas track the official A2UI v0.9.1 JSON schema set. This package
exposes validation entry points for client capabilities, server capabilities,
client data model metadata, client-to-server messages, and server-to-client
messages, including list and wrapper forms.

Stateful protocol rules remain outside this package: transport envelopes,
catalog negotiation, authorization, replay protection, surface lifecycle order,
and cross-message component-tree checks such as when the `root` component becomes
available. Keep those in the application layer that already owns session and
surface state.

## Transport Adapters

Adapters extract one A2UI payload from the transport, attach transport state to
`context.Context`, call `Processor`, then map errors to the transport response
model.

Useful errors:

- `ErrInvalidMessage`
- `ErrInvalidCatalog`
- `ErrUnknownCatalog`
- `ErrInvalidComponent`
- `ErrInvalidTheme`
- `ErrInvalidAction`
- `ErrUnsupportedVersion`
- `ErrMessageTooLarge`
- `ErrTooManyMessages`
- `ErrMessageListFailed`
- `ErrInvalidActionContext`
- `ErrUnhandledAction`

See `examples/http_adapter` for one HTTP mapping.

## Examples

```bash
go run ./examples/typed_action
go run ./examples/raw_extensions
go run ./examples/client_error_handler
go run ./examples/http_adapter
```

## Development

Refresh the bundled schema:

```bash
./scripts/update-schema.sh
go test ./...
```

## License

MIT
