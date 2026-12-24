# Event Dispatcher Metrics Reference

Complete reference for all Prometheus metrics exposed by the event dispatcher system.

## Table of Contents

- [Quick Start](#quick-start)
- [Dispatcher Metrics](#dispatcher-metrics)
- [Listener Metrics](#listener-metrics)
- [Worker Pool Metrics](#worker-pool-metrics)
- [Redis Adapter Metrics](#redis-adapter-metrics)
- [Example Queries](#example-queries)
- [Alerting](#alerting)

---

## Quick Start

### Enable Metrics

Metrics are automatically enabled when using default constructors:

```go
import "github.com/prometheus/client_golang/prometheus/promhttp"

// Start metrics endpoint
http.Handle("/metrics", promhttp.Handler())
go http.ListenAndServe(":9090", nil)

// Use event dispatcher normally
dispatcher := events.NewDispatcher()
listener := events.NewListener(adapter, 10)
```

Visit `http://localhost:9090/metrics` to see all metrics.

### Custom Registry

```go
registry := prometheus.NewRegistry()
customMetrics := metrics.NewEventMetricsWithRegistry(registry)

dispatcher := events.NewDispatcherWithMetrics(customMetrics)
listener := events.NewListenerWithMetrics(adapter, 10, customMetrics)
```

---

## Dispatcher Metrics

### events_dispatched_total

**Type:** Counter  
**Description:** Total number of events successfully dispatched  
**Labels:**
- `event_name` - Event name (e.g., `user.created.v1`)
- `adapter` - Adapter name (e.g., `redis_stream`, `memory`)

**Example:**
```promql
# Events per second
rate(events_dispatched_total[5m])

# Events per second by event type
sum by (event_name) (rate(events_dispatched_total[5m]))

# Events per second by adapter
sum by (adapter) (rate(events_dispatched_total[5m]))
```

### events_dispatch_failed_total

**Type:** Counter  
**Description:** Total number of failed event dispatches  
**Labels:**
- `event_name` - Event name
- `adapter` - Adapter name
- `error_type` - Error classification (`timeout`, `connection`, `serialization`, etc.)

**Example:**
```promql
# Error rate
rate(events_dispatch_failed_total[5m])

# Errors by type
sum by (error_type) (rate(events_dispatch_failed_total[5m]))

# Error rate percentage
rate(events_dispatch_failed_total[5m]) / rate(events_dispatched_total[5m]) * 100
```

### events_dispatch_duration_seconds

**Type:** Histogram  
**Description:** Event dispatch duration in seconds  
**Labels:**
- `event_name` - Event name
- `adapter` - Adapter name

**Buckets:** `.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10`

**Example:**
```promql
# Average dispatch latency
rate(events_dispatch_duration_seconds_sum[5m]) / rate(events_dispatch_duration_seconds_count[5m])

# 95th percentile latency
histogram_quantile(0.95, rate(events_dispatch_duration_seconds_bucket[5m]))

# 99th percentile latency
histogram_quantile(0.99, rate(events_dispatch_duration_seconds_bucket[5m]))
```

---

## Listener Metrics

### events_received_total

**Type:** Counter  
**Description:** Total number of events received by listeners  
**Labels:**
- `event_name` - Event name

**Example:**
```promql
# Events received per second
rate(events_received_total[5m])

# Events received by type
sum by (event_name) (rate(events_received_total[5m]))
```

### events_processed_total

**Type:** Counter  
**Description:** Total number of events successfully processed  
**Labels:**
- `event_name` - Event name
- `subscriber` - Subscriber type name (e.g., `EmailSubscriber`)

**Example:**
```promql
# Processing rate
rate(events_processed_total[5m])

# Processing rate by subscriber
sum by (subscriber) (rate(events_processed_total[5m]))

# Processing rate by event type
sum by (event_name) (rate(events_processed_total[5m]))
```

### events_failed_total

**Type:** Counter  
**Description:** Total number of events that failed processing  
**Labels:**
- `event_name` - Event name
- `subscriber` - Subscriber type name
- `error_type` - Error classification

**Example:**
```promql
# Processing error rate
rate(events_failed_total[5m])

# Errors by subscriber
sum by (subscriber) (rate(events_failed_total[5m]))

# Processing error percentage
rate(events_failed_total[5m]) / rate(events_processed_total[5m]) * 100
```

### events_processing_duration_seconds

**Type:** Histogram  
**Description:** Event processing duration in seconds  
**Labels:**
- `event_name` - Event name
- `subscriber` - Subscriber type name

**Buckets:** `.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10`

**Example:**
```promql
# Average processing time
rate(events_processing_duration_seconds_sum[5m]) / rate(events_processing_duration_seconds_count[5m])

# 95th percentile by subscriber
histogram_quantile(0.95, sum by (subscriber, le) (rate(events_processing_duration_seconds_bucket[5m])))

# Slow subscribers (> 1s)
rate(events_processing_duration_seconds_bucket{le="1"}[5m]) < rate(events_processing_duration_seconds_count[5m])
```

---

## Worker Pool Metrics

### events_listener_workers_active

**Type:** Gauge  
**Description:** Number of active worker goroutines  
**Labels:**
- `listener_id` - Unique listener instance ID

**Example:**
```promql
# Active workers
events_listener_workers_active

# Total workers across all listeners
sum(events_listener_workers_active)
```

### events_listener_queue_depth

**Type:** Gauge  
**Description:** Number of events queued for processing  
**Labels:**
- `listener_id` - Unique listener instance ID

**Example:**
```promql
# Current queue depth
events_listener_queue_depth

# Queue growing (derivative > 0)
deriv(events_listener_queue_depth[5m]) > 0

# Queue utilization percentage (assuming 100 buffer)
events_listener_queue_depth / 100 * 100
```

---

## Redis Adapter Metrics

### events_redis_stream_pending_messages

**Type:** Gauge
**Description:** Number of pending (unacknowledged) messages in Redis Stream
**Labels:**
- `stream_name` - Redis stream name

**Example:**
```promql
# Pending messages
events_redis_stream_pending_messages

# Pending growing (backlog building up)
deriv(events_redis_stream_pending_messages[5m]) > 0

# High pending count (alert threshold)
events_redis_stream_pending_messages > 1000
```

### events_redis_stream_dlq_messages

**Type:** Gauge
**Description:** Number of messages in Dead Letter Queue
**Labels:**
- `stream_name` - Redis stream name

**Example:**
```promql
# DLQ depth
events_redis_stream_dlq_messages

# DLQ growing (failures increasing)
deriv(events_redis_stream_dlq_messages[5m]) > 0

# DLQ not empty (should investigate)
events_redis_stream_dlq_messages > 0
```

### events_redis_stream_retry_total

**Type:** Counter
**Description:** Total number of message retries
**Labels:**
- `stream_name` - Redis stream name

**Example:**
```promql
# Retry rate
rate(events_redis_stream_retry_total[5m])

# High retry rate (potential issues)
rate(events_redis_stream_retry_total[5m]) > 10
```

### events_redis_stream_dlq_moved_total

**Type:** Counter
**Description:** Total number of messages moved to DLQ
**Labels:**
- `stream_name` - Redis stream name

**Example:**
```promql
# DLQ move rate
rate(events_redis_stream_dlq_moved_total[5m])

# Messages moved to DLQ (failures)
increase(events_redis_stream_dlq_moved_total[1h])
```

### events_redis_stream_dropped_total

**Type:** Counter
**Description:** Total number of messages dropped after exhausting retries when the DLQ is disabled (`DLQEnabled: false`). A non-zero rate means messages are being lost — enable the DLQ or investigate the failures.
**Labels:**
- `stream_name` - Redis stream name

**Example:**
```promql
# Dropped messages (lost failures)
increase(events_redis_stream_dropped_total[1h])
```

---

## Example Queries

### Event Throughput

```promql
# Total events per second
sum(rate(events_dispatched_total[5m]))

# Events per second by type (top 10)
topk(10, sum by (event_name) (rate(events_dispatched_total[5m])))

# Events per minute (for dashboards)
sum(rate(events_dispatched_total[1m])) * 60
```

### Error Rates

```promql
# Overall error percentage
sum(rate(events_dispatch_failed_total[5m])) / sum(rate(events_dispatched_total[5m])) * 100

# Error rate by event type
sum by (event_name) (rate(events_failed_total[5m])) / sum by (event_name) (rate(events_processed_total[5m])) * 100

# Errors by type (troubleshooting)
sum by (error_type) (rate(events_dispatch_failed_total[5m]))
```

### Latency Analysis

```promql
# Dispatch latency percentiles
histogram_quantile(0.50, rate(events_dispatch_duration_seconds_bucket[5m]))  # p50
histogram_quantile(0.95, rate(events_dispatch_duration_seconds_bucket[5m]))  # p95
histogram_quantile(0.99, rate(events_dispatch_duration_seconds_bucket[5m]))  # p99

# Processing latency by subscriber
histogram_quantile(0.95, sum by (subscriber, le) (rate(events_processing_duration_seconds_bucket[5m])))

# Slow events (> 1s at p95)
histogram_quantile(0.95, sum by (event_name, le) (rate(events_processing_duration_seconds_bucket[5m]))) > 1
```

### Queue Health

```promql
# Queue depth percentage (assuming 100 max)
events_listener_queue_depth / 100 * 100

# Queue saturation (depth near max)
events_listener_queue_depth > 80

# Queue growth rate (events/sec being queued)
deriv(events_listener_queue_depth[5m])
```

### Redis Health

```promql
# Pending messages health check
events_redis_stream_pending_messages < 100  # OK if < 100

# DLQ not growing
deriv(events_redis_stream_dlq_messages[5m]) <= 0

# Retry success rate (retries leading to success)
rate(events_redis_stream_retry_total[5m]) - rate(events_redis_stream_dlq_moved_total[5m])
```

---

## Alerting

### Critical Alerts

#### DLQ Growing
```yaml
- alert: EventDLQGrowing
  expr: deriv(events_redis_stream_dlq_messages[5m]) > 0
  for: 10m
  labels:
    severity: critical
  annotations:
    summary: "Dead Letter Queue is growing"
    description: "DLQ for {{ $labels.stream_name }} has been growing for 10 minutes"
```

#### High Error Rate
```yaml
- alert: EventHighErrorRate
  expr: |
    sum(rate(events_dispatch_failed_total[5m]))
    /
    sum(rate(events_dispatched_total[5m])) * 100 > 5
  for: 5m
  labels:
    severity: critical
  annotations:
    summary: "Event dispatch error rate > 5%"
```

### Warning Alerts

#### High Latency
```yaml
- alert: EventHighLatency
  expr: |
    histogram_quantile(0.99,
      rate(events_processing_duration_seconds_bucket[5m])
    ) > 1
  for: 10m
  labels:
    severity: warning
  annotations:
    summary: "Event processing latency > 1s (p99)"
```

#### Queue Depth High
```yaml
- alert: EventQueueDepthHigh
  expr: events_listener_queue_depth > 80
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "Event queue depth > 80"
```

#### Pending Messages High
```yaml
- alert: EventPendingMessagesHigh
  expr: events_redis_stream_pending_messages > 1000
  for: 10m
  labels:
    severity: warning
  annotations:
    summary: "Redis Stream has > 1000 pending messages"
```

---

## Dashboard Panels

### Event Throughput Panel

```promql
# Query
sum(rate(events_dispatched_total[5m]))

# Legend: Events/sec
# Visualization: Graph (line)
# Y-axis: Events per second
```

### Error Rate Panel

```promql
# Query
sum(rate(events_dispatch_failed_total[5m]))
/
sum(rate(events_dispatched_total[5m])) * 100

# Legend: Error %
# Visualization: Graph (line)
# Y-axis: Percentage (0-100)
# Threshold: 5% (warning)
```

### Latency Panel

```promql
# Queries (multiple)
histogram_quantile(0.50, rate(events_processing_duration_seconds_bucket[5m]))  # p50
histogram_quantile(0.95, rate(events_processing_duration_seconds_bucket[5m]))  # p95
histogram_quantile(0.99, rate(events_processing_duration_seconds_bucket[5m]))  # p99

# Legend: {{quantile}}
# Visualization: Graph (line)
# Y-axis: Seconds
```

---

## Best Practices

### Metric Collection

1. **Use appropriate intervals**
   - Short-term: `[1m]` for dashboards
   - Medium-term: `[5m]` for alerts
   - Long-term: `[1h]` for trends

2. **Avoid high cardinality**
   - ❌ Don't use event IDs as labels
   - ❌ Don't use user IDs as labels
   - ✅ Use event names (bounded set)
   - ✅ Use error types (classified)

3. **Monitor key metrics**
   - Throughput (events/sec)
   - Error rate (%)
   - Latency (p95, p99)
   - Queue depth
   - DLQ depth

### Performance Tuning

Monitor these metrics to tune performance:

1. **events_listener_queue_depth**
   - High depth → increase worker count
   - Always zero → decrease worker count

2. **events_processing_duration_seconds**
   - High latency → optimize subscriber code
   - Varies by event type → consider separate listeners

3. **events_redis_stream_pending_messages**
   - Growing → scale horizontally (more consumers)
   - High but stable → acceptable

---

## Next Steps

- [Grafana Dashboards](GRAFANA.md) - Ready-to-use dashboard JSON
- [Alerting Rules](ALERTS.md) - Complete Prometheus alert rules
- [Best Practices](BEST_PRACTICES.md) - Production recommendations
- [Troubleshooting](TROUBLESHOOTING.md) - Debug performance issues

