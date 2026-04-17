# Event Dispatcher System - Code Examples

This document provides detailed, ready-to-use code examples for the Event Dispatcher system.

---

## Table of Contents

1. [Producer Examples](#producer-examples)
2. [Consumer Examples](#consumer-examples)
3. [Subscriber Examples](#subscriber-examples)
4. [Adapter Examples](#adapter-examples)
5. [Testing Examples](#testing-examples)
6. [Real-World Scenarios](#real-world-scenarios)

---

## Producer Examples

### Example 1: Basic Event Dispatch

```go
package main

import (
    "log"
    
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/redis"
    "github.com/redis/go-redis/v9"
)

func main() {
    // Initialize Redis client
    redisClient := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })
    
    // Create event dispatcher
    dispatcher := events.NewDispatcher()
    
    // Register Redis adapter
    redisAdapter := redis.NewAdapter(redisClient, "app:events")
    if err := dispatcher.RegisterAdapter(redisAdapter); err != nil {
        log.Fatalf("Failed to register adapter: %v", err)
    }
    
    // Dispatch an event
    event := events.NewEvent("user.created", map[string]interface{}{
        "user_id":      "usr_123abc",
        "email":        "john@example.com",
        "organisation": "org_456def",
        "created_at":   time.Now(),
    })
    
    if err := dispatcher.Dispatch(event); err != nil {
        log.Errorf("Failed to dispatch event: %v", err)
    } else {
        log.Infof("Event dispatched: %s", event.GetName())
    }
}
```

### Example 2: Dispatching from a Handler

```go
package handlers

import (
    "github.com/endor42/common-go/contracts/events"
    "github.com/gin-gonic/gin"
)

type UserHandler struct {
    userModel  *models.UserModel
    dispatcher events.EventDispatcher
}

func (h *UserHandler) CreateUser(c *gin.Context) {
    var req CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    // Create user in database
    user, err := h.userModel.Create(c.Request.Context(), req)
    if err != nil {
        c.JSON(500, gin.H{"error": "Failed to create user"})
        return
    }
    
    // Dispatch event asynchronously (fire-and-forget)
    go func() {
        event := events.NewEvent("user.created", map[string]interface{}{
            "user_id":      user.PublicID,
            "email":        user.Email,
            "organisation": user.OrganisationID,
        })
        
        if err := h.dispatcher.Dispatch(event); err != nil {
            log.Errorf("Failed to dispatch user.created event: %v", err)
        }
    }()
    
    c.JSON(201, user)
}
```

### Example 3: Multiple Adapters

```go
package main

import (
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/redis"
    "github.com/endor42/common-go/contracts/events/adapters/pubsub"
)

func setupDispatcher() events.EventDispatcher {
    dispatcher := events.NewDispatcher()
    
    // Register Redis for fast local delivery
    redisAdapter := redis.NewAdapter(redisClient, "events")
    dispatcher.RegisterAdapter(redisAdapter)
    
    // Register PubSub for cross-region delivery
    pubsubAdapter := pubsub.NewAdapter(pubsubClient, "events-topic")
    dispatcher.RegisterAdapter(pubsubAdapter)
    
    // Events will be sent to BOTH adapters
    return dispatcher
}
```

---

## Consumer Examples

### Example 1: Basic Event Listener

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"
    
    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/common-go/contracts/events/adapters/redis"
)

func main() {
    // Initialize Redis adapter
    redisAdapter := redis.NewAdapter(redisClient, "app:events")
    
    // Create listener
    listener := events.NewListener(redisAdapter)
    
    // Register subscribers
    listener.RegisterSubscriber(&UserSubscriber{userModel: userModel})
    listener.RegisterSubscriber(&EmailSubscriber{emailService: emailService})
    listener.RegisterSubscriber(&AuditSubscriber{auditLogger: auditLogger})
    
    // Handle graceful shutdown
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    
    go func() {
        <-sigChan
        log.Info("Shutdown signal received")
        cancel()
    }()
    
    // Start listening (blocks)
    log.Info("Event listener started")
    if err := listener.Listen(ctx); err != nil {
        log.Fatalf("Listener error: %v", err)
    }
    
    log.Info("Event listener stopped")
}
```

---

## Subscriber Examples

### Example 1: User Subscriber

```go
package subscribers

import (
    "fmt"
    "log"

    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/iam/src/models"
)

type UserSubscriber struct {
    userModel *models.UserModel
}

// GetSubscribedEvents returns all event patterns this subscriber handles
func (s *UserSubscriber) GetSubscribedEvents() []string {
    return []string{
        "user.*",        // All user events
        "profile.updated", // Also handle profile updates
    }
}

// Handle routes the event to the appropriate handler method
func (s *UserSubscriber) Handle(event events.Event) error {
    log.Infof("UserSubscriber received: %s", event.GetName())

    switch event.GetName() {
    case "user.created":
        return s.onUserCreated(event)
    case "user.updated":
        return s.onUserUpdated(event)
    case "user.deleted":
        return s.onUserDeleted(event)
    case "profile.updated":
        return s.onProfileUpdated(event)
    default:
        return fmt.Errorf("unhandled event: %s", event.GetName())
    }
}

func (s *UserSubscriber) onUserCreated(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    userID := payload["user_id"].(string)

    log.Infof("Processing user.created for user: %s", userID)

    // Business logic: Initialize user profile, set defaults, etc.
    // Example: Create default user preferences

    return nil
}

func (s *UserSubscriber) onUserUpdated(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    userID := payload["user_id"].(string)

    log.Infof("Processing user.updated for user: %s", userID)

    // Business logic: Invalidate caches, update search index, etc.

    return nil
}

func (s *UserSubscriber) onUserDeleted(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    userID := payload["user_id"].(string)

    log.Infof("Processing user.deleted for user: %s", userID)

    // Business logic: Cleanup user data, remove from caches, etc.

    return nil
}

func (s *UserSubscriber) onProfileUpdated(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    userID := payload["user_id"].(string)

    log.Infof("Processing profile.updated for user: %s", userID)

    return nil
}
```

### Example 2: Email Subscriber

```go
package subscribers

import (
    "fmt"
    "log"

    "github.com/endor42/common-go/contracts/events"
    "github.com/endor42/iam/src/services/email"
)

type EmailSubscriber struct {
    emailService email.EmailService
}

func (s *EmailSubscriber) GetSubscribedEvents() []string {
    return []string{
        "user.created",
        "user.verified",
        "password.reset",
    }
}

func (s *EmailSubscriber) Handle(event events.Event) error {
    log.Infof("EmailSubscriber received: %s", event.GetName())

    switch event.GetName() {
    case "user.created":
        return s.sendWelcomeEmail(event)
    case "user.verified":
        return s.sendVerificationSuccess(event)
    case "password.reset":
        return s.sendPasswordResetConfirmation(event)
    default:
        return fmt.Errorf("unhandled event: %s", event.GetName())
    }
}

func (s *EmailSubscriber) sendWelcomeEmail(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    email := payload["email"].(string)

    log.Infof("Sending welcome email to: %s", email)

    return s.emailService.Send(email, "welcome", map[string]interface{}{
        "user_email": email,
    })
}

func (s *EmailSubscriber) sendVerificationSuccess(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    email := payload["email"].(string)

    log.Infof("Sending verification success email to: %s", email)

    return s.emailService.Send(email, "verified", map[string]interface{}{
        "user_email": email,
    })
}

func (s *EmailSubscriber) sendPasswordResetConfirmation(event events.Event) error {
    payload := event.GetPayload().(map[string]interface{})
    email := payload["email"].(string)

    log.Infof("Sending password reset confirmation to: %s", email)

    return s.emailService.Send(email, "password_reset_confirm", map[string]interface{}{
        "user_email": email,
    })
}
```

### Example 3: Audit Subscriber (Catch-All)

```go
package subscribers

import (
    "log"

    "github.com/endor42/common-go/contracts/events"
)

type AuditSubscriber struct {
    auditLogger AuditLogger
}

// Subscribe to ALL .created events
func (s *AuditSubscriber) GetSubscribedEvents() []string {
    return []string{"*.created"}
}

func (s *AuditSubscriber) Handle(event events.Event) error {
    log.Infof("AuditSubscriber logging: %s", event.GetName())

    metadata := event.GetMetadata()
    payload := event.GetPayload()

    return s.auditLogger.Log(map[string]interface{}{
        "event_name":     event.GetName(),
        "timestamp":      metadata.Timestamp,
        "correlation_id": metadata.CorrelationID,
        "source":         metadata.Source,
        "payload":        payload,
    })
}
```

---

