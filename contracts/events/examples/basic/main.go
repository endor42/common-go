package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/endor42/common-go/contracts/events"
	"github.com/endor42/common-go/contracts/events/adapters/memory"
)

// UserCreatedPayload represents the payload for user.created events.
type UserCreatedPayload struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

// EmailSubscriber handles user events and sends emails.
type EmailSubscriber struct{}

func (s *EmailSubscriber) GetSubscribedEvents() []string {
	return []string{"user.created.v1", "user.verified.v1"}
}

func (s *EmailSubscriber) Handle(event *events.Event) error {
	fmt.Printf("[EmailSubscriber] Received: %s\n", event.Name)

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payload type")
	}

	switch event.Name {
	case "user.created.v1":
		email := payload["email"].(string)
		fmt.Printf("  → Sending welcome email to %s\n", email)
		time.Sleep(100 * time.Millisecond) // Simulate email sending
		return nil

	case "user.verified.v1":
		email := payload["email"].(string)
		fmt.Printf("  → Sending verification confirmation to %s\n", email)
		return nil
	}

	return nil
}

// AuditSubscriber logs all events to an audit log.
type AuditSubscriber struct{}

func (s *AuditSubscriber) GetSubscribedEvents() []string {
	return []string{"*"} // Subscribe to all events
}

func (s *AuditSubscriber) Handle(event *events.Event) error {
	fmt.Printf("[AuditSubscriber] Logged: %s (ID: %s)\n", event.Name, event.ID)
	return nil
}

func main() {
	fmt.Println("=== Event Dispatcher Basic Example ===\n")

	// Step 1: Create adapter (in-memory for this example)
	adapter := memory.NewAdapter()
	defer adapter.Close()

	// Step 2: Create dispatcher
	dispatcher := events.NewDispatcher()
	dispatcher.RegisterAdapter(adapter)

	// Step 3: Create listener with worker pool
	listener := events.NewListener(adapter, 5) // 5 workers
	listener.RegisterSubscriber(&EmailSubscriber{})
	listener.RegisterSubscriber(&AuditSubscriber{})

	// Step 4: Start listening in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := listener.Listen(ctx); err != nil {
			log.Printf("Listener error: %v", err)
		}
	}()

	// Give listener time to start
	time.Sleep(100 * time.Millisecond)

	// Step 5: Publish events
	fmt.Println("Publishing events...\n")

	// Event 1: User created
	event1 := events.NewEvent("user.created.v1", map[string]interface{}{
		"user_id": "usr_123",
		"email":   "alice@example.com",
		"name":    "Alice",
	}).WithCorrelationID("req_abc").
		WithSource("api.users.handler")

	if err := dispatcher.Dispatch(ctx, event1); err != nil {
		log.Fatalf("Failed to dispatch: %v", err)
	}

	// Event 2: User verified
	event2 := events.NewEvent("user.verified.v1", map[string]interface{}{
		"user_id": "usr_123",
		"email":   "alice@example.com",
	}).WithCorrelationID("req_abc").
		WithSource("api.verification.handler").
		WithCausationID(event1.ID) // This event was caused by event1

	if err := dispatcher.Dispatch(ctx, event2); err != nil {
		log.Fatalf("Failed to dispatch: %v", err)
	}

	// Event 3: Profile updated
	event3 := events.NewEvent("profile.updated.v1", map[string]interface{}{
		"user_id": "usr_123",
		"field":   "avatar",
	})

	if err := dispatcher.Dispatch(ctx, event3); err != nil {
		log.Fatalf("Failed to dispatch: %v", err)
	}

	// Wait for events to be processed
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n✅ All events processed!")
	fmt.Println("\nNotice:")
	fmt.Println("- EmailSubscriber only received user.* events")
	fmt.Println("- AuditSubscriber received all events (*)")
	fmt.Println("- Events processed concurrently by worker pool")
}
