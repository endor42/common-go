# Event Dispatcher System - Design Document

## 📋 Overview

A flexible, adapter-based event dispatcher system inspired by Symfony's Event Dispatcher component, designed for Go microservices architecture.

**Status:** 🔵 Planning Phase  
**Version:** 1.0.0  
**Last Updated:** 2026-04-16

---

## 🎯 Goals

1. **Decoupled Architecture** - Services communicate via events without direct dependencies
2. **Transport Agnostic** - Support multiple adapters (Redis, Google PubSub, Memory, etc.)
3. **Pattern-Based Routing** - Subscribers register for event patterns (wildcards supported)
4. **Scalable** - Efficient routing minimizes waste and enables horizontal scaling
5. **Observable** - Full metrics and tracing support
6. **Testable** - In-memory adapter for easy testing

---

## 🏗️ Architecture

### High-Level Components

```
┌─────────────────────────────────────────────────────────────┐
│                      PRODUCER SIDE                          │
│  ┌──────────────┐        ┌──────────────────┐              │
│  │   Handler    │───────▶│ EventDispatcher  │              │
│  │   /Model     │        └────────┬─────────┘              │
│  └──────────────┘                 │                        │
│                          ┌─────────▼──────────┐             │
│                          │   Adapter Layer    │             │
│                          │ (Redis/PubSub/etc) │             │
│                          └─────────┬──────────┘             │
└──────────────────────────────────────│────────────────────────┘
                                      │
                          ┌───────────▼───────────┐
                          │  Transport Layer      │
                          │  (Redis/PubSub/etc)   │
                          └───────────┬───────────┘
                                      │
┌──────────────────────────────────────│────────────────────────┐
│                      CONSUMER SIDE   ▼                        │
│                          ┌──────────────────┐                 │
│                          │  EventListener   │                 │
│                          └────────┬─────────┘                 │
│                          ┌────────▼─────────┐                 │
│                          │   EventRouter    │                 │
│                          │ Pattern Matching │                 │
│                          └────┬─────┬───┬───┘                 │
│                    ┌──────────┘     │   └──────────┐          │
│                    ▼                ▼              ▼          │
│            ┌──────────────┐  ┌──────────┐  ┌──────────┐      │
│            │UserSubscriber│  │  Email   │  │  Audit   │      │
│            │  user.*      │  │user.creat│  │*.created │      │
│            └──────────────┘  └──────────┘  └──────────┘      │
└─────────────────────────────────────────────────────────────┘
```

---

## 📦 Core Interfaces

### 1. Event

The message being dispatched.

```go
type Event interface {
    GetName() string
    GetPayload() interface{}
    GetMetadata() Metadata
}

type Metadata struct {
    Timestamp     time.Time
    CorrelationID string
    Source        string
    Version       string
}
```

### 2. EventDispatcher

Producer-side component that dispatches events.

```go
type EventDispatcher interface {
    Dispatch(event Event) error
    RegisterAdapter(adapter Adapter) error
}
```

### 3. Adapter

Transport layer abstraction.

```go
type Adapter interface {
    Publish(event Event) error
    Subscribe(patterns []string) (<-chan Event, error)
    Close() error
}
```

### 4. EventListener

Consumer-side component that receives events.

```go
type EventListener interface {
    RegisterSubscriber(subscriber Subscriber) error
    Listen(ctx context.Context) error
    Stop() error
}
```

### 5. EventRouter

Routes events to appropriate subscribers based on patterns.

```go
type EventRouter interface {
    Register(patterns []string, subscriber Subscriber) error
    Route(event Event) error
    MatchPattern(eventName string, pattern string) bool
}
```

### 6. Subscriber

Handles events.

```go
type Subscriber interface {
    GetSubscribedEvents() []string
    Handle(event Event) error
}
```

---

## 🎯 Pattern Matching

Subscribers register for event patterns. The router supports:

| Pattern | Matches | Example |
|---------|---------|---------|
| `user.created` | Exact match | `user.created` only |
| `user.*` | Prefix wildcard | `user.created`, `user.updated`, `user.deleted` |
| `*.created` | Suffix wildcard | `user.created`, `org.created`, `profile.created` |
| `*` | All events | Everything (use sparingly!) |

**Pattern Priority:**
1. Exact match (highest priority)
2. Prefix wildcard
3. Suffix wildcard
4. Catch-all (lowest priority)

---

## 🔌 Adapter Implementations

### Adapter Types

Adapters fall into two categories:

**Testing/Development Adapters** (No persistence, no retries):
- Fire-and-forget delivery
- Events lost if subscriber fails
- Fast and simple
- **Use case:** Testing and local development only

**Production Adapters** (Persistent, ACK-based, auto-retry):
- Durable storage
- Message acknowledgment (ACK/NACK)
- Automatic retries with configurable backoff
- Dead Letter Queue support
- **Use case:** Production deployments

### Planned Adapters

1. **MemoryAdapter** (Testing/Development)
   - In-process Go channels
   - No persistence
   - No acknowledgment or retries
   - Fast, zero network overhead
   - **Use case:** Unit tests, local development

2. **RedisPubSubAdapter** (Testing/Development)
   - Redis PUBLISH/SUBSCRIBE
   - No persistence (fire-and-forget)
   - No acknowledgment or retries
   - Fast, real Redis transport
   - **Use case:** Integration tests, local development with Redis

3. **RedisStreamAdapter** (Production)
   - Redis Streams with consumer groups
   - Persistent (survives restarts)
   - ACK-based with automatic retries
   - Consumer groups for load balancing
   - Dead Letter Queue support
   - **Use case:** Production (single region/datacenter)

4. **PubSubAdapter** (Production - Future)
   - Google Cloud Pub/Sub
   - Durable, persistent storage
   - At-least-once delivery guarantee
   - Cross-datacenter, multi-region
   - Message retention and replay
   - **Use case:** Production (multi-region deployments)

5. **Future Adapters**: Kafka, RabbitMQ, NATS, AWS SNS/SQS

---

## 🎬 Usage Examples

### Producer Side (Dispatching Events)

```go
package main

import (
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/redis"
)

func main() {
    // Initialize dispatcher
    dispatcher := events.NewDispatcher()

    // Register Redis adapter
    redisAdapter := redis.NewAdapter(redisClient, "events")
    dispatcher.RegisterAdapter(redisAdapter)

    // Dispatch an event from handler/model
    event := events.NewEvent("user.created", map[string]interface{}{
        "user_id": "user_123",
        "email": "john@example.com",
        "organisation": "org_456",
    })

    err := dispatcher.Dispatch(event)
    if err != nil {
        log.Errorf("Failed to dispatch event: %v", err)
    }
}
```

### Consumer Side (Listening to Events)

```go
package main

import (
    "context"
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/redis"
)

func main() {
    // Initialize listener
    redisAdapter := redis.NewAdapter(redisClient, "events")
    listener := events.NewListener(redisAdapter)

    // Create and register subscribers
    userSubscriber := &UserSubscriber{userModel: userModel}
    emailSubscriber := &EmailSubscriber{emailService: emailService}
    auditSubscriber := &AuditSubscriber{auditLogger: auditLogger}

    listener.RegisterSubscriber(userSubscriber)   // Subscribes to: user.*
    listener.RegisterSubscriber(emailSubscriber)  // Subscribes to: user.created
    listener.RegisterSubscriber(auditSubscriber)  // Subscribes to: *.created

    // Start listening (blocks)
    ctx := context.Background()
    if err := listener.Listen(ctx); err != nil {
        log.Fatalf("Listener failed: %v", err)
    }
}
```

### Creating a Subscriber

```go
package subscribers

import (
    "fmt"
    "github.com/endor42/common-go/contracts/events"
)

type EmailSubscriber struct {
    emailService EmailService
}

// GetSubscribedEvents returns the event patterns this subscriber handles
func (s *EmailSubscriber) GetSubscribedEvents() []string {
    return []string{"user.created", "user.verified"}
}

// Handle processes the event
func (s *EmailSubscriber) Handle(event events.Event) error {
    switch event.GetName() {
    case "user.created":
        return s.onUserCreated(event)
    case "user.verified":
        return s.onUserVerified(event)
    default:
        return fmt.Errorf("unhandled event: %s", event.GetName())
    }
}

func (s *EmailSubscriber) onUserCreated(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    email := payload["email"].(string)

    return s.emailService.SendWelcomeEmail(email)
}

func (s *EmailSubscriber) onUserVerified(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    email := payload["email"].(string)

    return s.emailService.SendVerificationSuccessEmail(email)
}
```

---

## 🔄 Event Flow Diagram

See [DIAGRAMS.md](./DIAGRAMS.md) for visual representations of:
- Approach comparison (Broadcast vs Targeted)
- Complete architecture diagram
- Performance comparison
- Component structure (class diagram)

---

## 🚀 Features & Capabilities

### ✅ Core Features (v1.0)

- **Multiple Adapters**: Redis, Google PubSub, In-Memory
- **Pattern Matching**: Wildcards, exact match, priority-based routing
- **Correlation IDs**: Track event chains across services
- **Metadata**: Timestamp, source, version tracking
- **Graceful Shutdown**: Clean adapter closure
- **Context Support**: Cancellation and timeouts

### 🔮 Future Features (v2.0+)

- **Event Versioning**: `user.created.v2` for backward compatibility
- **Priority Subscribers**: Some subscribers process before others
- **Retry Logic**: Exponential backoff for failed handlers
- **Dead Letter Queue**: Failed events for manual review
- **Circuit Breaker**: Prevent cascading failures
- **Event Batching**: Batch multiple events for efficiency
- **Event Replay**: Replay events from a specific timestamp
- **Schema Validation**: Validate event payloads against JSON schemas

---

## 📊 Performance Considerations

### Recommended Approach: Targeted Subscription

**Why Targeted Routing?**
- 75-90% reduction in network traffic
- Only relevant subscribers are invoked
- Clear ownership and debugging
- Matches industry standards (Symfony, Laravel, NestJS)

**Performance Metrics:**
- **Broadcast approach**: 100 events/sec × 10 subscribers = 1000 messages (80% wasted)
- **Targeted approach**: 100 events/sec × 2.5 avg matches = 250 messages (0% wasted)

### Scalability

- **Horizontal Scaling**: Add more consumer instances
- **Vertical Scaling**: Increase goroutines per consumer
- **Adapter Selection**: Choose based on requirements
  - Redis: Low latency, same datacenter
  - PubSub: Durability, cross-region, persistence

---

## 🔒 Error Handling

### Dispatcher Errors

```go
// If adapter.Publish fails, event is lost (fire-and-forget by default)
err := dispatcher.Dispatch(event)
if err != nil {
    // Log error, emit metric, etc.
    // Consider implementing retry logic in v2.0
}
```

### Subscriber Errors

```go
// If subscriber.Handle fails, error is logged
// Event is NOT retried (by default)
// Future: Dead Letter Queue for failed events
err := subscriber.Handle(event)
if err != nil {
    log.Errorf("Failed to handle event %s: %v", event.GetName(), err)
    // Emit metric: events_failed_total{subscriber="email"}
}
```

---

## 📈 Metrics & Observability

### Dispatcher Metrics

```promql
# Events dispatched
events_dispatched_total{event_name="user.created", adapter="redis"}

# Events failed to dispatch
events_dispatch_failed_total{event_name="user.created", adapter="redis", error_type="timeout"}
```

### Listener Metrics

```promql
# Events received
events_received_total{event_name="user.created", adapter="redis"}

# Events routed
events_routed_total{event_name="user.created", subscriber="email"}

# Events handled successfully
events_handled_total{event_name="user.created", subscriber="email"}

# Events failed to handle
events_failed_total{event_name="user.created", subscriber="email", error_type="smtp_error"}

# Event processing duration
events_duration_seconds{event_name="user.created", subscriber="email"}
```

---

## 🧪 Testing Strategy

### Unit Tests

- Pattern matching logic
- Router registration and routing
- Event serialization/deserialization

### Integration Tests

- MemoryAdapter end-to-end tests
- Multiple subscribers receiving events
- Pattern matching with real events

### Adapter Tests

- Redis connection and pub/sub
- PubSub connection and message delivery
- Error handling and reconnection

---

## 🗂️ Package Structure

```
contracts/events/
├── DESIGN.md              # This file - design documentation
├── DIAGRAMS.md            # Visual diagrams (mermaid)
├── EXAMPLES.md            # Detailed usage examples
├── README.md              # Quick start guide
├── event.go               # Event interface and implementation
├── dispatcher.go          # EventDispatcher interface and implementation
├── listener.go            # EventListener interface and implementation
├── router.go              # EventRouter interface and implementation
├── subscriber.go          # Subscriber interface
├── adapters/
│   ├── adapter.go         # Adapter interface
│   ├── redis/
│   │   ├── redis.go       # Redis adapter implementation
│   │   └── redis_test.go
│   ├── pubsub/
│   │   ├── pubsub.go      # Google PubSub adapter implementation
│   │   └── pubsub_test.go
│   └── memory/
│       ├── memory.go      # In-memory adapter (for testing)
│       └── memory_test.go
└── examples/
    ├── producer/          # Example producer service
    │   └── main.go
    ├── consumer/          # Example consumer service
    │   └── main.go
    └── subscribers/       # Example subscriber implementations
        ├── user_subscriber.go
        ├── email_subscriber.go
        └── audit_subscriber.go
```

---

## 🎯 Implementation Phases

### Phase 1: Core Interfaces & Memory Adapter (Week 1)
- ✅ Define all core interfaces
- ✅ Implement Event struct with ID, Name, Payload, Metadata
- ✅ Implement EventDispatcher
- ✅ Implement EventListener
- ✅ Implement EventRouter with pattern matching (including version patterns)
- ✅ Implement MemoryAdapter (testing/local dev)
- ✅ Write comprehensive tests

**Deliverable:** Fully working event system with in-memory transport

### Phase 2: Redis Stream Adapter (Week 2)
- ✅ Implement RedisStreamAdapter (persistent, ACK-based)
- ✅ Consumer groups for load balancing
- ✅ Message acknowledgment (ACK/NACK)
- ✅ Connection pooling
- ✅ Error handling and reconnection
- ✅ Integration tests with real Redis
- ✅ Dead Letter Queue support

**Deliverable:** Production-ready Redis Stream adapter with persistence

### Phase 3: Metrics & Observability (Week 3)
- ✅ Prometheus metrics for dispatcher and listeners
- ✅ Correlation ID propagation
- ✅ Logging hooks and structured logging
- ✅ Performance benchmarks
- ✅ Metrics dashboards examples

**Deliverable:** Full observability for event system

### Phase 4: Documentation & Examples (Week 4)
- ✅ Complete README with quick start
- ✅ Usage examples for all adapters
- ✅ Integration guide for IAM service
- ✅ Best practices documentation
- ✅ Troubleshooting guide

**Deliverable:** Production-ready documentation (Version 1.0 Complete)

### Phase 5: Google PubSub Adapter (Future)
- ✅ Implement PubSubAdapter (when needed for multi-region)
- ✅ Message acknowledgment
- ✅ Error handling
- ✅ Integration tests with PubSub emulator

**Deliverable:** Cloud-native adapter for multi-region deployments

**Note:** Phases 1-4 deliver a production-ready system with Redis Streams. Phase 5 (PubSub) can be added later when multi-region support is needed.

---

## 🔐 Security Considerations

### Event Validation

- **Payload Validation**: Subscribers should validate event payloads
- **Schema Enforcement**: Consider JSON schema validation (v2.0)
- **Authorization**: Events should include source information

### Transport Security

- **Redis**: Use TLS for production
- **PubSub**: IAM-based authentication
- **Secrets**: Never include secrets in event payloads

---

## 📚 References

- [Symfony Event Dispatcher](https://symfony.com/doc/current/components/event_dispatcher.html)
- [Domain Events Pattern](https://martinfowler.com/eaaDev/DomainEvent.html)
- [Google Cloud Pub/Sub Best Practices](https://cloud.google.com/pubsub/docs/building-pubsub-messaging-system)
- [Redis Pub/Sub Documentation](https://redis.io/docs/manual/pubsub/)

---

## 📝 Decision Log

### Decision 1: Targeted Subscription vs Broadcast

**Date:** 2026-04-16
**Decision:** Use targeted subscription with pattern matching
**Rationale:**
- 75-90% reduction in network traffic
- Better scalability
- Matches industry standards (Symfony, Laravel)
- Clear ownership of events
- Easier debugging

**Alternative Considered:** Broadcast all events to all subscribers
**Rejected Because:** Wasteful, doesn't scale, unclear ownership

---

### Decision 2: Pattern Matching Syntax

**Date:** 2026-04-16
**Decision:** Support `*` wildcard only (not regex)
**Rationale:**
- Simple and performant
- Covers 95% of use cases
- Easy to understand
- Fast string matching

**Alternative Considered:** Full regex support
**Rejected Because:** Complex, slower, harder to debug, overkill

---

## ✅ Next Steps

1. **Review this design** with the team
2. **Discuss edge cases** and additional requirements
3. **Finalize interfaces** based on feedback
4. **Create DIAGRAMS.md** with mermaid diagrams
5. **Create EXAMPLES.md** with detailed code examples
6. **Begin implementation** starting with Phase 1

---

**Document Version:** 1.0.0
**Last Updated:** 2026-04-16
**Status:** 🔵 Planning - Ready for Review
