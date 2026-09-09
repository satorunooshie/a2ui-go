package a2ui

// Version is an A2UI protocol version string from the message envelope.
type Version string

const (
	// Version09 is the v0.9 protocol version.
	Version09 Version = "v0.9"

	// Version091 is the v0.9.1 protocol version.
	Version091 Version = "v0.9.1"

	// MIMEType is the media type used for A2UI payloads.
	MIMEType = "application/a2ui+json"
)
