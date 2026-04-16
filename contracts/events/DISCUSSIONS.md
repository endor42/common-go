# Event Dispatcher System - Design Discussions

This document captures our detailed design discussions and decisions.

---

## Discussion 1: Event Payload Structure

**Date:** 2026-04-16  
**Status:** ✅ Decided

### Decision: Concrete Event Type

**Agreed Structure:**

```go
// Event represents a domain event in the system
type Event struct {
    // ID is a globally unique identifier for this event instance
    // Format: UUID v4 (e.g., "550e8400-e29b-41d4-a716-446655440000")
    ID string
    
    // Name is the event name including version
    // Format: {domain}.{action}.{version}
    // Examples: "user.created.v1", "organisation.updated.v2"
    Name string
    
    // Payload is the event data (untyped, JSON-serializable)
    // Each event defines its own payload structure
    // No validation at the event dispatcher level
    Payload interface{}
    
    // Metadata contains event metadata
    Metadata Metadata
}

// Metadata contains event metadata
type Metadata struct {
    // Timestamp is when the event was created (UTC)
    Timestamp time.Time
    
    // CorrelationID tracks related events across services
    // Format: UUID v4
    // Use same CorrelationID for events triggered by the same request
    CorrelationID string
    
    // Source identifies the service/component that created the event
    // Format: "{service}.{component}"
    // Examples: "iam.users.handler", "notifications.email.worker"
    Source string
    
    // Version is the event schema version
    // Extracted from Name for convenience
    // Example: "v1", "v2"
    Version string
    
    // CausationID is the ID of the event that caused this event (optional)
    // Used for event chain tracking
    // Example: If user.created.v1 triggers profile.created.v1, 
    //          profile.created.v1.CausationID = user.created.v1.ID
    CausationID string
}
```

### Rationale

#### ✅ Why Concrete Type?

1. **Type Safety**: Compile-time checks, better IDE support
2. **Clear Contract**: Everyone knows what fields exist
3. **Easier Testing**: Mock/stub creation is straightforward
4. **Documentation**: Self-documenting code
5. **Performance**: No reflection needed
6. **Serialization**: Consistent JSON structure

#### ✅ Why No Payload Validation?

1. **Flexibility**: Each subscriber validates what it needs
2. **Loose Coupling**: Subscribers aren't forced to agree on schema
3. **Evolution**: Easy to add fields without breaking
4. **Performance**: No validation overhead in dispatcher
5. **Responsibility**: Subscribers own their validation logic

**Note:** Subscribers SHOULD validate payloads they consume. Event dispatcher just routes.

#### ✅ Versioning Strategy: Kubernetes-Style

**Format:** `{domain}.{action}.{version}`

**Examples:**
- `user.created.v1`
- `user.updated.v2`
- `organisation.deleted.v1`
- `payment.processed.v3`

**Benefits:**

1. **Explicit Version in Name**: Pattern matching works naturally
   - Subscribe to `user.created.v1` (specific version)
   - Subscribe to `user.created.*` (all versions)
   - Subscribe to `user.*.v1` (all v1 user events)
   - Subscribe to `*.created.v1` (all v1 created events)

2. **Backward Compatibility**: Old subscribers continue working
   - v1 subscriber ignores v2 events
   - v2 subscriber can handle both v1 and v2

3. **Clear Deprecation**: Easy to identify old versions
   - Search codebase for `.v1` to find old subscribers
   - Metrics show which versions are in use

4. **Kubernetes Alignment**: Familiar pattern for k8s users

**Version Lifecycle:**

```
v1 (stable) → v2 (beta) → v1 (deprecated) → v1 (removed)
             ↓
             Both v1 and v2 coexist
             ↓
             Migrate subscribers from v1 to v2
             ↓
             Remove v1 support
```

### Event ID: Globally Unique

**Format:** UUID v4

**Purpose:**
- Deduplication (if event received multiple times)
- Event tracking and debugging
- Event sourcing / audit trail
- Correlation with logs

**Generation:** 
- Created by dispatcher when `NewEvent()` is called
- Immutable once created

### Metadata Fields

#### Timestamp
- **UTC always**: No timezone confusion
- **Set by dispatcher**: Consistent timing
- **Immutable**: Can't be changed after creation

#### CorrelationID
- **Tracks request chain**: Same ID across all events from one request
- **Format**: UUID v4
- **Usage**: 
  ```go
  // HTTP request generates CorrelationID
  correlationID := c.GetHeader("X-Correlation-ID")
  if correlationID == "" {
      correlationID = uuid.NewString()
  }
  
  // All events from this request use same CorrelationID
  event := events.NewEvent("user.created.v1", payload)
  event.Metadata.CorrelationID = correlationID
  ```

#### Source
- **Identifies origin**: Which service/component created event
- **Format**: `{service}.{component}.{subcomponent}`
- **Examples**:
  - `iam.users.handler` - IAM service, users handler
  - `notifications.email.worker` - Notifications service, email worker
  - `billing.subscriptions.cron` - Billing service, subscriptions cron job

#### CausationID (Optional)
- **Event Chain Tracking**: Links cause → effect
- **Example**:
  ```
  Event 1: user.created.v1 (ID: abc-123)
  Event 2: profile.created.v1 (ID: def-456, CausationID: abc-123)
  Event 3: email.sent.v1 (ID: ghi-789, CausationID: abc-123)
  ```
- **Use Case**: Debugging, audit trail, event sourcing

---

## Payload Examples

### Example 1: user.created.v1

```go
event := events.NewEvent("user.created.v1", map[string]interface{}{
    "user_id":      "usr_123abc",
    "email":        "john@example.com",
    "organisation": "org_456def",
    "first_name":   "John",
    "last_name":    "Doe",
})

// Event structure:
// {
//   "id": "550e8400-e29b-41d4-a716-446655440000",
//   "name": "user.created.v1",
//   "payload": {
//     "user_id": "usr_123abc",
//     "email": "john@example.com",
//     "organisation": "org_456def",
//     "first_name": "John",
//     "last_name": "Doe"
//   },
//   "metadata": {
//     "timestamp": "2026-04-16T10:30:00Z",
//     "correlation_id": "cor_789xyz",
//     "source": "iam.users.handler",
//     "version": "v1",
//     "causation_id": ""
//   }
// }
```

### Example 2: user.created.v2 (Evolved Schema)

```go
// v2 adds new optional fields without breaking v1 subscribers
event := events.NewEvent("user.created.v2", map[string]interface{}{
    // v1 fields (backward compatible)
    "user_id":      "usr_123abc",
    "email":        "john@example.com",
    "organisation": "org_456def",
    "first_name":   "John",
    "last_name":    "Doe",

    // v2 additions
    "phone":        "+1-555-0123",
    "timezone":     "America/New_York",
    "locale":       "en_US",
    "referrer_id":  "usr_999zzz",
})
```

**Subscriber Compatibility:**

```go
// Old subscriber - only handles v1
func (s *EmailSubscriber) GetSubscribedEvents() []string {
    return []string{"user.created.v1"}
}
// Result: Ignores v2 events, continues working

// New subscriber - handles both
func (s *EmailSubscriber) GetSubscribedEvents() []string {
    return []string{"user.created.*"}
}
// Result: Receives both v1 and v2, handles appropriately

// New subscriber - only v2
func (s *AnalyticsSubscriber) GetSubscribedEvents() []string {
    return []string{"user.created.v2"}
}
// Result: Only processes v2 events with new fields
```

### Example 3: organisation.updated.v1

```go
event := events.NewEvent("organisation.updated.v1", map[string]interface{}{
    "organisation_id": "org_456def",
    "updated_by":      "usr_123abc",
    "changes": map[string]interface{}{
        "name": map[string]interface{}{
            "old": "ACME Corp",
            "new": "ACME Corporation",
        },
        "settings": map[string]interface{}{
            "old": map[string]interface{}{"feature_x": false},
            "new": map[string]interface{}{"feature_x": true, "feature_y": true},
        },
    },
})
```

---

## Pattern Matching with Versioned Events

### Pattern: Exact Version

**Pattern:** `user.created.v1`
**Matches:**
- ✅ `user.created.v1`
- ❌ `user.created.v2`
- ❌ `user.updated.v1`

**Use Case:** Subscriber only handles specific version

### Pattern: All Versions of Event

**Pattern:** `user.created.*`
**Matches:**
- ✅ `user.created.v1`
- ✅ `user.created.v2`
- ✅ `user.created.v3`
- ❌ `user.updated.v1`

**Use Case:** Subscriber handles all versions (with version detection in code)

### Pattern: All Actions for Domain + Version

**Pattern:** `user.*.v1`
**Matches:**
- ✅ `user.created.v1`
- ✅ `user.updated.v1`
- ✅ `user.deleted.v1`
- ❌ `user.created.v2`
- ❌ `organisation.created.v1`

**Use Case:** Subscriber handles all v1 user events

### Pattern: All Domains for Action + Version

**Pattern:** `*.created.v1`
**Matches:**
- ✅ `user.created.v1`
- ✅ `organisation.created.v1`
- ✅ `profile.created.v1`
- ❌ `user.created.v2`
- ❌ `user.updated.v1`

**Use Case:** Audit log for all v1 creation events

### Pattern: Catch-All

**Pattern:** `*`
**Matches:** Everything
**Use Case:** Global audit, monitoring, debugging (use sparingly!)

---

## Helper Functions

### NewEvent Constructor

```go
// NewEvent creates a new event with auto-generated ID and metadata
func NewEvent(name string, payload interface{}) *Event {
    return &Event{
        ID:      uuid.NewString(),
        Name:    name,
        Payload: payload,
        Metadata: Metadata{
            Timestamp:     time.Now().UTC(),
            CorrelationID: "", // Set by caller if needed
            Source:        "", // Set by caller
            Version:       extractVersion(name),
            CausationID:   "", // Set by caller if needed
        },
    }
}

// extractVersion extracts version from event name
// "user.created.v1" → "v1"
func extractVersion(name string) string {
    parts := strings.Split(name, ".")
    if len(parts) >= 3 && strings.HasPrefix(parts[len(parts)-1], "v") {
        return parts[len(parts)-1]
    }
    return "v1" // Default to v1 if no version specified
}
```

### WithCorrelationID

```go
// WithCorrelationID sets the correlation ID
func (e *Event) WithCorrelationID(id string) *Event {
    e.Metadata.CorrelationID = id
    return e
}

// Usage:
event := events.NewEvent("user.created.v1", payload).
    WithCorrelationID(correlationID).
    WithSource("iam.users.handler")
```

### GetVersion Helper

```go
// GetVersion returns the event version
func (e *Event) GetVersion() string {
    return e.Metadata.Version
}

// IsVersion checks if event matches a version
func (e *Event) IsVersion(version string) bool {
    return e.Metadata.Version == version
}

// Usage in subscriber:
func (s *Subscriber) Handle(event Event) error {
    if event.IsVersion("v2") {
        // Handle v2 specific logic
    } else {
        // Handle v1 logic
    }
}
```

---

## Event Naming Convention

### Format

```
{domain}.{action}.{version}
```

**Components:**
- **domain**: Lowercase, singular noun (user, organisation, payment, profile)
- **action**: Lowercase, past tense verb (created, updated, deleted, verified, failed)
- **version**: "v" + number (v1, v2, v3, ...)

### Valid Examples

✅ `user.created.v1`
✅ `organisation.updated.v2`
✅ `payment.processed.v1`
✅ `email.sent.v1`
✅ `profile.verified.v1`
✅ `subscription.cancelled.v1`

### Invalid Examples

❌ `UserCreated.v1` - Use lowercase
❌ `user.create.v1` - Use past tense (created)
❌ `users.created.v1` - Use singular (user)
❌ `user.created` - Always include version
❌ `user.created.1` - Use "v" prefix (v1)

---

## Migration Strategy: v1 → v2

### Step 1: Deploy v2 Events (Parallel)

```go
// Producer starts emitting BOTH v1 and v2
dispatcher.Dispatch(events.NewEvent("user.created.v1", payloadV1))
dispatcher.Dispatch(events.NewEvent("user.created.v2", payloadV2))
```

### Step 2: Migrate Subscribers

```go
// Old subscriber (v1 only)
func (s *Subscriber) GetSubscribedEvents() []string {
    return []string{"user.created.v1"}
}

// Update to handle both
func (s *Subscriber) GetSubscribedEvents() []string {
    return []string{"user.created.*"}
}

func (s *Subscriber) Handle(event Event) error {
    if event.IsVersion("v2") {
        return s.handleV2(event)
    }
    return s.handleV1(event)
}
```

### Step 3: Monitor Metrics

```promql
# Track v1 usage
sum(events_dispatched_total{event_name="user.created.v1"}) by (source)

# Track v2 adoption
sum(events_dispatched_total{event_name="user.created.v2"}) by (source)
```

### Step 4: Deprecate v1

```go
// Stop emitting v1 once all subscribers migrated
dispatcher.Dispatch(events.NewEvent("user.created.v2", payloadV2))
// Remove: dispatcher.Dispatch(events.NewEvent("user.created.v1", payloadV1))
```

---

## Summary of Decisions

### ✅ Event Structure: Concrete Type

- **ID**: UUID v4 (globally unique)
- **Name**: `{domain}.{action}.{version}` format
- **Payload**: `interface{}` (no validation)
- **Metadata**: Timestamp, CorrelationID, Source, Version, CausationID

### ✅ No Payload Validation at Dispatcher Level

- Subscribers validate what they need
- Flexibility and loose coupling
- Performance benefit

### ✅ Versioning: Kubernetes-Style

- Format: `user.created.v1`, `user.updated.v2`
- Explicit version in event name
- Pattern matching works naturally
- Clear migration path

### ✅ Metadata Fields

- **CorrelationID**: Track request chains
- **CausationID**: Track event chains
- **Source**: Identify event origin
- **Version**: Extracted from name

---

**Status:** ✅ Event payload structure decided and documented
**Next Discussion:** Error handling, retries, and Dead Letter Queue

