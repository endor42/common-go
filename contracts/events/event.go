package events

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Event represents a domain event in the system.
type Event struct {
	// ID is a globally unique identifier for this event instance.
	// Format: UUID v4 (e.g., "550e8400-e29b-41d4-a716-446655440000")
	ID string

	// Name is the event name including version.
	// Format: {domain}.{action}.{version}
	// Examples: "user.created.v1", "organisation.updated.v2"
	Name string

	// Payload is the event data (untyped, JSON-serializable).
	// Each event defines its own payload structure.
	// No validation at the event dispatcher level.
	Payload interface{}

	// Metadata contains event metadata.
	Metadata Metadata

	// ackFunc is an internal function to acknowledge message processing.
	// Set by adapter when delivering event, called by listener after processing.
	ackFunc func(ctx context.Context) error

	// nackFunc is an internal function to negatively acknowledge message processing.
	// Set by adapter when delivering event, called by listener on processing failure.
	nackFunc func(ctx context.Context) error
}

// Metadata contains event metadata.
type Metadata struct {
	// Timestamp is when the event was created (UTC).
	Timestamp time.Time

	// CorrelationID tracks related events across services.
	// Format: UUID v4
	// Use same CorrelationID for events triggered by the same request.
	CorrelationID string

	// Source identifies the service/component that created the event.
	// Format: "{service}.{component}"
	// Examples: "iam.users.handler", "notifications.email.worker"
	Source string

	// Version is the event schema version.
	// Extracted from Name for convenience.
	// Example: "v1", "v2"
	Version string

	// CausationID is the ID of the event that caused this event (optional).
	// Used for event chain tracking.
	CausationID string

	// Tags is an optional list of labels attached to the event.
	// Consumers can use tags to drive side effects such as cache invalidation.
	// Example: ["subject"], ["organisation"]
	Tags []string
}

// NewEvent creates a new event with auto-generated ID and metadata.
func NewEvent(name string, payload interface{}) *Event {
	return &Event{
		ID:      uuid.NewString(),
		Name:    name,
		Payload: payload,
		Metadata: Metadata{
			Timestamp:     time.Now().UTC(),
			CorrelationID: "",
			Source:        "",
			Version:       extractVersion(name),
			CausationID:   "",
			Tags:          []string{},
		},
	}
}

// WithCorrelationID sets the correlation ID.
func (e *Event) WithCorrelationID(id string) *Event {
	e.Metadata.CorrelationID = id
	return e
}

// WithSource sets the source.
func (e *Event) WithSource(source string) *Event {
	e.Metadata.Source = source
	return e
}

// WithCausationID sets the causation ID.
func (e *Event) WithCausationID(id string) *Event {
	e.Metadata.CausationID = id
	return e
}

// WithTags sets the tags on the event metadata.
// Tags are used by consumers to drive side effects such as cache invalidation.
// A nil slice is normalised to an empty slice to preserve the never-nil invariant.
// Example: event.WithTags([]string{"subject"})
func (e *Event) WithTags(tags []string) *Event {
	if tags == nil {
		tags = []string{}
	}
	e.Metadata.Tags = tags
	return e
}

// GetName returns the event name.
func (e *Event) GetName() string {
	return e.Name
}

// GetPayload returns the event payload.
func (e *Event) GetPayload() interface{} {
	return e.Payload
}

// GetMetadata returns the event metadata.
func (e *Event) GetMetadata() Metadata {
	return e.Metadata
}

// GetVersion returns the event version.
func (e *Event) GetVersion() string {
	return e.Metadata.Version
}

// IsVersion checks if event matches a specific version.
func (e *Event) IsVersion(version string) bool {
	return e.Metadata.Version == version
}

// Ack acknowledges successful processing of the event.
// This is a no-op for adapters that don't support acknowledgment.
func (e *Event) Ack(ctx context.Context) error {
	if e.ackFunc != nil {
		return e.ackFunc(ctx)
	}
	return nil
}

// Nack negatively acknowledges processing of the event.
// This is a no-op for adapters that don't support acknowledgment.
func (e *Event) Nack(ctx context.Context) error {
	if e.nackFunc != nil {
		return e.nackFunc(ctx)
	}
	return nil
}

// SetAckFunc sets the acknowledgment function (internal use by adapters).
func (e *Event) SetAckFunc(ackFunc func(ctx context.Context) error) {
	e.ackFunc = ackFunc
}

// SetNackFunc sets the negative acknowledgment function (internal use by adapters).
func (e *Event) SetNackFunc(nackFunc func(ctx context.Context) error) {
	e.nackFunc = nackFunc
}

// extractVersion extracts version from event name.
// "user.created.v1" → "v1"
// "user.created" → "v1" (default)
func extractVersion(name string) string {
	parts := strings.Split(name, ".")
	if len(parts) >= 3 && strings.HasPrefix(parts[len(parts)-1], "v") {
		return parts[len(parts)-1]
	}
	return "v1" // Default to v1 if no version specified
}
