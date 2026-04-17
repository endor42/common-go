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
adapter := memory.NewAdapter()
```

- In-process Go channels
- No persistence
- No acknowledgment
- Fast, zero network overhead

### RedisStreamAdapter (Coming Soon - Phase 2)

- Redis Streams with consumer groups
- Persistent, ACK-based
- Automatic retries
- Production ready

### PubSubAdapter (Coming Soon - Phase 5)

- Google Cloud Pub/Sub
- Multi-region support
- At-least-once delivery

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

**Version:** 1.0.0 (Phase 1 Complete)  
**Tests:** 56 passing  
**Coverage:** Core + MemoryAdapter

## License

Copyright © 2026 Endor42
