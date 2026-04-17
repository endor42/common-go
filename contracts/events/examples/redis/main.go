package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/endor42/common-go/contracts/events"
	"github.com/endor42/common-go/contracts/events/adapters/redis"
	goredis "github.com/redis/go-redis/v9"
)

// OrderCreatedPayload represents an order event.
type OrderCreatedPayload struct {
	OrderID  string  `json:"order_id"`
	UserID   string  `json:"user_id"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// PaymentSubscriber processes payment for orders.
type PaymentSubscriber struct{}

func (s *PaymentSubscriber) GetSubscribedEvents() []string {
	return []string{"order.created.v1"}
}

func (s *PaymentSubscriber) Handle(event *events.Event) error {
	fmt.Printf("[PaymentSubscriber] Processing order: %s\n", event.ID)

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payload")
	}

	orderID := payload["order_id"].(string)
	amount := payload["amount"].(float64)

	// Simulate payment processing
	fmt.Printf("  → Processing payment for order %s: $%.2f\n", orderID, amount)
	time.Sleep(200 * time.Millisecond)

	// Simulate random failure for demo (10% chance)
	// In real scenario, this would be actual payment gateway errors
	if time.Now().UnixNano()%10 == 0 {
		return fmt.Errorf("payment gateway timeout")
	}

	fmt.Printf("  ✓ Payment processed successfully\n")
	return nil
}

// NotificationSubscriber sends order notifications.
type NotificationSubscriber struct{}

func (s *NotificationSubscriber) GetSubscribedEvents() []string {
	return []string{"order.created.v1", "order.completed.v1"}
}

func (s *NotificationSubscriber) Handle(event *events.Event) error {
	fmt.Printf("[NotificationSubscriber] Sending notification: %s\n", event.Name)
	time.Sleep(50 * time.Millisecond)
	return nil
}

func main() {
	fmt.Println("=== Event Dispatcher Redis Example ===\n")

	// Step 1: Connect to Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	client := goredis.NewClient(&goredis.Options{
		Addr: redisAddr,
	})
	defer client.Close()

	// Verify Redis connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	fmt.Println("✓ Connected to Redis\n")

	// Step 2: Create Redis adapter
	config := redis.DefaultStreamConfig(
		"orders",           // Stream name
		"order-processors", // Consumer group
		"worker-1",         // Consumer name (unique per instance)
	)

	// Customize for demo
	config.MaxRetries = 3
	config.RetryTimeout = 5 * time.Second
	config.DLQEnabled = true

	adapter, err := redis.NewStreamAdapter(client, config)
	if err != nil {
		log.Fatalf("Failed to create adapter: %v", err)
	}
	defer adapter.Close()

	fmt.Printf("✓ Redis adapter created (stream: %s)\n\n", config.StreamName)

	// Step 3: Create dispatcher
	dispatcher := events.NewDispatcher()
	dispatcher.RegisterAdapter(adapter)

	// Step 4: Create listener
	listener := events.NewListener(adapter, 10) // 10 workers
	listener.RegisterSubscriber(&PaymentSubscriber{})
	listener.RegisterSubscriber(&NotificationSubscriber{})

	// Step 5: Start listener
	listenerCtx, listenerCancel := context.WithCancel(ctx)
	defer listenerCancel()

	go func() {
		fmt.Println("Starting listener...")
		if err := listener.Listen(listenerCtx); err != nil {
			log.Printf("Listener error: %v", err)
		}
	}()

	// Wait for listener to start
	time.Sleep(500 * time.Millisecond)

	// Step 6: Publish events
	fmt.Println("\nPublishing events...\n")

	for i := 1; i <= 5; i++ {
		event := events.NewEvent("order.created.v1", map[string]interface{}{
			"order_id": fmt.Sprintf("ord_%d", i),
			"user_id":  "usr_123",
			"amount":   float64(i * 10),
			"currency": "USD",
		}).WithCorrelationID(fmt.Sprintf("req_%d", i)).
			WithSource("api.orders.handler")

		if err := dispatcher.Dispatch(ctx, event); err != nil {
			log.Printf("Failed to dispatch: %v", err)
		}

		fmt.Printf("Published: order %d\n", i)
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n✓ All events published")
	fmt.Println("\nWaiting for processing... (Press Ctrl+C to stop)\n")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n\nShutting down gracefully...")
	listenerCancel()
	time.Sleep(1 * time.Second)

	fmt.Println("✅ Shutdown complete")
	fmt.Println("\nKey Features Demonstrated:")
	fmt.Println("- Persistent events (survive restarts)")
	fmt.Println("- Automatic retries (failed events retry)")
	fmt.Println("- DLQ (after max retries)")
	fmt.Println("- Consumer groups (multiple workers)")
	fmt.Println("- ACK/NACK (message acknowledgment)")
}
