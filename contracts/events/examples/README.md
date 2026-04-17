# Event Dispatcher Examples

Complete, runnable examples demonstrating the event dispatcher system.

## Table of Contents

- [Basic Example](#basic-example) - In-memory, simple setup
- [Redis Example](#redis-example) - Production Redis setup
- [Metrics Example](#metrics-example) - Prometheus metrics integration

---

## Basic Example

**Location:** `basic/main.go`

Demonstrates core concepts with in-memory adapter.

### What it shows:
- Event creation and publishing
- Subscriber implementation
- Pattern matching (exact, prefix, wildcard)
- Multiple subscribers
- Worker pool concurrency
- Correlation IDs and metadata

### Run it:

```bash
cd basic
go run main.go
```

### Expected output:

```
=== Event Dispatcher Basic Example ===

Publishing events...

[AuditSubscriber] Logged: user.created.v1 (ID: abc-123...)
[EmailSubscriber] Received: user.created.v1
  → Sending welcome email to alice@example.com
[AuditSubscriber] Logged: user.verified.v1 (ID: def-456...)
[EmailSubscriber] Received: user.verified.v1
  → Sending verification confirmation to alice@example.com
[AuditSubscriber] Logged: profile.updated.v1 (ID: ghi-789...)

✅ All events processed!

Notice:
- EmailSubscriber only received user.* events
- AuditSubscriber received all events (*)
- Events processed concurrently by worker pool
```

### Key concepts:
- Simple in-memory setup
- No dependencies (no Redis)
- Perfect for learning and testing

---

## Redis Example

**Location:** `redis/main.go`

Demonstrates production setup with Redis Streams.

### What it shows:
- Redis Stream adapter setup
- Persistent events
- Automatic retries
- Dead Letter Queue
- Consumer groups
- Graceful shutdown
- Error handling and recovery

### Prerequisites:

```bash
# Start Redis
docker run -d -p 6379:6379 redis:7-alpine

# Or use existing Redis
export REDIS_ADDR=localhost:6379
```

### Run it:

```bash
cd redis
go run main.go
```

### Expected output:

```
=== Event Dispatcher Redis Example ===

✓ Connected to Redis

✓ Redis adapter created (stream: orders)

Starting listener...

Publishing events...

Published: order 1
[NotificationSubscriber] Sending notification: order.created.v1
[PaymentSubscriber] Processing order: abc-123...
  → Processing payment for order ord_1: $10.00
  ✓ Payment processed successfully

Published: order 2
...

✓ All events published

Waiting for processing... (Press Ctrl+C to stop)

^C

Shutting down gracefully...
✅ Shutdown complete

Key Features Demonstrated:
- Persistent events (survive restarts)
- Automatic retries (failed events retry)
- DLQ (after max retries)
- Consumer groups (multiple workers)
- ACK/NACK (message acknowledgment)
```

### Key concepts:
- Production-ready setup
- Event persistence
- Retry logic and DLQ
- Scalable with consumer groups

### Experiment:

1. **Stop the program** (`Ctrl+C`) while events are processing
2. **Restart it** - Events will be reprocessed (at-least-once delivery)
3. **Check DLQ** for failed events:
   ```bash
   redis-cli XRANGE orders:dlq - +
   ```

---

## Metrics Example

**Location:** `metrics/main.go`

Demonstrates Prometheus metrics integration.

### What it shows:
- Metrics endpoint setup
- All available metrics
- Different event types with varying latencies
- Real-time metrics collection
- Example Prometheus queries

### Run it:

```bash
cd metrics
go run main.go
```

### Expected output:

```
=== Event Dispatcher Metrics Example ===

✓ Metrics endpoint: http://localhost:9090/metrics

Publishing events to generate metrics...

Publishing 20 x data.small.v1 events...
[FastProcessor] Quick processing
[DataProcessor] Processing data.small.v1 (10ms)
...

Publishing 10 x data.medium.v1 events...
[DataProcessor] Processing data.medium.v1 (50ms)
...

Publishing 5 x data.large.v1 events...
[DataProcessor] Processing data.large.v1 (200ms)
...

✓ All events published

Waiting for processing...

=== Available Metrics ===

Visit http://localhost:9090/metrics to see:

Event Throughput:
  - events_dispatched_total
  - events_received_total
  - events_processed_total

Errors:
  - events_dispatch_failed_total
  - events_failed_total

Latency:
  - events_dispatch_duration_seconds
  - events_processing_duration_seconds

Worker Pool:
  - events_listener_workers_active
  - events_listener_queue_depth

Press Ctrl+C to stop...
```

### View metrics:

Open browser to `http://localhost:9090/metrics`

Example metrics output:

```
# HELP events_dispatched_total Total number of events dispatched
# TYPE events_dispatched_total counter
events_dispatched_total{adapter="memory",event_name="data.small.v1"} 20
events_dispatched_total{adapter="memory",event_name="data.medium.v1"} 10
events_dispatched_total{adapter="memory",event_name="data.large.v1"} 5

# HELP events_processing_duration_seconds Event processing duration in seconds
# TYPE events_processing_duration_seconds histogram
events_processing_duration_seconds_bucket{event_name="data.small.v1",subscriber="DataProcessor",le="0.005"} 0
events_processing_duration_seconds_bucket{event_name="data.small.v1",subscriber="DataProcessor",le="0.01"} 15
events_processing_duration_seconds_bucket{event_name="data.small.v1",subscriber="DataProcessor",le="0.025"} 20
...
```

### Key concepts:
- Automatic metrics collection
- Prometheus integration
- Multiple metric types (counter, histogram, gauge)
- Production observability

---

## Building Examples

All examples can be built:

```bash
# Build all
cd examples
for dir in basic redis metrics; do
    (cd $dir && go build -o $dir)
done

# Run built binary
./basic/basic
./redis/redis
./metrics/metrics
```

---

## Next Steps

1. **Try the basic example** to understand core concepts
2. **Run the Redis example** to see production features
3. **Explore metrics** to understand observability
4. Read the [Usage Guide](../docs/USAGE.md) for detailed documentation
5. Check [Metrics Reference](../docs/METRICS.md) for monitoring details

---

## Troubleshooting

### "Cannot connect to Redis"
- Make sure Redis is running: `docker run -d -p 6379:6379 redis:7-alpine`
- Check `REDIS_ADDR` environment variable

### "Port 9090 already in use"
- Change the port in `metrics/main.go`
- Or stop the process using port 9090

### Events not being processed
- Check that listener is started: `go listener.Listen(ctx)`
- Verify subscriber patterns match event names
- Check logs for errors

---

## Additional Resources

- [Complete Usage Guide](../docs/USAGE.md)
- [Metrics Reference](../docs/METRICS.md)
- [Best Practices](../docs/BEST_PRACTICES.md)
- [API Documentation](../)
