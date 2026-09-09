// Package a2ui provides transport-agnostic, server-side primitives for
// receiving, dispatching, and validating A2UI messages.
//
// The package intentionally exposes stable Go domain types rather than
// JSON-Schema-generated wire types.
//
// Inbound client-to-server payloads usually enter through Decode or Processor.
// Those APIs validate the official client-to-server envelope before returning a
// Message containing either an Action or a ClientError. Mux can then dispatch
// decoded actions by Action.Name.
//
// Outbound server-to-client payloads should be checked with
// CatalogRegistry.ValidateOutbound before they are sent. Register the catalogs
// your application can emit, choose the catalog ID associated with the target
// surface, then validate the payload against that catalog.
//
// Capabilities and client data models are transport metadata, not handler
// messages. Validate capabilities at the transport edge and use
// DecodeClientDataModel when a client sends A2UI data model metadata.
//
// The package does not render A2UI, negotiate catalogs, store surfaces, enforce
// authorization, manage replay protection, or reconcile data model updates.
// Applications keep that state and policy, and pass the relevant payloads or
// snapshots into this package when validation or dispatch is needed.
package a2ui
