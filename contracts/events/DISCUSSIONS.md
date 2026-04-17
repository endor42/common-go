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

---

## Discussion 4: Concurrency, Asynchrony, and Parallelism

**Date:** 2026-04-16
**Status:** 🔵 In Progress

### Overview

Concurrency considerations differ significantly between Dispatcher (producer) and Listener (consumer). Let's analyze both.

---

## Part A: Dispatcher (Producer Side)

### Concurrency Model for Dispatcher

The Dispatcher needs to handle **multiple producers** dispatching events concurrently from different goroutines.

#### Scenario 1: HTTP Handlers Dispatching Events

```go
// Multiple HTTP requests handled concurrently
func (h *UserHandler) CreateUser(c *gin.Context) {
    // This runs in its own goroutine (Gin creates one per request)
    user := createUserInDB(...)

    // Dispatch event - CONCURRENT with other requests
    event := events.NewEvent("user.created.v1", payload)
    dispatcher.Dispatch(event) // ← Must be thread-safe!
}

// 100 concurrent requests = 100 goroutines calling Dispatch()
```

#### Analysis: Dispatcher Concurrency

**Concurrency:** ✅ Multiple goroutines calling `Dispatch()` simultaneously
**Asynchrony:** ❓ Should `Dispatch()` be async (non-blocking)?
**Parallelism:** ⚠️ Depends on adapter implementation

### Design Options for Dispatcher

#### Option 1: Synchronous Dispatch (Blocking)

```go
// Dispatcher.Dispatch blocks until event is published
func (d *Dispatcher) Dispatch(event Event) error {
    for _, adapter := range d.adapters {
        // Blocks until Redis/PubSub confirms publish
        if err := adapter.Publish(event); err != nil {
            return err
        }
    }
    return nil
}

// In handler:
err := dispatcher.Dispatch(event) // Blocks (1-10ms typically)
if err != nil {
    // Handle error
}
```

**Characteristics:**
- ✅ **Simple**: Caller knows if publish succeeded
- ✅ **Reliable**: Error handling is straightforward
- ✅ **Backpressure**: Slow adapter → slow request (natural rate limiting)
- ❌ **Latency**: Adds 1-10ms to HTTP request time
- ❌ **Blocking**: Request waits for Redis/PubSub round-trip

**Concurrency:** Thread-safe (adapters must be thread-safe)
**Asynchrony:** No (blocking)
**Parallelism:** No (sequential adapter calls)

#### Option 2: Asynchronous Dispatch (Fire-and-Forget)

```go
// Dispatcher.Dispatch returns immediately
func (d *Dispatcher) Dispatch(event Event) error {
    // Validate event
    if err := d.validate(event); err != nil {
        return err // Immediate validation errors
    }

    // Queue for background processing
    select {
    case d.eventQueue <- event:
        return nil // Queued successfully
    default:
        return ErrQueueFull // Queue full
    }
}

// Background worker (single goroutine)
func (d *Dispatcher) worker() {
    for event := range d.eventQueue {
        for _, adapter := range d.adapters {
            adapter.Publish(event) // Errors logged, not returned
        }
    }
}

// In handler:
err := dispatcher.Dispatch(event) // Returns immediately (<1ms)
// Can't know if publish actually succeeded!
```

**Characteristics:**
- ✅ **Fast**: Handler returns immediately
- ✅ **Non-blocking**: No latency added to HTTP request
- ✅ **Decoupled**: Handler doesn't wait for Redis/PubSub
- ❌ **No error feedback**: Caller doesn't know if publish failed
- ❌ **Queue management**: Need to handle queue full scenario
- ❌ **Ordering**: Events might be published out of order

**Concurrency:** Thread-safe (channel-based queue)
**Asynchrony:** Yes (non-blocking)
**Parallelism:** No (single worker goroutine)

#### Option 3: Hybrid - Sync with Async Option

```go
// Dispatcher has both sync and async methods
type Dispatcher interface {
    // Blocking - returns error
    Dispatch(event Event) error

    // Non-blocking - errors logged only
    DispatchAsync(event Event) error
}

// Sync implementation
func (d *Dispatcher) Dispatch(event Event) error {
    return d.publishToAdapters(event)
}

// Async implementation
func (d *Dispatcher) DispatchAsync(event Event) error {
    select {
    case d.eventQueue <- event:
        return nil
    default:
        return ErrQueueFull
    }
}

// Usage:
// Critical events - wait for confirmation
err := dispatcher.Dispatch(criticalEvent)

// Non-critical events - fire and forget
dispatcher.DispatchAsync(analyticsEvent)
```

**Characteristics:**
- ✅ **Flexible**: Choose sync/async per use case
- ✅ **Explicit**: Intent is clear
- ✅ **Reliable**: Critical events wait for confirmation
- ✅ **Fast**: Non-critical events don't block
- ❌ **Complexity**: Two code paths to maintain

**Concurrency:** Thread-safe
**Asynchrony:** Optional (caller decides)
**Parallelism:** Depends on worker count

#### Option 4: Parallel Adapter Publishing

```go
// Dispatch to multiple adapters in parallel
func (d *Dispatcher) Dispatch(event Event) error {
    var wg sync.WaitGroup
    errChan := make(chan error, len(d.adapters))

    for _, adapter := range d.adapters {
        wg.Add(1)
        go func(a Adapter) {
            defer wg.Done()
            if err := a.Publish(event); err != nil {
                errChan <- err
            }
        }(adapter)
    }

    wg.Wait()
    close(errChan)

    // Return first error (if any)
    select {
    case err := <-errChan:
        return err
    default:
        return nil
    }
}
```

**Characteristics:**
- ✅ **Fast**: Multiple adapters publish simultaneously
- ✅ **Efficient**: Don't wait for slow adapter when using multiple
- ❌ **Complexity**: Goroutine management
- ⚠️ **Ordering**: Adapters might receive events in different orders

**Concurrency:** Thread-safe
**Asynchrony:** No (still blocks until all adapters complete)
**Parallelism:** Yes (multiple adapters in parallel)

---

## Part B: Listener (Consumer Side)

### Concurrency Model for Listener

The Listener needs to handle **multiple events** being processed concurrently.

#### Scenario: Multiple Events Arriving

```go
// Events arrive from Redis Stream
Event 1: user.created.v1 (ID: abc)
Event 2: user.created.v1 (ID: def)
Event 3: org.updated.v1 (ID: ghi)
Event 4: user.created.v1 (ID: jkl)

// Should these be processed:
// A) Sequentially (one at a time)?
// B) Concurrently (multiple goroutines)?
// C) Per-subscriber concurrency?
// D) Bounded parallelism (worker pool)?
```

#### Analysis: Listener Concurrency

**Concurrency:** ✅ Multiple events to process
**Asynchrony:** ✅ Events arrive asynchronously
**Parallelism:** ❓ Should we process events in parallel?

### Design Options for Listener

#### Option 1: Sequential Processing (Single Goroutine)

```go
// Listener processes events one at a time
func (l *Listener) Listen(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case event := <-l.adapter.Subscribe():
            // Process sequentially
            l.router.Route(event) // Blocks until complete
        }
    }
}

// Events processed in strict order
```

**Characteristics:**
- ✅ **Simple**: Easy to understand and debug
- ✅ **Ordering**: Events processed in order received
- ✅ **No race conditions**: One event at a time
- ✅ **Predictable**: Resource usage is constant
- ❌ **Slow**: Throughput limited to single goroutine
- ❌ **Head-of-line blocking**: Slow event blocks all others
- ❌ **No parallelism**: Can't use multiple CPU cores

**Throughput:** ~100-1000 events/sec (single core)
**Concurrency:** No
**Parallelism:** No

#### Option 2: Unbounded Concurrency (Goroutine Per Event)

```go
// Spawn goroutine for each event
func (l *Listener) Listen(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case event := <-l.adapter.Subscribe():
            // Spawn new goroutine for each event
            go l.router.Route(event)
        }
    }
}

// All events processed in parallel
```

**Characteristics:**
- ✅ **Fast**: Maximum throughput
- ✅ **Parallel**: Uses all CPU cores
- ✅ **No blocking**: Slow events don't block fast ones
- ❌ **Resource exhaustion**: Goroutines can grow unbounded
- ❌ **No ordering**: Events processed in random order
- ❌ **Race conditions**: Same entity updated concurrently
- ❌ **Difficult debugging**: Concurrent failures

**Throughput:** ~10,000-100,000 events/sec
**Concurrency:** Yes (unbounded)
**Parallelism:** Yes (all cores)
**Risk:** ⚠️ High (can crash with memory exhaustion)

#### Option 3: Bounded Concurrency (Worker Pool)

```go
// Worker pool with fixed size
type Listener struct {
    adapter      Adapter
    router       Router
    workerCount  int // e.g., 10
}

func (l *Listener) Listen(ctx context.Context) error {
    eventChan := l.adapter.Subscribe()

    // Start worker pool
    var wg sync.WaitGroup
    for i := 0; i < l.workerCount; i++ {
        wg.Add(1)
        go l.worker(ctx, eventChan, &wg)
    }

    wg.Wait()
    return nil
}

func (l *Listener) worker(ctx context.Context, events <-chan Event, wg *sync.WaitGroup) {
    defer wg.Done()
    for {
        select {
        case <-ctx.Done():
            return
        case event := <-events:
            l.router.Route(event)
        }
    }
}

// 10 workers processing events concurrently
```

**Characteristics:**
- ✅ **Balanced**: Good throughput + resource control
- ✅ **Predictable**: Fixed goroutine count
- ✅ **Parallel**: Uses multiple cores
- ✅ **Safe**: Can't exhaust resources
- ⚠️ **Ordering**: Events processed out of order
- ⚠️ **Configuration**: Need to tune worker count

**Throughput:** ~1,000-10,000 events/sec (10 workers)
**Concurrency:** Yes (bounded)
**Parallelism:** Yes (up to worker count)
**Resource usage:** Predictable

#### Option 4: Per-Subscriber Concurrency

```go
// Each subscriber gets its own worker pool
type Router struct {
    subscribers map[string]*SubscriberPool
}

type SubscriberPool struct {
    subscriber  Subscriber
    workerCount int
    eventQueue  chan Event
}

func (r *Router) Route(event Event) {
    // Find matching subscribers
    for _, pool := range r.findMatching(event) {
        // Each subscriber processes independently
        pool.eventQueue <- event
    }
}

// UserSubscriber: 5 workers
// EmailSubscriber: 10 workers (sends emails, slower)
// AuditSubscriber: 2 workers (fast, just logs)
```

**Characteristics:**
- ✅ **Flexible**: Each subscriber has custom concurrency
- ✅ **Isolated**: Slow subscriber doesn't block others
- ✅ **Optimized**: Tune per subscriber workload
- ❌ **Complex**: More moving parts
- ❌ **Resource management**: Sum of all worker pools

**Concurrency:** Yes (per-subscriber)
**Parallelism:** Yes (configurable per subscriber)
**Complexity:** High

#### Option 5: Hybrid - Sequential + Parallel Options

```go
// Subscribers declare their concurrency preference
type Subscriber interface {
    GetSubscribedEvents() []string
    Handle(event Event) error

    // NEW: Declare concurrency model
    GetConcurrencyModel() ConcurrencyModel
}

type ConcurrencyModel struct {
    Mode        string // "sequential", "parallel"
    WorkerCount int    // For parallel mode
}

// Example:
func (s *EmailSubscriber) GetConcurrencyModel() ConcurrencyModel {
    return ConcurrencyModel{
        Mode:        "parallel", // Email sending is I/O bound
        WorkerCount: 10,
    }
}

func (s *AuditSubscriber) GetConcurrencyModel() ConcurrencyModel {
    return ConcurrencyModel{
        Mode: "sequential", // Audit log must be ordered
    }
}
```

**Characteristics:**
- ✅ **Flexible**: Subscribers choose their model
- ✅ **Explicit**: Intent is clear
- ✅ **Optimized**: Sequential when needed, parallel when beneficial
- ❌ **API complexity**: More interface methods

---

## Comparison Tables

### Dispatcher Options Comparison

| Option | Blocking? | Error Feedback? | Latency Impact | Complexity | Recommended For |
|--------|-----------|-----------------|----------------|------------|-----------------|
| **Sync** | Yes | Yes | +1-10ms | Low | Most use cases |
| **Async (queue)** | No | No | <1ms | Medium | High-throughput APIs |
| **Hybrid** | Optional | Optional | Varies | High | Complex requirements |
| **Parallel adapters** | Yes | Yes | Reduced | Medium | Multiple adapters |

### Listener Options Comparison

| Option | Throughput | Ordering | Resource Usage | Complexity | Recommended For |
|--------|------------|----------|----------------|------------|-----------------|
| **Sequential** | Low (100-1K/s) | Guaranteed | Low (1 goroutine) | Low | Simple, ordered processing |
| **Unbounded** | Very High (100K/s) | None | Unpredictable | Low | ⚠️ NOT RECOMMENDED |
| **Worker Pool** | High (10K/s) | None | Predictable | Medium | **RECOMMENDED** |
| **Per-Subscriber** | High | None | Higher | High | Complex workloads |
| **Hybrid** | Variable | Configurable | Variable | High | Flexible requirements |

---

## Recommended Design (V1.0)

Based on analysis, here's the recommended approach for Version 1.0:

### Dispatcher: Synchronous with Thread-Safety

```go
type Dispatcher struct {
    adapters []Adapter
    mu       sync.RWMutex // Protect adapter list
}

// Dispatch is synchronous and thread-safe
func (d *Dispatcher) Dispatch(event Event) error {
    d.mu.RLock()
    adapters := d.adapters
    d.mu.RUnlock()

    var lastErr error
    for _, adapter := range adapters {
        if err := adapter.Publish(event); err != nil {
            log.Errorf("Adapter %T failed: %v", adapter, err)
            metrics.DispatchFailed.Inc()
            lastErr = err
            continue
        }
        metrics.DispatchSuccess.Inc()
    }
    return lastErr
}

// Thread-safe adapter registration
func (d *Dispatcher) RegisterAdapter(adapter Adapter) {
    d.mu.Lock()
    defer d.mu.Unlock()
    d.adapters = append(d.adapters, adapter)
}
```

**Rationale:**
- ✅ Simple and predictable
- ✅ Error feedback to caller
- ✅ Thread-safe for concurrent HTTP handlers
- ✅ Natural backpressure
- ✅ Easy to debug

**Trade-off:** Adds 1-10ms to request latency (acceptable for most APIs)

**Future:** Can add `DispatchAsync()` in v2.0 if needed

### Listener: Worker Pool with Bounded Concurrency

```go
type Listener struct {
    adapter      Adapter
    router       Router
    workerCount  int
    eventChan    chan Event
}

func NewListener(adapter Adapter, workerCount int) *Listener {
    return &Listener{
        adapter:     adapter,
        router:      NewRouter(),
        workerCount: workerCount,
        eventChan:   make(chan Event, workerCount*2), // Buffered
    }
}

func (l *Listener) Listen(ctx context.Context) error {
    // Start adapter subscription
    adapterEvents, err := l.adapter.Subscribe(ctx)
    if err != nil {
        return err
    }

    // Start worker pool
    var wg sync.WaitGroup
    for i := 0; i < l.workerCount; i++ {
        wg.Add(1)
        go l.worker(ctx, &wg, i)
    }

    // Feed events to workers
    go func() {
        for event := range adapterEvents {
            select {
            case l.eventChan <- event:
                // Queued successfully
            case <-ctx.Done():
                return
            }
        }
    }()

    // Wait for workers to finish
    wg.Wait()
    return nil
}

func (l *Listener) worker(ctx context.Context, wg *sync.WaitGroup, id int) {
    defer wg.Done()

    log.Infof("Worker %d started", id)
    defer log.Infof("Worker %d stopped", id)

    for {
        select {
        case <-ctx.Done():
            return
        case event := <-l.eventChan:
            // Process event
            start := time.Now()
            if err := l.router.Route(event); err != nil {
                log.Errorf("Worker %d failed to route event %s: %v",
                    id, event.ID, err)
                metrics.EventFailed.Inc()
            } else {
                metrics.EventProcessed.Inc()
            }

            duration := time.Since(start)
            metrics.EventDuration.Observe(duration.Seconds())
        }
    }
}
```

**Configuration:**
```go
// Default: 10 workers (good balance)
listener := events.NewListener(adapter, 10)

// High throughput: 50 workers
listener := events.NewListener(adapter, 50)

// Low throughput / memory constrained: 2 workers
listener := events.NewListener(adapter, 2)
```

**Rationale:**
- ✅ Bounded resource usage (predictable)
- ✅ Good throughput (10K+ events/sec with 10 workers)
- ✅ Configurable per deployment
- ✅ Simple to implement and understand
- ✅ Uses multiple CPU cores efficiently

**Trade-off:** Events processed out of order (acceptable for most use cases)

---

## Concurrency Summary

### Dispatcher (Producer)

**Model:** Synchronous + Thread-Safe

**Concurrency:**
- ✅ Multiple goroutines can call `Dispatch()` concurrently
- ✅ Thread-safe via RWMutex for adapter registration

**Asynchrony:**
- ❌ Blocking (waits for adapter to confirm publish)
- ⚠️ Can add async option in v2.0 if needed

**Parallelism:**
- ❌ Adapters called sequentially
- ⚠️ Could parallelize multiple adapters if needed

**Performance:**
- Latency: +1-10ms per dispatch
- Throughput: 1,000-10,000 dispatches/sec

---

### Listener (Consumer)

**Model:** Worker Pool with Bounded Concurrency

**Concurrency:**
- ✅ Multiple workers processing events concurrently
- ✅ Configurable worker count (default: 10)

**Asynchrony:**
- ✅ Events processed asynchronously from reception
- ✅ Non-blocking event queue

**Parallelism:**
- ✅ Workers run in parallel on multiple CPU cores
- ✅ Up to worker count concurrent events

**Performance:**
- Throughput: 10,000-100,000 events/sec (depending on worker count)
- Latency: Depends on queue depth and worker count

**Configuration:**
```go
// Environment-based configuration
workerCount := getEnvInt("EVENT_LISTENER_WORKERS", 10)
listener := events.NewListener(adapter, workerCount)
```

**Tuning Guidelines:**
- **CPU-bound subscribers**: workers = CPU cores
- **I/O-bound subscribers** (email, HTTP): workers = 2-5x CPU cores
- **Mixed workload**: start with 10, tune based on metrics

---

## Event Ordering Considerations

### When Order Matters

Some use cases require ordered processing:

1. **Audit logs** - Events must be logged in order
2. **State machines** - Transitions must happen in sequence
3. **Account balance** - Debits/credits must be ordered

### When Order Doesn't Matter

Most use cases don't require ordering:

1. **Sending emails** - Order irrelevant
2. **Analytics** - Aggregates don't need order
3. **Notifications** - Push notifications can be concurrent

### Solutions for Ordering

#### Option 1: Sequential Subscriber (Per-Subscriber Config)

```go
// Subscriber declares it needs sequential processing
type AuditSubscriber struct {
    // ...
}

func (s *AuditSubscriber) IsSequential() bool {
    return true // Process events one at a time
}

// Router respects this flag
if subscriber.IsSequential() {
    // Use dedicated sequential queue
    s.sequentialQueue <- event
} else {
    // Use worker pool
    s.workerPool <- event
}
```

#### Option 2: Per-Entity Ordering (Consistent Hashing)

```go
// Events for same entity go to same worker (maintains order per entity)
func (l *Listener) routeToWorker(event Event) int {
    // Extract entity ID from event
    entityID := extractEntityID(event) // e.g., user_id

    // Hash to worker ID
    hash := fnv.New32a()
    hash.Write([]byte(entityID))
    workerID := int(hash.Sum32()) % l.workerCount

    return workerID
}

// All events for user_123 → Worker 3
// All events for user_456 → Worker 7
// Maintains per-entity ordering
```

#### Option 3: Global Sequential Processing

```go
// Simple: Use 1 worker (not recommended for high throughput)
listener := events.NewListener(adapter, 1)
```

### Recommended Approach

**Default:** Worker pool (no ordering guarantee)
- Most subscribers don't need ordering
- Better performance
- Simpler implementation

**For ordering-sensitive subscribers:** Add in v2.0 if needed
- Option 1: Per-subscriber sequential flag
- Option 2: Per-entity consistent hashing
- Option 3: Separate sequential listener instance

**V1.0 Scope:** No ordering guarantees (keeps implementation simple)

---

## Backpressure and Rate Limiting

### Backpressure Mechanisms

**Dispatcher:**
- ✅ Synchronous dispatch provides natural backpressure
- If Redis is slow → HTTP response is slow → clients slow down

**Listener:**
- ✅ Bounded worker pool limits concurrent processing
- ✅ Buffered event channel provides queue
- If workers are busy → events queue up (up to buffer size)

### Rate Limiting (Future v2.0)

```go
// Per-subscriber rate limiting
type RateLimitConfig struct {
    EventsPerSecond int
    BurstSize       int
}

// Example:
emailSubscriber.RateLimit = RateLimitConfig{
    EventsPerSecond: 100,  // Max 100 emails/sec
    BurstSize:       20,   // Allow bursts of 20
}
```

**Not needed for V1.0** - Worker pool provides sufficient throttling

---

## Performance Estimates

### Dispatcher Throughput

**Synchronous (Recommended):**
- Single HTTP handler: 100-1,000 dispatches/sec
- 100 concurrent handlers: 10,000-100,000 dispatches/sec
- Bottleneck: Redis/PubSub latency (1-10ms)

**Async (Future):**
- Single HTTP handler: 10,000+ dispatches/sec
- 100 concurrent handlers: 1,000,000+ dispatches/sec
- Bottleneck: Queue capacity

### Listener Throughput

**Worker Pool (Recommended):**

| Workers | CPU-Bound Subscriber | I/O-Bound Subscriber |
|---------|---------------------|---------------------|
| 1 | 1,000 events/sec | 100 events/sec |
| 10 | 10,000 events/sec | 1,000 events/sec |
| 50 | 50,000 events/sec | 5,000 events/sec |
| 100 | 100,000 events/sec | 10,000 events/sec |

**Assumptions:**
- CPU-bound: 1ms per event (logging, simple processing)
- I/O-bound: 10ms per event (email sending, HTTP calls)

---

**Status:** ✅ Concurrency analysis complete
**Recommendation:**
- Dispatcher: Synchronous + thread-safe
- Listener: Worker pool (10 workers default)
- Ordering: Not guaranteed in V1.0 (add in v2.0 if needed)

**Next Discussion:** Adapter interface details and method signatures

---

## Discussion 5: Adapter Interface - Exact Method Signatures

**Date:** 2026-04-16
**Status:** 🔵 In Progress

### Goal

Define precise adapter interface that allows:
- Easy swapping between adapters
- Consistent behavior across implementations
- Clear contracts for new adapter development
- Testability

---

## Core Adapter Interface

### Complete Interface Definition

```go
package events

import (
    "context"
    "io"
)

// Adapter defines the interface for event transport mechanisms.
// All adapters (Redis, PubSub, Memory) must implement this interface.
type Adapter interface {
    // Publish sends an event to the transport layer.
    // This method must be thread-safe.
    // Returns error if publish fails.
    Publish(ctx context.Context, event Event) error

    // Subscribe returns a channel that receives events.
    // The channel is closed when the adapter is closed or context is cancelled.
    // Returns error if subscription setup fails.
    Subscribe(ctx context.Context) (<-chan Event, error)

    // Close cleanly shuts down the adapter.
    // Should close all connections and channels.
    // Should be idempotent (safe to call multiple times).
    Close() error

    // Name returns the adapter name for logging/metrics.
    // Examples: "redis_stream", "pubsub", "memory"
    Name() string
}
```

### Method Signatures Explained

#### 1. Publish

```go
Publish(ctx context.Context, event Event) error
```

**Parameters:**
- `ctx context.Context` - For cancellation and timeout control
- `event Event` - The event to publish

**Returns:**
- `error` - Non-nil if publish failed

**Behavior:**
- **Thread-safe** - Multiple goroutines can call concurrently
- **Synchronous** - Blocks until event is published or error occurs
- **Error handling** - Returns specific errors for different failure modes

**Example Implementation:**
```go
func (a *RedisStreamAdapter) Publish(ctx context.Context, event Event) error {
    // Serialize event
    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }

    // Publish to Redis Stream
    _, err = a.client.XAdd(ctx, &redis.XAddArgs{
        Stream: a.streamName,
        Values: map[string]interface{}{
            "event": string(data),
        },
    }).Result()

    if err != nil {
        return fmt.Errorf("redis publish failed: %w", err)
    }

    return nil
}
```

**Error Types:**
```go
var (
    ErrAdapterClosed    = errors.New("adapter is closed")
    ErrPublishTimeout   = errors.New("publish timeout")
    ErrSerializationFailed = errors.New("event serialization failed")
    ErrConnectionFailed = errors.New("connection to transport failed")
)
```

#### 2. Subscribe

```go
Subscribe(ctx context.Context) (<-chan Event, error)
```

**Parameters:**
- `ctx context.Context` - For cancellation control

**Returns:**
- `<-chan Event` - Receive-only channel for events
- `error` - Non-nil if subscription setup failed

**Behavior:**
- **Returns immediately** - Doesn't block
- **Channel lifecycle** - Channel closed when adapter closes or context cancelled
- **Error handling** - Returns error if subscription can't be established
- **Single subscription** - Calling multiple times may return error (adapter-specific)

**Example Implementation:**
```go
func (a *RedisStreamAdapter) Subscribe(ctx context.Context) (<-chan Event, error) {
    if a.closed {
        return nil, ErrAdapterClosed
    }

    eventChan := make(chan Event, 100) // Buffered

    // Start background goroutine to read from Redis Stream
    go a.consumeEvents(ctx, eventChan)

    return eventChan, nil
}

func (a *RedisStreamAdapter) consumeEvents(ctx context.Context, eventChan chan<- Event) {
    defer close(eventChan)

    for {
        select {
        case <-ctx.Done():
            return
        default:
            // Read from Redis Stream
            messages, err := a.client.XReadGroup(ctx, &redis.XReadGroupArgs{
                Group:    a.consumerGroup,
                Consumer: a.consumerName,
                Streams:  []string{a.streamName, ">"},
                Count:    10,
                Block:    1 * time.Second,
            }).Result()

            if err != nil {
                if err == redis.Nil {
                    continue // No messages
                }
                log.Errorf("XReadGroup error: %v", err)
                continue
            }

            // Process messages
            for _, msg := range messages {
                for _, message := range msg.Messages {
                    event, err := a.deserializeEvent(message)
                    if err != nil {
                        log.Errorf("Deserialization failed: %v", err)
                        continue
                    }

                    select {
                    case eventChan <- event:
                        // Sent successfully
                    case <-ctx.Done():
                        return
                    }
                }
            }
        }
    }
}
```

#### 3. Close

```go
Close() error
```

**Parameters:** None

**Returns:**
- `error` - Non-nil if cleanup failed

**Behavior:**
- **Idempotent** - Safe to call multiple times
- **Cleanup** - Closes all connections and channels
- **Graceful** - Should attempt graceful shutdown
- **Timeout** - Should have internal timeout to prevent hanging

**Example Implementation:**
```go
func (a *RedisStreamAdapter) Close() error {
    a.mu.Lock()
    defer a.mu.Unlock()

    if a.closed {
        return nil // Already closed, idempotent
    }

    a.closed = true

    // Close Redis client
    if err := a.client.Close(); err != nil {
        return fmt.Errorf("failed to close redis client: %w", err)
    }

    return nil
}
```

#### 4. Name

```go
Name() string
```

**Parameters:** None

**Returns:**
- `string` - Adapter name (lowercase, no spaces)

**Behavior:**
- **Consistent** - Same value for all instances
- **Lowercase** - For consistent logging/metrics
- **No spaces** - Use underscore for multi-word names

**Example Implementation:**
```go
func (a *RedisStreamAdapter) Name() string {
    return "redis_stream"
}

func (a *PubSubAdapter) Name() string {
    return "pubsub"
}

func (a *MemoryAdapter) Name() string {
    return "memory"
}
```

**Usage in Metrics:**
```promql
events_dispatched_total{adapter="redis_stream", event_name="user.created.v1"}
events_dispatched_total{adapter="pubsub", event_name="user.created.v1"}
```

---

## Adapter-Specific Extended Interfaces

Some adapters may need additional methods beyond the core interface.

### AcknowledgableAdapter (Optional)

For adapters that support message acknowledgment:

```go
// AcknowledgableAdapter extends Adapter with ACK/NACK support.
// Adapters that support message acknowledgment should implement this.
type AcknowledgableAdapter interface {
    Adapter

    // Ack acknowledges successful processing of an event.
    // messageID is adapter-specific (e.g., Redis message ID, PubSub ack ID)
    Ack(ctx context.Context, messageID string) error

    // Nack negatively acknowledges an event (processing failed).
    // The event may be redelivered depending on adapter configuration.
    Nack(ctx context.Context, messageID string) error
}
```

**Implementation Note:** For RedisStream and PubSub adapters, ACK/NACK should be handled internally. The Event struct should carry the message ID for acknowledgment.

**Updated Event struct to support ACK:**

```go
type Event struct {
    ID       string
    Name     string
    Payload  interface{}
    Metadata Metadata

    // ackFunc is an internal function to acknowledge message processing.
    // Set by adapter when delivering event, called by listener after processing.
    // This keeps ACK logic internal to the adapter.
    ackFunc  func(ctx context.Context) error
    nackFunc func(ctx context.Context) error
}

// Ack acknowledges successful processing.
func (e *Event) Ack(ctx context.Context) error {
    if e.ackFunc != nil {
        return e.ackFunc(ctx)
    }
    return nil // No-op for adapters without ACK support
}

// Nack negatively acknowledges processing.
func (e *Event) Nack(ctx context.Context) error {
    if e.nackFunc != nil {
        return e.nackFunc(ctx)
    }
    return nil // No-op for adapters without ACK support
}
```

**Benefit:** Adapters handle ACK internally, subscribers just call `event.Ack(ctx)`.

---

## Testing Strategy

### Unit Tests for Each Component

Each component should have comprehensive unit tests:

#### 1. Event Tests

```go
// contracts/events/event_test.go

func TestEvent_NewEvent(t *testing.T) {
    payload := map[string]interface{}{
        "user_id": "usr_123",
        "email":   "test@example.com",
    }

    event := NewEvent("user.created.v1", payload)

    assert.NotEmpty(t, event.ID)
    assert.Equal(t, "user.created.v1", event.Name)
    assert.Equal(t, payload, event.Payload)
    assert.Equal(t, "v1", event.Metadata.Version)
    assert.False(t, event.Metadata.Timestamp.IsZero())
}

func TestEvent_WithCorrelationID(t *testing.T) {
    correlationID := "cor_abc123"
    event := NewEvent("user.created.v1", nil).
        WithCorrelationID(correlationID)

    assert.Equal(t, correlationID, event.Metadata.CorrelationID)
}

func TestEvent_GetVersion(t *testing.T) {
    event := NewEvent("user.created.v2", nil)
    assert.Equal(t, "v2", event.GetVersion())
}

func TestEvent_AckNoop(t *testing.T) {
    event := NewEvent("test.v1", nil)

    // Should not panic with nil ackFunc
    err := event.Ack(context.Background())
    assert.NoError(t, err)
}
```

#### 2. Dispatcher Tests

```go
// contracts/events/dispatcher_test.go

func TestDispatcher_RegisterAdapter(t *testing.T) {
    dispatcher := NewDispatcher()
    adapter := &MockAdapter{}

    err := dispatcher.RegisterAdapter(adapter)
    assert.NoError(t, err)
}

func TestDispatcher_Dispatch_Success(t *testing.T) {
    dispatcher := NewDispatcher()
    mockAdapter := &MockAdapter{}
    dispatcher.RegisterAdapter(mockAdapter)

    event := NewEvent("test.v1", nil)
    err := dispatcher.Dispatch(context.Background(), event)

    assert.NoError(t, err)
    assert.Equal(t, 1, mockAdapter.PublishCallCount)
    assert.Equal(t, event, mockAdapter.LastPublishedEvent)
}

func TestDispatcher_Dispatch_AdapterError(t *testing.T) {
    dispatcher := NewDispatcher()
    mockAdapter := &MockAdapter{
        PublishError: errors.New("connection failed"),
    }
    dispatcher.RegisterAdapter(mockAdapter)

    event := NewEvent("test.v1", nil)
    err := dispatcher.Dispatch(context.Background(), event)

    assert.Error(t, err)
    assert.Contains(t, err.Error(), "connection failed")
}

func TestDispatcher_ThreadSafety(t *testing.T) {
    dispatcher := NewDispatcher()
    adapter := &MockAdapter{}
    dispatcher.RegisterAdapter(adapter)

    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            event := NewEvent("test.v1", map[string]interface{}{"id": id})
            dispatcher.Dispatch(context.Background(), event)
        }(i)
    }

    wg.Wait()
    assert.Equal(t, 100, adapter.PublishCallCount)
}
```

#### 3. Router Tests

```go
// contracts/events/router_test.go

func TestRouter_Register(t *testing.T) {
    router := NewRouter()
    subscriber := &MockSubscriber{
        Patterns: []string{"user.*"},
    }

    err := router.Register(subscriber)
    assert.NoError(t, err)
}

func TestRouter_Route_ExactMatch(t *testing.T) {
    router := NewRouter()
    subscriber := &MockSubscriber{
        Patterns: []string{"user.created.v1"},
    }
    router.Register(subscriber)

    event := NewEvent("user.created.v1", nil)
    err := router.Route(event)

    assert.NoError(t, err)
    assert.Equal(t, 1, subscriber.HandleCallCount)
}

func TestRouter_Route_WildcardPrefix(t *testing.T) {
    router := NewRouter()
    subscriber := &MockSubscriber{
        Patterns: []string{"user.*"},
    }
    router.Register(subscriber)

    tests := []struct {
        eventName   string
        shouldMatch bool
    }{
        {"user.created.v1", true},
        {"user.updated.v1", true},
        {"user.deleted.v2", true},
        {"org.created.v1", false},
    }

    for _, tt := range tests {
        subscriber.HandleCallCount = 0
        event := NewEvent(tt.eventName, nil)
        router.Route(event)

        if tt.shouldMatch {
            assert.Equal(t, 1, subscriber.HandleCallCount,
                "Expected %s to match user.*", tt.eventName)
        } else {
            assert.Equal(t, 0, subscriber.HandleCallCount,
                "Expected %s to NOT match user.*", tt.eventName)
        }
    }
}

func TestRouter_Route_WildcardSuffix(t *testing.T) {
    router := NewRouter()
    subscriber := &MockSubscriber{
        Patterns: []string{"*.created.v1"},
    }
    router.Register(subscriber)

    tests := []struct {
        eventName   string
        shouldMatch bool
    }{
        {"user.created.v1", true},
        {"org.created.v1", true},
        {"profile.created.v1", true},
        {"user.updated.v1", false},
        {"user.created.v2", false},
    }

    for _, tt := range tests {
        subscriber.HandleCallCount = 0
        event := NewEvent(tt.eventName, nil)
        router.Route(event)

        if tt.shouldMatch {
            assert.Equal(t, 1, subscriber.HandleCallCount,
                "Expected %s to match *.created.v1", tt.eventName)
        } else {
            assert.Equal(t, 0, subscriber.HandleCallCount,
                "Expected %s to NOT match *.created.v1", tt.eventName)
        }
    }
}

func TestRouter_Route_MultipleSubscribers(t *testing.T) {
    router := NewRouter()

    subscriber1 := &MockSubscriber{Patterns: []string{"user.*"}}
    subscriber2 := &MockSubscriber{Patterns: []string{"user.created.*"}}
    subscriber3 := &MockSubscriber{Patterns: []string{"*.created.v1"}}

    router.Register(subscriber1)
    router.Register(subscriber2)
    router.Register(subscriber3)

    event := NewEvent("user.created.v1", nil)
    err := router.Route(event)

    assert.NoError(t, err)
    assert.Equal(t, 1, subscriber1.HandleCallCount) // Matches user.*
    assert.Equal(t, 1, subscriber2.HandleCallCount) // Matches user.created.*
    assert.Equal(t, 1, subscriber3.HandleCallCount) // Matches *.created.v1
}
```

#### 4. Adapter Tests (MemoryAdapter Example)

```go
// contracts/events/adapters/memory/memory_test.go

func TestMemoryAdapter_PublishAndSubscribe(t *testing.T) {
    adapter := NewMemoryAdapter()
    defer adapter.Close()

    ctx := context.Background()

    // Subscribe
    eventChan, err := adapter.Subscribe(ctx)
    assert.NoError(t, err)
    assert.NotNil(t, eventChan)

    // Publish
    event := NewEvent("test.v1", map[string]interface{}{"foo": "bar"})
    err = adapter.Publish(ctx, event)
    assert.NoError(t, err)

    // Receive
    select {
    case received := <-eventChan:
        assert.Equal(t, event.ID, received.ID)
        assert.Equal(t, event.Name, received.Name)
        assert.Equal(t, event.Payload, received.Payload)
    case <-time.After(1 * time.Second):
        t.Fatal("Timeout waiting for event")
    }
}

func TestMemoryAdapter_PublishBeforeSubscribe(t *testing.T) {
    adapter := NewMemoryAdapter()
    defer adapter.Close()

    ctx := context.Background()

    // Publish before subscribe - should be buffered
    event := NewEvent("test.v1", nil)
    err := adapter.Publish(ctx, event)
    assert.NoError(t, err)

    // Subscribe
    eventChan, err := adapter.Subscribe(ctx)
    assert.NoError(t, err)

    // Should receive buffered event
    select {
    case received := <-eventChan:
        assert.Equal(t, event.ID, received.ID)
    case <-time.After(1 * time.Second):
        t.Fatal("Timeout waiting for buffered event")
    }
}

func TestMemoryAdapter_Close(t *testing.T) {
    adapter := NewMemoryAdapter()

    ctx := context.Background()
    eventChan, _ := adapter.Subscribe(ctx)

    // Close adapter
    err := adapter.Close()
    assert.NoError(t, err)

    // Channel should be closed
    _, ok := <-eventChan
    assert.False(t, ok, "Channel should be closed")

    // Publish should fail
    event := NewEvent("test.v1", nil)
    err = adapter.Publish(ctx, event)
    assert.Error(t, err)
    assert.ErrorIs(t, err, ErrAdapterClosed)
}

func TestMemoryAdapter_IdempotentClose(t *testing.T) {
    adapter := NewMemoryAdapter()

    // Close multiple times should not panic
    err := adapter.Close()
    assert.NoError(t, err)

    err = adapter.Close()
    assert.NoError(t, err)
}

func TestMemoryAdapter_Name(t *testing.T) {
    adapter := NewMemoryAdapter()
    assert.Equal(t, "memory", adapter.Name())
}

func TestMemoryAdapter_ConcurrentPublish(t *testing.T) {
    adapter := NewMemoryAdapter()
    defer adapter.Close()

    ctx := context.Background()
    eventChan, _ := adapter.Subscribe(ctx)

    // Publish 100 events concurrently
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            event := NewEvent("test.v1", map[string]interface{}{"id": id})
            adapter.Publish(ctx, event)
        }(i)
    }

    // Wait for all publishes
    wg.Wait()

    // Receive all events
    received := 0
    timeout := time.After(2 * time.Second)
    for i := 0; i < 100; i++ {
        select {
        case <-eventChan:
            received++
        case <-timeout:
            t.Fatalf("Only received %d/100 events", received)
        }
    }

    assert.Equal(t, 100, received)
}
```

#### 5. Listener Tests

```go
// contracts/events/listener_test.go

func TestListener_RegisterSubscriber(t *testing.T) {
    adapter := &MockAdapter{}
    listener := NewListener(adapter, 10)

    subscriber := &MockSubscriber{Patterns: []string{"user.*"}}
    err := listener.RegisterSubscriber(subscriber)

    assert.NoError(t, err)
}

func TestListener_Listen_ProcessesEvents(t *testing.T) {
    adapter := NewMemoryAdapter()
    defer adapter.Close()

    listener := NewListener(adapter, 2) // 2 workers

    subscriber := &MockSubscriber{
        Patterns: []string{"test.*"},
    }
    listener.RegisterSubscriber(subscriber)

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Start listener
    go listener.Listen(ctx)

    // Publish events
    for i := 0; i < 10; i++ {
        event := NewEvent("test.event.v1", map[string]interface{}{"id": i})
        adapter.Publish(ctx, event)
    }

    // Wait for processing
    time.Sleep(100 * time.Millisecond)

    assert.Equal(t, 10, subscriber.HandleCallCount)
}

func TestListener_Listen_WorkerPool(t *testing.T) {
    adapter := NewMemoryAdapter()
    defer adapter.Close()

    listener := NewListener(adapter, 5) // 5 workers

    processedBy := make(map[int]bool)
    var mu sync.Mutex

    subscriber := &MockSubscriber{
        Patterns: []string{"*"},
        HandleFunc: func(event Event) error {
            // Track which worker processed this
            mu.Lock()
            workerID := getWorkerID() // Would need to pass this
            processedBy[workerID] = true
            mu.Unlock()
            time.Sleep(10 * time.Millisecond) // Simulate work
            return nil
        },
    }
    listener.RegisterSubscriber(subscriber)

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go listener.Listen(ctx)

    // Publish 50 events
    for i := 0; i < 50; i++ {
        event := NewEvent("test.v1", nil)
        adapter.Publish(ctx, event)
    }

    time.Sleep(1 * time.Second)

    // Should have used multiple workers
    mu.Lock()
    workerCount := len(processedBy)
    mu.Unlock()

    assert.Greater(t, workerCount, 1, "Should use multiple workers")
}
```

---

## Mock Implementations for Testing

### MockAdapter

```go
// contracts/events/testing/mock_adapter.go

package testing

import (
    "context"
    "sync"

    "github.com/endor42/common-go/contracts/events"
)

// MockAdapter is a mock implementation of Adapter for testing.
type MockAdapter struct {
    mu                sync.Mutex
    PublishCallCount  int
    LastPublishedEvent events.Event
    PublishError      error
    SubscribeCalled   bool
    CloseCalled       bool
    eventChan         chan events.Event
    closed            bool
}

func NewMockAdapter() *MockAdapter {
    return &MockAdapter{
        eventChan: make(chan events.Event, 100),
    }
}

func (m *MockAdapter) Publish(ctx context.Context, event events.Event) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    if m.closed {
        return events.ErrAdapterClosed
    }

    m.PublishCallCount++
    m.LastPublishedEvent = event

    if m.PublishError != nil {
        return m.PublishError
    }

    // Send to channel if subscribed
    select {
    case m.eventChan <- event:
    default:
        // Channel full, drop event
    }

    return nil
}

func (m *MockAdapter) Subscribe(ctx context.Context) (<-chan events.Event, error) {
    m.mu.Lock()
    defer m.mu.Unlock()

    if m.closed {
        return nil, events.ErrAdapterClosed
    }

    m.SubscribeCalled = true
    return m.eventChan, nil
}

func (m *MockAdapter) Close() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    if m.closed {
        return nil // Idempotent
    }

    m.closed = true
    m.CloseCalled = true
    close(m.eventChan)
    return nil
}

func (m *MockAdapter) Name() string {
    return "mock"
}
```

### MockSubscriber

```go
// contracts/events/testing/mock_subscriber.go

package testing

import (
    "sync"

    "github.com/endor42/common-go/contracts/events"
)

// MockSubscriber is a mock implementation of Subscriber for testing.
type MockSubscriber struct {
    mu              sync.Mutex
    Patterns        []string
    HandleCallCount int
    LastEvent       events.Event
    HandleError     error
    HandleFunc      func(events.Event) error
}

func (m *MockSubscriber) GetSubscribedEvents() []string {
    return m.Patterns
}

func (m *MockSubscriber) Handle(event events.Event) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    m.HandleCallCount++
    m.LastEvent = event

    if m.HandleFunc != nil {
        return m.HandleFunc(event)
    }

    if m.HandleError != nil {
        return m.HandleError
    }

    return nil
}

func (m *MockSubscriber) GetCallCount() int {
    m.mu.Lock()
    defer m.mu.Unlock()
    return m.HandleCallCount
}

func (m *MockSubscriber) Reset() {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.HandleCallCount = 0
    m.LastEvent = events.Event{}
}
```

---

## Integration Tests

Integration tests verify adapters work with real transports.

### Redis Stream Integration Test

```go
// contracts/events/adapters/redis/integration_test.go
// +build integration

package redis_test

import (
    "context"
    "testing"
    "time"

    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/redis"
    goredis "github.com/redis/go-redis/v9"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func setupRedis(t *testing.T) *goredis.Client {
    client := goredis.NewClient(&goredis.Options{
        Addr: "localhost:6379",
    })

    ctx := context.Background()
    err := client.Ping(ctx).Err()
    require.NoError(t, err, "Redis must be running on localhost:6379")

    // Clean up test streams
    client.Del(ctx, "test:events")

    return client
}

func TestRedisStreamAdapter_Integration_PublishAndSubscribe(t *testing.T) {
    client := setupRedis(t)
    defer client.Close()

    ctx := context.Background()

    // Create adapter
    adapter, err := redis.NewStreamAdapter(client, redis.StreamConfig{
        StreamName:    "test:events",
        ConsumerGroup: "test-group",
        ConsumerName:  "test-consumer",
    })
    require.NoError(t, err)
    defer adapter.Close()

    // Subscribe
    eventChan, err := adapter.Subscribe(ctx)
    require.NoError(t, err)

    // Publish event
    event := events.NewEvent("user.created.v1", map[string]interface{}{
        "user_id": "usr_123",
        "email":   "test@example.com",
    })

    err = adapter.Publish(ctx, event)
    require.NoError(t, err)

    // Receive event
    select {
    case received := <-eventChan:
        assert.Equal(t, event.Name, received.Name)
        assert.Equal(t, event.Payload, received.Payload)

        // ACK the message
        err = received.Ack(ctx)
        assert.NoError(t, err)

    case <-time.After(5 * time.Second):
        t.Fatal("Timeout waiting for event from Redis")
    }
}

func TestRedisStreamAdapter_Integration_ConsumerGroups(t *testing.T) {
    client := setupRedis(t)
    defer client.Close()

    ctx := context.Background()

    // Create two consumers in same group
    adapter1, err := redis.NewStreamAdapter(client, redis.StreamConfig{
        StreamName:    "test:events",
        ConsumerGroup: "test-group",
        ConsumerName:  "consumer-1",
    })
    require.NoError(t, err)
    defer adapter1.Close()

    adapter2, err := redis.NewStreamAdapter(client, redis.StreamConfig{
        StreamName:    "test:events",
        ConsumerGroup: "test-group",
        ConsumerName:  "consumer-2",
    })
    require.NoError(t, err)
    defer adapter2.Close()

    eventChan1, _ := adapter1.Subscribe(ctx)
    eventChan2, _ := adapter2.Subscribe(ctx)

    // Publish 10 events
    for i := 0; i < 10; i++ {
        event := events.NewEvent("test.v1", map[string]interface{}{"id": i})
        adapter1.Publish(ctx, event)
    }

    // Both consumers should receive some events (load balanced)
    count1 := 0
    count2 := 0

    timeout := time.After(5 * time.Second)
    for i := 0; i < 10; i++ {
        select {
        case event := <-eventChan1:
            count1++
            event.Ack(ctx)
        case event := <-eventChan2:
            count2++
            event.Ack(ctx)
        case <-timeout:
            t.Fatal("Timeout receiving events")
        }
    }

    assert.Equal(t, 10, count1+count2)
    assert.Greater(t, count1, 0, "Consumer 1 should receive some events")
    assert.Greater(t, count2, 0, "Consumer 2 should receive some events")
}
```

---

## Summary of Adapter Interface

### Core Interface (Required)

```go
type Adapter interface {
    Publish(ctx context.Context, event Event) error
    Subscribe(ctx context.Context) (<-chan Event, error)
    Close() error
    Name() string
}
```

### Event ACK Support (Built-in)

```go
// Event has built-in ACK/NACK via functions
type Event struct {
    // ... fields ...
    ackFunc  func(ctx context.Context) error
    nackFunc func(ctx context.Context) error
}

// Usage:
event.Ack(ctx)   // Acknowledge
event.Nack(ctx)  // Negative acknowledge
```

### Testing Approach

**Unit Tests:**
- ✅ Test each component in isolation
- ✅ Use MockAdapter and MockSubscriber
- ✅ Test thread safety
- ✅ Test error conditions
- ✅ Test pattern matching

**Integration Tests:**
- ✅ Test with real Redis (tagged `integration`)
- ✅ Test consumer groups
- ✅ Test ACK/NACK behavior
- ✅ Run in CI with docker-compose

---

**Status:** ✅ Adapter interface fully defined
**Deliverables:**
- Complete interface with exact signatures
- ACK/NACK support via Event methods
- Comprehensive unit test examples
- Mock implementations for testing
- Integration test examples

**Next:** Ready to begin Phase 1 implementation!

