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

---

## Discussion 2: Implementation Phases (Revised)

**Date:** 2026-04-16
**Status:** ✅ Decided

### Decision: Reorder Phases - Complete Core Before Additional Adapters

**Revised Implementation Plan:**

#### Phase 1: Core Interfaces & Memory Adapter (Week 1)
- ✅ Define all core interfaces
- ✅ Implement Event struct with ID, Name, Payload, Metadata
- ✅ Implement EventDispatcher
- ✅ Implement EventListener
- ✅ Implement EventRouter with pattern matching (including version patterns)
- ✅ Implement MemoryAdapter (for testing/local dev)
- ✅ Write comprehensive unit tests
- ✅ Pattern matching tests (especially version patterns)

**Deliverable:** Fully working event system with in-memory transport

#### Phase 2: Redis Stream Adapter (Week 2)
- ✅ Implement RedisStreamAdapter (persistent, ACK-based)
- ✅ Consumer groups for load balancing
- ✅ Message acknowledgment (ACK/NACK)
- ✅ Connection pooling
- ✅ Error handling and reconnection
- ✅ Integration tests with real Redis

**Deliverable:** Production-ready Redis Stream adapter with persistence

#### Phase 3: Metrics & Observability (Week 3)
- ✅ Prometheus metrics for dispatcher and listeners
- ✅ Correlation ID propagation
- ✅ Logging hooks and structured logging
- ✅ Performance benchmarks
- ✅ Metrics dashboards examples

**Deliverable:** Full observability for event system

#### Phase 4: Documentation & Examples (Week 4)
- ✅ Complete README with quick start
- ✅ Usage examples for all adapters
- ✅ Integration guide for IAM service
- ✅ Best practices documentation
- ✅ Troubleshooting guide

**Deliverable:** Production-ready documentation

#### Phase 5: Google PubSub Adapter (Week 5+)
- ✅ Implement PubSubAdapter (when needed)
- ✅ Message acknowledgment
- ✅ Error handling
- ✅ Integration tests with PubSub emulator

**Deliverable:** Cloud-native adapter for multi-region deployments

### Rationale

**Why reorder?**

1. **Working Implementation First**: Phases 3 & 4 (metrics + docs) should come before Phase 5 (PubSub)
2. **Production Ready Sooner**: After Phase 4, we have a production-ready system with Redis Streams
3. **Better Testing**: Metrics and docs help us validate the Redis adapter thoroughly
4. **Incremental Value**: Don't need PubSub until we scale to multi-region
5. **Clear Milestone**: Phase 1-4 = "Version 1.0 Complete"

**Adapter Priority:**
1. **MemoryAdapter** (Phase 1) - Testing, local dev
2. **RedisStreamAdapter** (Phase 2) - Production (single region)
3. **PubSubAdapter** (Phase 5) - Production (multi-region, when needed)

---

## Discussion 3: Error Handling Strategy

**Date:** 2026-04-16
**Status:** ✅ Decided

### Decision: Simple Error Handling - Log and Move On

**Strategy:** Keep error handling minimal at the dispatcher/listener level. Rely on adapter-level retry mechanisms.

### Dispatcher Error Handling

When `adapter.Publish()` fails:

```go
// EventDispatcher.Dispatch implementation
func (d *Dispatcher) Dispatch(event Event) error {
    var lastErr error

    // Try all registered adapters
    for _, adapter := range d.adapters {
        if err := adapter.Publish(event); err != nil {
            // Log error
            log.Errorf("Failed to publish event %s via %T: %v",
                event.Name, adapter, err)

            // Emit metric
            metrics.EventDispatchFailed.WithLabelValues(
                event.Name,
                adapterName(adapter),
            ).Inc()

            lastErr = err
            continue // Try next adapter
        }

        // Success - emit metric
        metrics.EventDispatched.WithLabelValues(
            event.Name,
            adapterName(adapter),
        ).Inc()
    }

    // Return last error (if all failed) or nil (if at least one succeeded)
    return lastErr
}
```

**Behavior:**
- Log the error
- Emit failure metric
- Try next adapter (if multiple)
- Return error to caller
- **No retries** - caller decides if/how to retry

### Listener/Subscriber Error Handling

When `subscriber.Handle()` fails:

```go
// EventListener routing to subscriber
func (l *Listener) routeToSubscriber(event Event, subscriber Subscriber) {
    if err := subscriber.Handle(event); err != nil {
        // Log error
        log.Errorf("Subscriber %T failed to handle event %s (ID: %s): %v",
            subscriber, event.Name, event.ID, err)

        // Emit metric
        metrics.EventHandleFailed.WithLabelValues(
            event.Name,
            subscriberName(subscriber),
        ).Inc()

        // DO NOT ACK the message (adapter-specific)
        // Let the adapter's retry mechanism handle it
        return
    }

    // Success - emit metric
    metrics.EventHandled.WithLabelValues(
        event.Name,
        subscriberName(subscriber),
    ).Inc()

    // ACK the message (adapter-specific)
    // Message successfully processed
}
```

**Behavior:**
- Log the error
- Emit failure metric
- **DO NOT ACK** the message
- Move to next event
- Let adapter retry mechanism handle it

### Adapter-Specific Retry Behavior

#### MemoryAdapter (Testing/Local Dev)

```go
// MemoryAdapter - NO RETRIES
// If subscriber fails, event is lost
// Acceptable for testing and local development
```

**Characteristics:**
- ❌ No persistence
- ❌ No acknowledgment
- ❌ No retries
- ✅ Fast and simple
- **Use case:** Testing, local development only

#### RedisPubSubAdapter (Testing/Local Dev)

```go
// RedisPubSubAdapter - NO RETRIES
// Uses Redis PUBLISH/SUBSCRIBE (fire-and-forget)
// If subscriber fails, event is lost
// Acceptable for testing and local development
```

**Characteristics:**
- ❌ No persistence
- ❌ No acknowledgment
- ❌ No retries
- ✅ Fast, real Redis transport
- **Use case:** Testing with real Redis, local development

#### RedisStreamAdapter (Production)

```go
// RedisStreamAdapter - AUTOMATIC RETRIES
// Uses Redis Streams with consumer groups
// Messages are persistent and ACK-based

// On success:
adapter.Ack(messageID) // Remove from pending list

// On failure:
// DO NOT ACK - message stays in pending list
// Redis will retry after timeout (configurable)
// After max retries, can move to DLQ (Dead Letter Queue)
```

**Characteristics:**
- ✅ Persistent (survives restarts)
- ✅ Acknowledgment (ACK/NACK)
- ✅ Automatic retries (configurable)
- ✅ Consumer groups (load balancing)
- ✅ Pending list (track unacked messages)
- **Use case:** Production (single region)

**Configuration:**
```go
redisStreamConfig := &RedisStreamConfig{
    StreamName:    "events",
    ConsumerGroup: "event-listeners",
    ConsumerName:  "listener-1",

    // Retry configuration
    MaxRetries:       5,              // Max retry attempts
    RetryTimeout:     30 * time.Second, // Retry after 30s
    ClaimMinIdleTime: 1 * time.Minute,  // Claim abandoned messages after 1min

    // Dead Letter Queue
    DLQEnabled:    true,
    DLQStreamName: "events:dlq",
    DLQAfterRetries: 5,
}
```

#### PubSubAdapter (Production - Multi-Region)

```go
// PubSubAdapter - AUTOMATIC RETRIES
// Uses Google Cloud Pub/Sub with subscriptions
// Messages are persistent and ACK-based

// On success:
subscription.Ack(messageID)

// On failure:
// DO NOT ACK - message will be redelivered
// PubSub retries with exponential backoff
// After max retries, moves to DLQ (if configured)
```

**Characteristics:**
- ✅ Persistent (durable storage)
- ✅ Acknowledgment (ACK/NACK)
- ✅ Automatic retries (exponential backoff)
- ✅ At-least-once delivery guarantee
- ✅ Multi-region support
- **Use case:** Production (multi-region)

**Configuration:**
```go
pubsubConfig := &PubSubConfig{
    ProjectID:      "my-project",
    TopicID:        "events",
    SubscriptionID: "event-listeners",

    // Retry configuration (handled by PubSub)
    AckDeadline:        60 * time.Second,
    RetentionDuration:  7 * 24 * time.Hour, // Keep messages for 7 days

    // Dead Letter Queue
    DLQEnabled:         true,
    DLQTopicID:         "events-dlq",
    MaxDeliveryAttempts: 5,
}
```

---

### Error Handling Summary

| Aspect | Decision | Implementation |
|--------|----------|----------------|
| **Dispatcher errors** | Log + metric | Return error to caller |
| **Subscriber errors** | Log + metric | DO NOT ACK message |
| **Retries** | Adapter-specific | Not at dispatcher/listener level |
| **MemoryAdapter** | No retries | Event lost on failure (testing only) |
| **RedisPubSubAdapter** | No retries | Event lost on failure (testing only) |
| **RedisStreamAdapter** | Auto retry | Redis Streams pending list + ACK |
| **PubSubAdapter** | Auto retry | Google PubSub redelivery + ACK |
| **Dead Letter Queue** | Adapter-level | After max retries (production adapters) |

### Key Principle: Separation of Concerns

**Dispatcher/Listener Layer:**
- ✅ Route events to subscribers
- ✅ Log errors
- ✅ Emit metrics
- ❌ NO retry logic
- ❌ NO dead letter queue logic

**Adapter Layer:**
- ✅ Handle retries (if supported)
- ✅ Manage ACK/NACK
- ✅ Move to DLQ after max retries
- ✅ Persistent storage (if supported)

**Benefits:**
- Clean separation of concerns
- Adapter-specific retry strategies
- Simple dispatcher/listener code
- Leverage transport-native features

---

### Example: Subscriber Error Flow

```
1. Event published via RedisStreamAdapter
2. Listener receives event
3. Router matches pattern, calls subscriber
4. Subscriber.Handle() returns error
5. Listener logs error + emits metric
6. Listener does NOT ACK message
7. Message stays in Redis Stream pending list
8. After 30s timeout, Redis redelivers message
9. Retry attempt #1
10. If fails again, retry #2, #3, #4, #5
11. After 5 retries, move to DLQ stream
12. DLQ can be monitored/processed separately
```

**Visibility:**
```promql
# Events failed to handle
sum(events_failed_total{event_name="user.created.v1", subscriber="email"}) by (subscriber)

# Events in DLQ
redis_stream_length{stream="events:dlq"}
```

---

**Status:** ✅ Error handling strategy decided and documented
**Next Discussion:** Concurrency model and event ordering

