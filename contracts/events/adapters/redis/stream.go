package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/endor42/common-go/contracts/events"
	"github.com/endor42/common-go/contracts/events/metrics"
	goredis "github.com/redis/go-redis/v9"
)

// StreamAdapter is a Redis Stream-based event adapter.
//
// This adapter uses Redis Streams with consumer groups for:
//   - Persistent event storage
//   - At-least-once delivery
//   - Load balancing across consumers
//   - Automatic retries via pending list
//   - Dead Letter Queue for failed messages
//
// Characteristics:
//   - Persistent (events survive restarts)
//   - ACK-based (messages must be acknowledged)
//   - Automatic retries (configurable)
//   - Consumer groups (load balancing)
//   - Dead Letter Queue support
//
// Use case: Production deployments (single region/datacenter)
type StreamAdapter struct {
	client  *goredis.Client
	config  StreamConfig
	metrics *metrics.EventMetrics

	mu     sync.RWMutex
	closed bool

	// exhaustMu serializes exhaustMessage within this adapter. Exhaustion
	// can be triggered both by a handler NACK and by the claim loop (for
	// messages whose last delivery is still in flight); serializing plus
	// re-checking the pending list ensures the message is dead-lettered
	// (or dropped) at most once by this adapter.
	exhaustMu sync.Mutex

	// cancelFunc is used to cancel the background workers
	cancelFunc context.CancelFunc

	// workersDone is closed once both subscription workers have returned
	// and the event channel has been closed. Guarded by mu together with
	// cancelFunc; Close snapshots both under mu and waits outside it.
	workersDone chan struct{}
}

// NewStreamAdapter creates a new Redis Stream adapter.
//
// The adapter will:
//   - Validate configuration
//   - Create consumer group if it doesn't exist
//   - Start background workers for claiming pending messages
//
// Parameters:
//   - client: Redis client (must be connected)
//   - config: Stream configuration
//
// Returns:
//   - *StreamAdapter: The adapter instance
//   - error: Non-nil if initialization failed
func NewStreamAdapter(client *goredis.Client, config StreamConfig) (*StreamAdapter, error) {
	if client == nil {
		return nil, fmt.Errorf("redis client cannot be nil")
	}

	// Validate and set defaults
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	adapter := &StreamAdapter{
		client:  client,
		config:  config,
		metrics: metrics.Default(),
		closed:  false,
	}

	// Create consumer group if it doesn't exist
	if err := adapter.ensureConsumerGroup(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ensure consumer group: %w", err)
	}

	return adapter, nil
}

// NewStreamAdapterWithMetrics creates a new Redis Stream adapter with custom metrics.
func NewStreamAdapterWithMetrics(client *goredis.Client, config StreamConfig, m *metrics.EventMetrics) (*StreamAdapter, error) {
	if client == nil {
		return nil, fmt.Errorf("redis client cannot be nil")
	}

	// Validate and set defaults
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	adapter := &StreamAdapter{
		client:  client,
		config:  config,
		metrics: m,
		closed:  false,
	}

	// Create consumer group if it doesn't exist
	if err := adapter.ensureConsumerGroup(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ensure consumer group: %w", err)
	}

	return adapter, nil
}

// ensureConsumerGroup creates the consumer group if it doesn't exist.
func (a *StreamAdapter) ensureConsumerGroup(ctx context.Context) error {
	// Try to create the consumer group starting at "0" so messages
	// published before the group is created (or recreated after a Redis
	// flush/restart) are still delivered.
	// If it already exists, Redis returns a BUSYGROUP error that we ignore.
	err := a.client.XGroupCreateMkStream(ctx, a.config.StreamName, a.config.ConsumerGroup, "0").Err()
	if err != nil && !strings.HasPrefix(err.Error(), "BUSYGROUP") {
		return fmt.Errorf("failed to create consumer group: %w", err)
	}

	return nil
}

// isNoGroupError reports whether err is a Redis NOGROUP error (e.g. after
// FLUSHDB, stream deletion, or restarting a non-persistent Redis instance).
func isNoGroupError(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), "NOGROUP")
}

const (
	minReadErrorBackoff = 100 * time.Millisecond
	maxReadErrorBackoff = 1 * time.Second
)

// nextBackoff doubles current backoff up to maxReadErrorBackoff, starting
// at minReadErrorBackoff when current <= 0.
func nextBackoff(current time.Duration) time.Duration {
	if current <= 0 {
		return minReadErrorBackoff
	}
	next := current * 2
	if next > maxReadErrorBackoff {
		return maxReadErrorBackoff
	}
	return next
}

// sleepWithContext waits for d or returns false early if ctx is cancelled.
func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// Name returns the adapter name for logging/metrics.
func (a *StreamAdapter) Name() string {
	return "redis_stream"
}

// Close cleanly shuts down the adapter.
//
// This method:
//   - Marks adapter as closed
//   - Cancels background workers
//   - Waits for the background workers to return (so no worker is using
//     the Redis client afterwards)
//   - Does NOT close the Redis client (caller owns it)
//
// This method is idempotent - safe to call multiple times. Concurrent and
// repeated calls also wait for the workers to exit before returning.
//
// The wait happens outside mu: workers may need mu (via isClosed/ACK)
// while shutting down, so holding it here would deadlock.
func (a *StreamAdapter) Close() error {
	a.mu.Lock()
	if a.closed {
		done := a.workersDone
		a.mu.Unlock()
		if done != nil {
			<-done
		}
		return nil // Already closed
	}

	a.closed = true
	cancel := a.cancelFunc
	done := a.workersDone
	a.mu.Unlock()

	// Cancel background workers if running, then wait for them to return.
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}

	return nil
}

// serializeEvent converts an event to JSON.
func (a *StreamAdapter) serializeEvent(event *events.Event) (string, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return "", fmt.Errorf("failed to marshal event: %w", err)
	}
	return string(data), nil
}

// deserializeEvent converts JSON back to an event.
func (a *StreamAdapter) deserializeEvent(data string) (*events.Event, error) {
	var event events.Event
	if err := json.Unmarshal([]byte(data), &event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event: %w", err)
	}
	return &event, nil
}

// isClosed checks if the adapter is closed (thread-safe).
func (a *StreamAdapter) isClosed() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.closed
}

// Publish sends an event to the Redis Stream.
//
// This method:
//   - Serializes the event to JSON
//   - Publishes to Redis Stream via XADD
//   - Adds retry tracking metadata
//   - Returns immediately after publish (fire-and-forget)
//
// Thread-safe: This method can be called concurrently.
func (a *StreamAdapter) Publish(ctx context.Context, event *events.Event) error {
	if a.isClosed() {
		return events.ErrAdapterClosed
	}

	if event == nil {
		return events.ErrNilEvent
	}

	// Serialize event
	data, err := a.serializeEvent(event)
	if err != nil {
		return fmt.Errorf("serialization failed: %w", err)
	}

	// Publish to Redis Stream using XADD with retry metadata.
	//
	// Stream entries are immutable, so "retry_count" here is informational
	// only (retained for compatibility with existing entries/tools). The
	// authoritative retry count is the consumer group's delivery count for
	// the message in the pending entries list (see XPendingExt), which Redis
	// increments on every delivery.
	_, err = a.client.XAdd(ctx, &goredis.XAddArgs{
		Stream: a.config.StreamName,
		Values: map[string]interface{}{
			"event":       data,
			"retry_count": 0, // Informational; authoritative count is the PEL delivery count
		},
	}).Result()

	if err != nil {
		return fmt.Errorf("redis XADD failed: %w", err)
	}

	return nil
}

// Subscribe returns a channel that receives events from the Redis Stream.
//
// This method:
//   - Creates a channel for events
//   - Starts a background goroutine to read from Redis Stream
//   - Uses XREADGROUP to read as part of consumer group
//   - Sets ACK/NACK functions on each event
//
// The channel is closed once both background workers have returned,
// which happens when the context is cancelled or Close is called. Close
// waits for the workers, so after Close returns no worker sends on the
// channel or uses the Redis client.
//
// Only one subscription is allowed per adapter instance.
func (a *StreamAdapter) Subscribe(ctx context.Context) (<-chan *events.Event, error) {
	if a.isClosed() {
		return nil, events.ErrAdapterClosed
	}

	// Create event channel (buffered)
	eventChan := make(chan *events.Event, int(a.config.BatchSize)*2)

	// Create a cancellable context for the consumer
	consumerCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	a.mu.Lock()
	a.cancelFunc = cancel
	a.workersDone = done
	a.mu.Unlock()

	// Start background workers: the consumer and the pending-message claim
	// loop both send on eventChan, so neither may close it. Ownership of
	// closing belongs to a dedicated goroutine that waits for both workers
	// to return first; closing from one worker while the other is still
	// sending panics with "send on closed channel" (issue #54).
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		a.consumeEvents(consumerCtx, eventChan)
	}()
	go func() {
		defer wg.Done()
		a.claimPendingMessages(consumerCtx, eventChan)
	}()
	go func() {
		wg.Wait()
		close(eventChan)
		close(done)
	}()

	return eventChan, nil
}

// consumeEvents is the background goroutine that reads from Redis Stream.
//
// It must not close eventChan: Subscribe owns closing it, after both this
// goroutine and claimPendingMessages have returned.
func (a *StreamAdapter) consumeEvents(ctx context.Context, eventChan chan<- *events.Event) {
	var backoff time.Duration

	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Read from Redis Stream using XREADGROUP
			streams, err := a.client.XReadGroup(ctx, &goredis.XReadGroupArgs{
				Group:    a.config.ConsumerGroup,
				Consumer: a.config.ConsumerName,
				Streams:  []string{a.config.StreamName, ">"},
				Count:    a.config.BatchSize,
				Block:    a.config.BlockTime,
			}).Result()

			if err != nil {
				// Check if context was cancelled
				if ctx.Err() != nil {
					return
				}

				// Redis Nil means no messages available (timeout)
				if err == goredis.Nil {
					backoff = 0
					continue
				}

				// If the stream or consumer group disappeared (e.g. Redis
				// restart without persistence, FLUSHDB, or DEL stream),
				// recreate the group from "0" and resume immediately.
				if isNoGroupError(err) {
					if recErr := a.ensureConsumerGroup(ctx); recErr == nil {
						backoff = 0
						continue
					}
				}

				// Back off on transient/repeated errors so we don't spin a
				// CPU core or flood Redis during an outage.
				backoff = nextBackoff(backoff)
				if !sleepWithContext(ctx, backoff) {
					return
				}
				continue
			}

			backoff = 0

			// Process messages
			for _, stream := range streams {
				for _, message := range stream.Messages {
					// First delivery of a message: retry count 0.
					event, err := a.processMessage(ctx, message, 0)
					if err != nil {
						// Log error and continue
						continue
					}

					// Send event to channel
					select {
					case eventChan <- event:
						// Event sent successfully
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}
}

// processMessage processes a single Redis Stream message.
//
// retryCount is the 0-based retry index of this delivery: 0 for the first
// delivery, 1 for the first redelivery, and so on. It must be derived from
// Redis (the pending entries list delivery count), not from the stream
// entry itself: stream entries are immutable, so a "retry_count" field
// written at publish time never advances.
func (a *StreamAdapter) processMessage(ctx context.Context, message goredis.XMessage, retryCount int) (*events.Event, error) {
	// Extract event data
	eventData, ok := message.Values["event"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid message format: missing event field")
	}

	if retryCount < 0 {
		retryCount = 0
	}

	// Deserialize event
	event, err := a.deserializeEvent(eventData)
	if err != nil {
		return nil, fmt.Errorf("deserialization failed: %w", err)
	}

	// Set ACK function (called when event is successfully processed)
	messageID := message.ID
	event.SetAckFunc(func(ackCtx context.Context) error {
		return a.ackMessage(ackCtx, messageID)
	})

	// Set NACK function (called when event processing fails)
	event.SetNackFunc(func(nackCtx context.Context) error {
		return a.nackMessage(nackCtx, messageID, retryCount)
	})

	return event, nil
}

// ackMessage acknowledges a message using XACK.
func (a *StreamAdapter) ackMessage(ctx context.Context, messageID string) error {
	if a.isClosed() {
		return events.ErrAdapterClosed
	}

	_, err := a.client.XAck(ctx, a.config.StreamName, a.config.ConsumerGroup, messageID).Result()
	if err != nil {
		return fmt.Errorf("redis XACK failed: %w", err)
	}

	return nil
}

// nackMessage handles negative acknowledgment (don't ACK, let it retry).
// retryCount is the 0-based retry index of the delivery being NACKed
// (0 = first delivery). Once it reaches MaxRetries the message has been
// delivered MaxRetries+1 times in total and is dead-lettered (or dropped
// if the DLQ is disabled).
func (a *StreamAdapter) nackMessage(ctx context.Context, messageID string, retryCount int) error {
	if retryCount >= a.config.MaxRetries {
		return a.exhaustMessage(ctx, messageID)
	}

	// For NACK, we simply don't call XACK
	// The message stays in the pending list and will be retried
	return nil
}

// exhaustMessage finishes a message that has exhausted its retries: it is
// moved to the DLQ when enabled, otherwise dropped, and then ACKed to
// remove it from the pending list. If moving it to the DLQ fails the
// message is left pending so a later claim tick can retry the move.
//
// Exhaustion is single-winner: calls are serialized per adapter and the
// pending list is re-checked under the lock, so a message that was already
// exhausted (or ACKed) by another delivery of the same message, or by the
// claim loop while its final delivery was still in flight, is not
// dead-lettered a second time.
func (a *StreamAdapter) exhaustMessage(ctx context.Context, messageID string) error {
	a.exhaustMu.Lock()
	defer a.exhaustMu.Unlock()

	pending, err := a.isPending(ctx, messageID)
	if err != nil {
		return err
	}
	if !pending {
		return nil // already exhausted or ACKed
	}

	if a.config.DLQEnabled {
		if err := a.moveToDLQ(ctx, messageID); err != nil {
			return err
		}
	} else if a.metrics != nil && a.metrics.RedisStreamDroppedTotal != nil {
		// DLQ disabled: the message is dropped once ACKed below. Count it
		// so the drop is visible in metrics rather than silent.
		a.metrics.RedisStreamDroppedTotal.WithLabelValues(a.config.StreamName).Inc()
	}

	// ACK the original message to remove it from the pending list
	// (it is now in the DLQ, or has been dropped).
	return a.ackMessage(ctx, messageID)
}

// isPending reports whether messageID is currently in the consumer group's
// pending entries list.
func (a *StreamAdapter) isPending(ctx context.Context, messageID string) (bool, error) {
	pending, err := a.client.XPendingExt(ctx, &goredis.XPendingExtArgs{
		Stream: a.config.StreamName,
		Group:  a.config.ConsumerGroup,
		Start:  messageID,
		End:    messageID,
		Count:  1,
	}).Result()
	if err != nil {
		return false, fmt.Errorf("redis XPENDING failed: %w", err)
	}
	return len(pending) > 0, nil
}

// claimPendingMessages is a background worker that claims idle pending messages.
//
// Each tick pages through the whole pending entries list (BatchSize entries
// at a time) so that stuck or slow entries at the head of the list cannot
// starve later pending messages. The retry count for a claimed message is
// taken from Redis: XPendingExt's RetryCount is the number of times the
// message has been delivered before this claim, which is exactly the
// 0-based retry index of the delivery this claim is about to make.
func (a *StreamAdapter) claimPendingMessages(ctx context.Context, eventChan chan<- *events.Event) {
	ticker := time.NewTicker(a.config.RetryTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Update pending/DLQ metrics
			a.updatePendingMetrics(ctx)

			if !a.claimPendingOnce(ctx, eventChan) {
				return // context cancelled
			}
		}
	}
}

// claimPendingOnce claims and redelivers idle pending messages, paging
// through the pending entries list until it is exhausted. It reports false
// when the context was cancelled mid-scan.
func (a *StreamAdapter) claimPendingOnce(ctx context.Context, eventChan chan<- *events.Event) bool {
	start := "-"
	for {
		if ctx.Err() != nil {
			return false
		}

		pending, err := a.client.XPendingExt(ctx, &goredis.XPendingExtArgs{
			Stream: a.config.StreamName,
			Group:  a.config.ConsumerGroup,
			Start:  start,
			End:    "+",
			Count:  a.config.BatchSize,
		}).Result()

		if err != nil {
			if isNoGroupError(err) {
				_ = a.ensureConsumerGroup(ctx)
			}
			// Log error and continue next tick
			return ctx.Err() == nil
		}
		if len(pending) == 0 {
			return ctx.Err() == nil
		}

		for _, p := range pending {
			if ctx.Err() != nil {
				return false
			}

			// Only claim if idle longer than ClaimMinIdleTime
			if p.Idle < a.config.ClaimMinIdleTime {
				continue
			}

			// p.RetryCount deliveries have already happened. This claim
			// would be delivery number p.RetryCount+1, i.e. retry index
			// p.RetryCount. A message may be delivered at most
			// MaxRetries+1 times in total (retry indexes
			// 0..MaxRetries), so if p.RetryCount > MaxRetries those
			// deliveries already happened without an ACK or NACK (e.g.
			// the consumer crashed or panicked): dead-letter/drop the
			// message instead of delivering it again.
			if p.RetryCount > int64(a.config.MaxRetries) {
				_ = a.exhaustMessage(ctx, p.ID)
				continue
			}

			// Claim the message
			claimed, err := a.client.XClaim(ctx, &goredis.XClaimArgs{
				Stream:   a.config.StreamName,
				Group:    a.config.ConsumerGroup,
				Consumer: a.config.ConsumerName,
				MinIdle:  a.config.ClaimMinIdleTime,
				Messages: []string{p.ID},
			}).Result()

			if err != nil {
				// Log error and continue
				continue
			}

			// Process claimed messages
			for _, message := range claimed {
				// Deliveries before this claim == retry index of this delivery.
				retryCount := int(p.RetryCount)

				// Record retry metric
				if a.metrics != nil && a.metrics.RedisStreamRetryTotal != nil {
					a.metrics.RedisStreamRetryTotal.WithLabelValues(a.config.StreamName).Inc()
				}

				// Process the message
				event, err := a.processMessage(ctx, message, retryCount)
				if err != nil {
					// Log error and continue. The message stays pending
					// and its delivery count was already incremented by
					// the claim, so even undeliverable entries are
					// eventually exhausted by the check above.
					continue
				}

				// Send to channel
				select {
				case eventChan <- event:
					// Event sent for retry
				case <-ctx.Done():
					return false
				}
			}
		}

		if int64(len(pending)) < a.config.BatchSize {
			return true // last page: scan complete
		}

		next := nextPendingStart(pending[len(pending)-1].ID)
		if next == "" || next == start {
			return true // cannot advance; avoid spinning on this page
		}
		start = next
	}
}

// nextPendingStart returns the exclusive starting ID for the next page of
// pending entries after id (a Redis Stream ID such as "1710000000000-3").
// It increments the sequence part, or the millisecond part on sequence
// overflow. It returns "" if id cannot be parsed.
func nextPendingStart(id string) string {
	msPart, seqPart, ok := strings.Cut(id, "-")
	if !ok {
		return ""
	}

	ms, err := strconv.ParseUint(msPart, 10, 64)
	if err != nil {
		return ""
	}

	seq, err := strconv.ParseUint(seqPart, 10, 64)
	if err != nil {
		return ""
	}

	const maxSeq = (1 << 48) - 1 // Redis Stream IDs are 48-bit ms + 48-bit seq
	if seq >= maxSeq {
		ms++
		seq = 0
	} else {
		seq++
	}

	return strconv.FormatUint(ms, 10) + "-" + strconv.FormatUint(seq, 10)
}

// updatePendingMetrics updates the pending messages gauge.
func (a *StreamAdapter) updatePendingMetrics(ctx context.Context) {
	if a.metrics == nil {
		return
	}

	// Get pending count
	pending, err := a.client.XPending(ctx, a.config.StreamName, a.config.ConsumerGroup).Result()
	if err == nil {
		a.metrics.RedisStreamPendingMessages.WithLabelValues(a.config.StreamName).Set(float64(pending.Count))
	}

	// Get DLQ count if enabled
	if a.config.DLQEnabled {
		dlqLen, err := a.client.XLen(ctx, a.config.DLQStreamName).Result()
		if err == nil {
			a.metrics.RedisStreamDLQMessages.WithLabelValues(a.config.StreamName).Set(float64(dlqLen))
		}
	}
}

// moveToDLQ moves a message to the Dead Letter Queue.
func (a *StreamAdapter) moveToDLQ(ctx context.Context, messageID string) error {
	// Read the message from pending
	messages, err := a.client.XRange(ctx, a.config.StreamName, messageID, messageID).Result()
	if err != nil {
		return fmt.Errorf("failed to read message %s: %w", messageID, err)
	}
	if len(messages) == 0 {
		return fmt.Errorf("message %s not found in stream %s", messageID, a.config.StreamName)
	}

	message := messages[0]

	// Add to DLQ stream with original data + metadata
	_, err = a.client.XAdd(ctx, &goredis.XAddArgs{
		Stream: a.config.DLQStreamName,
		Values: map[string]interface{}{
			"event":               message.Values["event"],
			"original_stream":     a.config.StreamName,
			"original_message_id": messageID,
			"retry_count":         a.config.MaxRetries,
			"moved_at":            time.Now().UTC().Format(time.RFC3339),
		},
	}).Result()

	if err != nil {
		return fmt.Errorf("failed to add to DLQ: %w", err)
	}

	// Record DLQ metric
	if a.metrics != nil && a.metrics.RedisStreamDLQMovedTotal != nil {
		a.metrics.RedisStreamDLQMovedTotal.WithLabelValues(a.config.StreamName).Inc()
	}

	return nil
}
