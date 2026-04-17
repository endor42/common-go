package events

// Subscriber defines the interface for event handlers.
//
// Subscribers register for specific event patterns and process
// matching events when they arrive.
//
// Pattern examples:
//   - "user.created.v1" - Exact match
//   - "user.*" - Prefix wildcard (all user events)
//   - "*.created.v1" - Suffix wildcard (all v1 created events)
//   - "*" - All events (use sparingly)
type Subscriber interface {
	// GetSubscribedEvents returns the event patterns this subscriber handles.
	//
	// Returns:
	//   - []string: List of event patterns
	//
	// Examples:
	//   - []string{"user.created.v1"} - Exact match
	//   - []string{"user.*", "profile.updated.v1"} - Multiple patterns
	GetSubscribedEvents() []string

	// Handle processes an event.
	//
	// Parameters:
	//   - event: The event to process
	//
	// Returns:
	//   - error: Non-nil if processing failed
	//
	// Behavior:
	//   - Should return quickly (avoid long blocking operations)
	//   - Should validate event payload before processing
	//   - Should return error if processing fails
	//   - Errors are logged and event is not ACKed (adapter will retry)
	Handle(event *Event) error
}
