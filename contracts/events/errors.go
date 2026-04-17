package events

import "errors"

// Common errors for the event dispatcher system.
var (
	// ErrAdapterClosed is returned when attempting to use a closed adapter.
	ErrAdapterClosed = errors.New("adapter is closed")

	// ErrPublishTimeout is returned when event publishing times out.
	ErrPublishTimeout = errors.New("publish timeout")

	// ErrSerializationFailed is returned when event serialization fails.
	ErrSerializationFailed = errors.New("event serialization failed")

	// ErrConnectionFailed is returned when connection to transport fails.
	ErrConnectionFailed = errors.New("connection to transport failed")

	// ErrNoAdapters is returned when dispatcher has no registered adapters.
	ErrNoAdapters = errors.New("no adapters registered")

	// ErrSubscriberNotFound is returned when subscriber is not registered.
	ErrSubscriberNotFound = errors.New("subscriber not found")

	// ErrInvalidEventName is returned when event name format is invalid.
	ErrInvalidEventName = errors.New("invalid event name format")

	// ErrNilEvent is returned when event is nil.
	ErrNilEvent = errors.New("event cannot be nil")

	// ErrNilSubscriber is returned when subscriber is nil.
	ErrNilSubscriber = errors.New("subscriber cannot be nil")

	// ErrNilAdapter is returned when adapter is nil.
	ErrNilAdapter = errors.New("adapter cannot be nil")
)
