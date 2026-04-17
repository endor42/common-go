# Event Dispatcher System

A flexible, adapter-based event dispatcher system for Go microservices, inspired by Symfony's Event Dispatcher.

## Features

- ✅ **Adapter-based architecture** - Redis Streams, Google PubSub, or in-memory
- ✅ **Pattern matching** - Wildcard subscriptions (`user.*`, `*.created.v1`)
- ✅ **Kubernetes-style versioning** - `user.created.v1`, `user.created.v2`
- ✅ **Worker pool** - Bounded concurrency for listeners
- ✅ **Thread-safe** - Safe for concurrent use
- ✅ **Testable** - In-memory adapter for testing
- ✅ **Type-safe** - Concrete event type with metadata

## Quick Start

### Dispatcher (Producer)

```go
package main

import (
    "context"
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/memory"
)

func main() {
    // Create dispatcher
    dispatcher := events.NewDispatcher()
    
    // Register adapter
    adapter := memory.NewAdapter()
    dispatcher.RegisterAdapter(adapter)
    
    // Dispatch event
    event := events.NewEvent("user.created.v1", map[string]interface{}{
        "user_id": "usr_123",
        "email":   "john@example.com",
    }).WithCorrelationID("req_abc").
       WithSource("iam.users.handler")
    
    err := dispatcher.Dispatch(context.Background(), event)
    if err != nil {
        log.Errorf("Failed to dispatch: %v", err)
    }
}
```

### Listener (Consumer)

```go
package main

import (
    "context"
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/memory"
)

type EmailSubscriber struct {
    emailService EmailService
}

func (s *EmailSubscriber) GetSubscribedEvents() []string {
    return []string{"user.created.v1", "user.verified.v1"}
}

func (s *EmailSubscriber) Handle(event *events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    email := payload["email"].(string)
    
    switch event.GetName() {
    case "user.created.v1":
        return s.emailService.SendWelcome(email)
    case "user.verified.v1":
        return s.emailService.SendVerificationSuccess(email)
    }
    return nil
}

func main() {
    // Create listener
    adapter := memory.NewAdapter()
    listener := events.NewListener(adapter, 10) // 10 workers
    
    // Register subscribers
    listener.RegisterSubscriber(&EmailSubscriber{emailService: emailSvc})
    listener.RegisterSubscriber(&AuditSubscriber{auditLog: auditLog})
    
    // Start listening
    ctx := context.Background()
    listener.Listen(ctx) // Blocks until context cancelled
}
```

## Event Naming Convention

Format: `{domain}.{action}.{version}`

- **domain**: lowercase, singular (`user`, `organisation`)
- **action**: lowercase, past tense (`created`, `updated`, `deleted`)
- **version**: `v` + number (`v1`, `v2`)

Examples:
- ✅ `user.created.v1`
- ✅ `organisation.updated.v2`
- ✅ `payment.processed.v1`

## Pattern Matching

| Pattern | Matches |
|---------|---------|
| `user.created.v1` | Exact match only |
| `user.*` | All user events |
| `*.created.v1` | All v1 created events |
| `*` | All events (use sparingly) |

## Adapters

### MemoryAdapter (Testing/Development)

```go
import "github.com/endor42/common-go/contracts/events/adapters/memory"

adapter := memory.NewAdapter()
```

- In-process Go channels
- No persistence
- No acknowledgment
- Fast, zero network overhead

### RedisStreamAdapter (Production)

```go
import (
    "github.com/endor42/common-go/contracts/events/adapters/redis"
    goredis "github.com/redis/go-redis/v9"
)

// Create Redis client
client := goredis.NewClient(&goredis.Options{
    Addr: "localhost:6379",
})

// Create adapter with default config
config := redis.DefaultStreamConfig("events", "my-group", "consumer-1")
adapter, err := redis.NewStreamAdapter(client, config)
```

**Features:**
- Redis Streams with consumer groups
- Persistent (events survive restarts)
- ACK-based (messages must be acknowledged)
- Automatic retries via pending list
- Dead Letter Queue for failed messages
- Load balancing across consumers

**Configuration:**
- `StreamName` - Redis stream key
- `ConsumerGroup` - Consumer group name
- `ConsumerName` - Unique consumer identifier
- `MaxRetries` - Max retry attempts (default: 5)
- `RetryTimeout` - Time before retry (default: 30s)
- `DLQEnabled` - Enable Dead Letter Queue (default: true)

**Use case:** Production (single region/datacenter)

### PubSubAdapter (Production - Global)

```go
import (
    "cloud.google.com/go/pubsub"
    "github.com/endor42/common-go/contracts/events/adapters/pubsub"
)

// Create adapter with default config
config := pubsub.DefaultPubSubConfig(
    "my-project",      // GCP Project ID
    "events",          // Topic ID
    "events-listener", // Subscription ID
)
adapter, err := pubsub.NewPubSubAdapter(ctx, config)
```

**Features:**
- Google Cloud Pub/Sub integration
- Multi-region, global distribution
- At-least-once delivery
- Message ordering (optional)
- Dead letter topics
- Fully managed infrastructure

**Configuration:**
- `ProjectID` - GCP project ID
- `TopicID` - Pub/Sub topic name
- `SubscriptionID` - Subscription name
- `MaxOutstandingMessages` - Flow control (default: 1000)
- `NumGoroutines` - Concurrent processing (default: 10)
- `EnableOrdering` - Message ordering (default: false)
- `DeadLetterTopicID` - DLT for failed messages

**Use case:** Production (global/multi-region, managed infrastructure)

## Running Tests

```bash
cd contracts/events
go test -v ./...
```

## Documentation

See the `docs/` directory for:
- `DESIGN.md` - Complete system design
- `DIAGRAMS.md` - Visual diagrams
- `DISCUSSIONS.md` - Design discussions and decisions

## Status

**Version:** 1.2.0 (Phase 5 Complete)
**Tests:** 114 passing
**Coverage:** Core + All Adapters

**Adapters:**
- ✅ MemoryAdapter (testing/dev)
- ✅ RedisStreamAdapter (production - single region)
- ✅ PubSubAdapter (production - multi-region)

## License

Copyright © 2026 Endor42
