# HTTP adapter example

This example keeps HTTP at the boundary. The core `a2ui` package still sees
only `context.Context` plus one A2UI message stream.

The example maps transport concerns before calling `Processor.ProcessReader`:

- non-`POST` request: `405 Method Not Allowed` with `Allow: POST`
- wrong `Content-Type`: `415 Unsupported Media Type`
- message exceeds `WithMaxMessageBytes`: `413 Payload Too Large`
- malformed JSON, schema validation failure, or unsupported A2UI version:
  `400 Bad Request`
- valid A2UI action with no registered route: `404 Not Found`
- application handler failure: `500 Internal Server Error`, unless the
  application maps its own domain errors more specifically
- successful action/error processing: `202 Accepted` for event-style handling,
  or `204 No Content` when fully processed synchronously
