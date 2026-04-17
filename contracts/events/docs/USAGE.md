# Event Dispatcher Usage Guide

Complete guide to using the event dispatcher system.

## Table of Contents

- [Quick Start](#quick-start)
- [Core Concepts](#core-concepts)
- [Publishing Events](#publishing-events)
- [Subscribing to Events](#subscribing-to-events)
- [Pattern Matching](#pattern-matching)
- [Adapters](#adapters)
- [Error Handling](#error-handling)
- [Testing](#testing)

---

## Quick Start

### Installation

```bash
go get github.com/endor42/common-go/contracts/events
```

### Basic Example (5 minutes)

```go
package main

import (
    "context"
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/memory"
)

// 1. Define a subscriber
type EmailSubscriber struct{}

func (s *EmailSubscriber) GetSubscribedEvents() []string {
    return []string{"user.created.v1"}
}

func (s *EmailSubscriber) Handle(event *events.Event) error {
    // Process the event
    return nil
}

func main() {
    // 2. Create adapter and dispatcher
    adapter := memory.NewAdapter()
    dispatcher := events.NewDispatcher()
    dispatcher.RegisterAdapter(adapter)

    // 3. Create listener and register subscriber
    listener := events.NewListener(adapter, 10)
    listener.RegisterSubscriber(&EmailSubscriber{})

    // 4. Start listening
    ctx := context.Background()
    go listener.Listen(ctx)

    // 5. Publish events
    event := events.NewEvent("user.created.v1", map[string]interface{}{
        "user_id": "usr_123",
        "email":   "test@example.com",
    })
    dispatcher.Dispatch(ctx, event)
}
```

---

## Core Concepts

### Event

An event represents something that happened in your system.

```go
type Event struct {
    ID       string      // Unique identifier (UUID)
    Name     string      // Event name (e.g., "user.created.v1")
    Payload  interface{} // Event data
    Metadata Metadata    // Timestamp, correlation ID, etc.
}
```

### Event Naming Convention

Format: `{domain}.{action}.{version}`

- **domain**: Lowercase, singular (user, order, payment)
- **action**: Lowercase, past tense (created, updated, deleted)
- **version**: v + number (v1, v2, v3)

**Examples:**
- ✅ `user.created.v1`
- ✅ `order.completed.v2`
- ✅ `payment.processed.v1`
- ❌ `UserCreated` (wrong format)
- ❌ `user_created` (use dots, not underscores)

### Dispatcher

The dispatcher sends events to adapters (publishers).

```go
dispatcher := events.NewDispatcher()
dispatcher.RegisterAdapter(adapter)
dispatcher.Dispatch(ctx, event)
```

### Listener

The listener receives events from adapters and routes them to subscribers.

```go
listener := events.NewListener(adapter, workerCount)
listener.RegisterSubscriber(subscriber)
listener.Listen(ctx)
```

### Subscriber

A subscriber handles specific events.

```go
type Subscriber interface {
    GetSubscribedEvents() []string
    Handle(event *Event) error
}
```

---

## Publishing Events

### Create an Event

```go
event := events.NewEvent("user.created.v1", map[string]interface{}{
    "user_id": "usr_123",
    "email":   "alice@example.com",
    "name":    "Alice Smith",
})
```

### Add Metadata

```go
event := events.NewEvent("user.created.v1", payload).
    WithCorrelationID("req_abc_123").
    WithSource("api.users.handler").
    WithCausationID("evt_parent_id")
```

**Metadata Fields:**
- `CorrelationID`: Track related events across services
- `Source`: Identify which service/component created the event
- `CausationID`: ID of the event that caused this event
- `Timestamp`: Auto-set to current UTC time
- `Version`: Auto-extracted from event name

### Dispatch the Event

```go
ctx := context.Background()
err := dispatcher.Dispatch(ctx, event)
if err != nil {
    log.Printf("Failed to dispatch: %v", err)
}
```

### Dispatch with Timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

err := dispatcher.Dispatch(ctx, event)
```

---

## Subscribing to Events

### Define a Subscriber

```go
type EmailSubscriber struct {
    emailService EmailService
}

func (s *EmailSubscriber) GetSubscribedEvents() []string {
    return []string{"user.created.v1", "user.verified.v1"}
}

func (s *EmailSubscriber) Handle(event *events.Event) error {
    // Type assert the payload
    payload, ok := event.Payload.(map[string]interface{})
    if !ok {
        return fmt.Errorf("invalid payload")
    }

    email := payload["email"].(string)

    switch event.Name {
    case "user.created.v1":
        return s.emailService.SendWelcome(email)
    case "user.verified.v1":
        return s.emailService.SendConfirmation(email)
    }

    return nil
}
```

### Register the Subscriber

```go
listener := events.NewListener(adapter, 10)
listener.RegisterSubscriber(&EmailSubscriber{emailService: svc})
```

### Start Listening

```go
ctx := context.Background()
if err := listener.Listen(ctx); err != nil {
    log.Fatalf("Listener error: %v", err)
}
```

### Graceful Shutdown

```go
ctx, cancel := context.WithCancel(context.Background())

go listener.Listen(ctx)

// Later, to stop:
cancel()
```

---

## Pattern Matching

Subscribers can use wildcards to match multiple events.

### Exact Match

```go
func (s *Subscriber) GetSubscribedEvents() []string {
    return []string{"user.created.v1"}
}
```

Matches: `user.created.v1` only

### Prefix Wildcard

```go
func (s *Subscriber) GetSubscribedEvents() []string {
    return []string{"user.*"}
}
```

Matches: `user.created.v1`, `user.updated.v1`, `user.deleted.v1`

### Suffix Wildcard

```go
func (s *Subscriber) GetSubscribedEvents() []string {
    return []string{"*.created.v1"}
}
```

Matches: `user.created.v1`, `order.created.v1`, `payment.created.v1`

### Catch-All

```go
func (s *Subscriber) GetSubscribedEvents() []string {
    return []string{"*"}
}
```

Matches: All events (use sparingly for audit logging)

### Multiple Patterns

```go
func (s *Subscriber) GetSubscribedEvents() []string {
    return []string{
        "user.created.v1",
        "user.updated.v1",
        "profile.*",
    }
}
```

---

## Adapters

Adapters handle the actual message transport.

### Memory Adapter (Testing/Development)

```go
import "github.com/endor42/common-go/contracts/events/adapters/memory"

adapter := memory.NewAdapter()
defer adapter.Close()
```

**Use for:**
- Unit tests
- Integration tests
- Local development
- Examples

**Not for production!** (in-memory only, no persistence)

### Redis Stream Adapter (Production)

```go
import (
    "github.com/endor42/common-go/contracts/events/adapters/redis"
    goredis "github.com/redis/go-redis/v9"
)

// Create Redis client
client := goredis.NewClient(&goredis.Options{
    Addr: "localhost:6379",
})

// Create adapter
config := redis.DefaultStreamConfig(
    "events",        // Stream name
    "my-service",    // Consumer group
    "worker-1",      // Consumer name (unique per instance)
)

adapter, err := redis.NewStreamAdapter(client, config)
if err != nil {
    log.Fatal(err)
}
defer adapter.Close()
```

**Features:**
- Persistent events
- Automatic retries
- Dead Letter Queue
- Consumer groups
- Load balancing

**Configuration:**

```go
config := redis.StreamConfig{
    StreamName:       "events",
    ConsumerGroup:    "my-service",
    ConsumerName:     "worker-1",
    MaxRetries:       5,                // Retry up to 5 times
    RetryTimeout:     30 * time.Second, // Retry after 30s
    ClaimMinIdleTime: 1 * time.Minute,  // Claim after 1min
    DLQEnabled:       true,             // Enable DLQ
    DLQStreamName:    "events:dlq",     // DLQ stream name
}
```

---

## Error Handling

### Subscriber Errors

If a subscriber returns an error, the event will be NACKed and retried (Redis adapter).

```go
func (s *EmailSubscriber) Handle(event *events.Event) error {
    if err := s.sendEmail(); err != nil {
        // Event will be retried
        return fmt.Errorf("failed to send email: %w", err)
    }
    return nil
}
```

### Dispatch Errors

```go
err := dispatcher.Dispatch(ctx, event)
if err != nil {
    // Check error type
    switch {
    case errors.Is(err, events.ErrNoAdapters):
        log.Error("No adapters registered")
    case errors.Is(err, events.ErrNilEvent):
        log.Error("Event is nil")
    default:
        log.Errorf("Dispatch failed: %v", err)
    }
}
```

### Context Cancellation

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

err := dispatcher.Dispatch(ctx, event)
if errors.Is(err, context.DeadlineExceeded) {
    log.Error("Dispatch timeout")
}
```

### Retries (Redis Adapter)

Events are automatically retried:
1. Subscriber fails → NACK
2. Message stays in pending list
3. Background worker claims after RetryTimeout
4. Event redelivered
5. Repeat up to MaxRetries
6. After MaxRetries → move to DLQ

### Dead Letter Queue

Failed events after max retries:

```go
// Read DLQ messages
dlqMessages, err := client.XRange(ctx, "events:dlq", "-", "+").Result()
for _, msg := range dlqMessages {
    eventData := msg.Values["event"].(string)
    retryCount := msg.Values["retry_count"]
    // Handle or log failed event
}
```

---

## Testing

### Unit Testing Subscribers

```go
func TestEmailSubscriber_Handle(t *testing.T) {
    subscriber := &EmailSubscriber{
        emailService: mockEmailService{},
    }

    event := events.NewEvent("user.created.v1", map[string]interface{}{
        "email": "test@example.com",
    })

    err := subscriber.Handle(event)
    assert.NoError(t, err)
}
```

### Integration Testing

```go
func TestEventFlow(t *testing.T) {
    // Use memory adapter for testing
    adapter := memory.NewAdapter()
    defer adapter.Close()

    dispatcher := events.NewDispatcher()
    dispatcher.RegisterAdapter(adapter)

    listener := events.NewListener(adapter, 5)
    subscriber := &TestSubscriber{received: make(chan *events.Event, 1)}
    listener.RegisterSubscriber(subscriber)

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go listener.Listen(ctx)

    // Publish event
    event := events.NewEvent("test.v1", nil)
    err := dispatcher.Dispatch(ctx, event)
    assert.NoError(t, err)

    // Wait for event
    select {
    case received := <-subscriber.received:
        assert.Equal(t, event.ID, received.ID)
    case <-time.After(1 * time.Second):
        t.Fatal("Timeout waiting for event")
    }
}
```

### Testing with Redis (Integration Tests)

```go
// +build integration

func TestRedisIntegration(t *testing.T) {
    client := goredis.NewClient(&goredis.Options{
        Addr: "localhost:6379",
    })
    defer client.Close()

    config := redis.DefaultStreamConfig("test-stream", "test-group", "test-consumer")
    adapter, err := redis.NewStreamAdapter(client, config)
    require.NoError(t, err)
    defer adapter.Close()

    // Test event flow...
}
```

---

## Best Practices

### Event Naming
- ✅ Use versioning (`v1`, `v2`)
- ✅ Use past tense (`created`, not `create`)
- ✅ Keep names short and descriptive
- ❌ Don't include IDs in event names

### Payload
- ✅ Use JSON-serializable types
- ✅ Include all necessary data
- ✅ Version your payload schemas
- ❌ Don't include sensitive data (passwords, tokens)

### Subscribers
- ✅ Keep handlers fast (< 100ms ideal)
- ✅ Use idempotent handlers
- ✅ Validate payload before processing
- ❌ Don't do long-running work (use job queues)

### Error Handling
- ✅ Return errors for retriable failures
- ✅ Log errors with context
- ✅ Monitor DLQ depth
- ❌ Don't swallow errors silently

### Worker Pool
- For I/O-bound work: 2-5x CPU cores
- For CPU-bound work: 1x CPU cores
- Monitor queue depth metrics

---

## Next Steps

- [Metrics Guide](METRICS.md) - Monitoring and observability
- [Examples](../examples/) - Complete code examples
- [Best Practices](BEST_PRACTICES.md) - Production deployment guide
- [Troubleshooting](TROUBLESHOOTING.md) - Common issues and solutions

