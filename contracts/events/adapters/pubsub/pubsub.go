package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"cloud.google.com/go/pubsub"
	"github.com/endor42/common-go/contracts/events"
	"github.com/endor42/common-go/contracts/events/metrics"
)

// PubSubAdapter is a Google Cloud Pub/Sub-based event adapter.
//
// This adapter uses Pub/Sub topics and subscriptions for:
//   - Global, multi-region event distribution
//   - Managed infrastructure (no server management)
//   - At-least-once delivery
//   - Automatic retries
//   - Dead letter topics
//   - Message ordering (optional)
//   - Dynamic topic routing
//
// Characteristics:
//   - Persistent (events survive restarts)
//   - ACK-based (messages must be acknowledged)
//   - Automatic retries (Pub/Sub managed)
//   - Multi-region support
//   - Scalable (fully managed)
//   - Flexible topic routing
//
// Use case: Production deployments (global/multi-region)
type PubSubAdapter struct {
	client       *pubsub.Client
	topics       map[string]*pubsub.Topic // Topic cache (topic name → topic)
	subscription *pubsub.Subscription
	config       PubSubConfig
	metrics      *metrics.EventMetrics

	mu     sync.RWMutex
	closed bool

	cancelFunc context.CancelFunc
}

// NewPubSubAdapter creates a new Google Cloud Pub/Sub adapter.
//
// The adapter will:
//   - Validate configuration
//   - Connect to Pub/Sub client
//   - Get topic and subscription
//
// Parameters:
//   - ctx: Context for client creation
//   - config: Pub/Sub configuration
//
// Returns:
//   - *PubSubAdapter: The adapter instance
//   - error: Non-nil if initialization failed
func NewPubSubAdapter(ctx context.Context, config PubSubConfig) (*PubSubAdapter, error) {
	// Validate and set defaults
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// Create Pub/Sub client
	client, err := pubsub.NewClient(ctx, config.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create pubsub client: %w", err)
	}

	// Get subscription
	subscription := client.Subscription(config.SubscriptionID)

	// Check if subscription exists
	exists, err := subscription.Exists(ctx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to check subscription existence: %w", err)
	}
	if !exists {
		client.Close()
		return nil, fmt.Errorf("subscription %s does not exist", config.SubscriptionID)
	}

	// Configure subscription receive settings
	subscription.ReceiveSettings = pubsub.ReceiveSettings{
		MaxOutstandingMessages: config.MaxOutstandingMessages,
		MaxOutstandingBytes:    config.MaxOutstandingBytes,
		NumGoroutines:          config.NumGoroutines,
	}

	adapter := &PubSubAdapter{
		client:       client,
		topics:       make(map[string]*pubsub.Topic),
		subscription: subscription,
		config:       config,
		metrics:      metrics.Default(),
		closed:       false,
	}

	return adapter, nil
}

// NewPubSubAdapterWithMetrics creates a new Pub/Sub adapter with custom metrics.
func NewPubSubAdapterWithMetrics(ctx context.Context, config PubSubConfig, m *metrics.EventMetrics) (*PubSubAdapter, error) {
	adapter, err := NewPubSubAdapter(ctx, config)
	if err != nil {
		return nil, err
	}
	adapter.metrics = m
	return adapter, nil
}

// Name returns the adapter name for logging/metrics.
func (a *PubSubAdapter) Name() string {
	return "pubsub"
}

// Close cleanly shuts down the adapter.
//
// This method:
//   - Cancels active subscriptions
//   - Stops the topic
//   - Closes the client
//   - Marks adapter as closed
//
// This method is idempotent - safe to call multiple times.
func (a *PubSubAdapter) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return nil // Already closed
	}

	a.closed = true

	// Cancel active subscriptions
	if a.cancelFunc != nil {
		a.cancelFunc()
	}

	// Stop all topics
	for _, topic := range a.topics {
		if topic != nil {
			topic.Stop()
		}
	}

	// Close the client if it exists
	if a.client != nil {
		return a.client.Close()
	}

	return nil
}

// getTopic gets or creates a topic reference.
// Topics are cached to avoid repeated lookups.
func (a *PubSubAdapter) getTopic(ctx context.Context, topicName string) (*pubsub.Topic, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Check cache
	if topic, exists := a.topics[topicName]; exists {
		return topic, nil
	}

	// Get topic from client
	topic := a.client.Topic(topicName)

	// Check if topic exists
	exists, err := topic.Exists(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to check topic existence: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("topic %s does not exist (must be pre-created)", topicName)
	}

	// Enable ordering if configured
	if a.config.EnableOrdering {
		topic.EnableMessageOrdering = true
	}

	// Cache the topic
	a.topics[topicName] = topic

	return topic, nil
}

// Publish sends an event to the appropriate Pub/Sub topic.
//
// This method:
//   - Determines the topic using configured strategy
//   - Serializes the event to JSON
//   - Publishes to the resolved Pub/Sub topic
//   - Returns immediately (async publish with result)
//
// Thread-safe: This method can be called concurrently.
func (a *PubSubAdapter) Publish(ctx context.Context, event *events.Event) error {
	if a.isClosed() {
		return events.ErrAdapterClosed
	}

	if event == nil {
		return events.ErrNilEvent
	}

	// Determine which topic to use
	topicName := a.config.GetTopicForEvent(event.Name)

	// Get or create topic reference
	topic, err := a.getTopic(ctx, topicName)
	if err != nil {
		return fmt.Errorf("failed to get topic %s: %w", topicName, err)
	}

	// Serialize event
	data, err := a.serializeEvent(event)
	if err != nil {
		return fmt.Errorf("serialization failed: %w", err)
	}

	// Create Pub/Sub message
	msg := &pubsub.Message{
		Data: data,
		Attributes: map[string]string{
			"event_name":     event.Name,
			"event_id":       event.ID,
			"correlation_id": event.Metadata.CorrelationID,
			"topic_name":     topicName,
		},
	}

	// Add ordering key if enabled
	if a.config.EnableOrdering && a.config.OrderingKey != "" {
		msg.OrderingKey = a.config.OrderingKey
	}

	// Publish to topic
	result := topic.Publish(ctx, msg)

	// Wait for result
	_, err = result.Get(ctx)
	if err != nil {
		return fmt.Errorf("pubsub publish to %s failed: %w", topicName, err)
	}

	return nil
}

// Subscribe returns a channel that receives events from the Pub/Sub subscription.
//
// This method:
//   - Creates a channel for events
//   - Starts receiving from Pub/Sub subscription
//   - Sets ACK/NACK functions on each event
//
// The channel is closed when:
//   - The context is cancelled
//   - The adapter is closed
func (a *PubSubAdapter) Subscribe(ctx context.Context) (<-chan *events.Event, error) {
	if a.isClosed() {
		return nil, events.ErrAdapterClosed
	}

	// Create event channel (buffered)
	eventChan := make(chan *events.Event, a.config.MaxOutstandingMessages)

	// Create a cancellable context for the subscription
	subCtx, cancel := context.WithCancel(ctx)
	a.mu.Lock()
	a.cancelFunc = cancel
	a.mu.Unlock()

	// Start receiving messages
	go a.receiveMessages(subCtx, eventChan)

	return eventChan, nil
}

// receiveMessages is the background goroutine that receives from Pub/Sub.
func (a *PubSubAdapter) receiveMessages(ctx context.Context, eventChan chan<- *events.Event) {
	defer close(eventChan)

	err := a.subscription.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		event, err := a.processMessage(ctx, msg)
		if err != nil {
			// NACK the message (will be retried)
			msg.Nack()
			return
		}

		// Send event to channel
		select {
		case eventChan <- event:
			// Event sent successfully
		case <-ctx.Done():
			msg.Nack()
			return
		}
	})

	if err != nil && ctx.Err() == nil {
		// Log error (not context cancellation)
		// In production, use proper logging
	}
}

// processMessage processes a single Pub/Sub message.
func (a *PubSubAdapter) processMessage(ctx context.Context, msg *pubsub.Message) (*events.Event, error) {
	// Deserialize event
	event, err := a.deserializeEvent(msg.Data)
	if err != nil {
		return nil, fmt.Errorf("deserialization failed: %w", err)
	}

	// Set ACK function
	event.SetAckFunc(func(ackCtx context.Context) error {
		msg.Ack()
		return nil
	})

	// Set NACK function
	event.SetNackFunc(func(nackCtx context.Context) error {
		msg.Nack()
		return nil
	})

	return event, nil
}

// serializeEvent converts an event to JSON.
func (a *PubSubAdapter) serializeEvent(event *events.Event) ([]byte, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event: %w", err)
	}
	return data, nil
}

// deserializeEvent converts JSON back to an event.
func (a *PubSubAdapter) deserializeEvent(data []byte) (*events.Event, error) {
	var event events.Event
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event: %w", err)
	}
	return &event, nil
}

// isClosed checks if the adapter is closed (thread-safe).
func (a *PubSubAdapter) isClosed() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.closed
}
