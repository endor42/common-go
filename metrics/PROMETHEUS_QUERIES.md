# Prometheus Metrics Queries

This document provides example Prometheus queries for monitoring HTTP request latencies and calculating percentiles (p50, p95, p99) for each endpoint.

## Available Metrics

### `{namespace}_http_request_duration_seconds`
Histogram of HTTP request durations in seconds. Used for calculating latency percentiles per endpoint.

**Labels:**
- `method`: HTTP method (GET, POST, etc.)
- `path`: Normalized endpoint path (e.g., `v1_status`, `v1_token_authorise`)
- `status`: HTTP status code (200, 404, 500, etc.)

**Buckets:** 2ms, 5ms, 10ms, 25ms, 50ms, 100ms, 250ms, 500ms, 1s, 2.5s, 5s

### `{namespace}_http_requests_total`
Counter of total HTTP requests.

**Labels:**
- `status`: HTTP status code
- `path`: Normalized endpoint path

### `{namespace}_app_info`
Gauge with application version information.

**Labels:**
- `version`: Application version

## Percentile Queries

### P50 (Median) Latency by Endpoint

```promql
histogram_quantile(0.50, 
  sum by (path, le) (
    rate(iam_http_request_duration_seconds_bucket[5m])
  )
)
```

### P95 Latency by Endpoint

```promql
histogram_quantile(0.95, 
  sum by (path, le) (
    rate(iam_http_request_duration_seconds_bucket[5m])
  )
)
```

### P99 Latency by Endpoint

```promql
histogram_quantile(0.99, 
  sum by (path, le) (
    rate(iam_http_request_duration_seconds_bucket[5m])
  )
)
```

### P50, P95, P99 for a Specific Endpoint

```promql
# P50 for /v1/status endpoint
histogram_quantile(0.50, 
  sum by (le) (
    rate(iam_http_request_duration_seconds_bucket{path="v1_status"}[5m])
  )
)

# P95 for /v1/status endpoint
histogram_quantile(0.95, 
  sum by (le) (
    rate(iam_http_request_duration_seconds_bucket{path="v1_status"}[5m])
  )
)

# P99 for /v1/status endpoint
histogram_quantile(0.99, 
  sum by (le) (
    rate(iam_http_request_duration_seconds_bucket{path="v1_status"}[5m])
  )
)
```

### P50, P95, P99 by HTTP Method

```promql
histogram_quantile(0.95, 
  sum by (method, path, le) (
    rate(iam_http_request_duration_seconds_bucket[5m])
  )
)
```

### P95 Latency for Successful Requests Only (2xx status codes)

```promql
histogram_quantile(0.95, 
  sum by (path, le) (
    rate(iam_http_request_duration_seconds_bucket{status=~"2.."}[5m])
  )
)
```

## Request Rate Queries

### Total Request Rate (requests per second)

```promql
sum(rate(iam_http_requests_total[5m]))
```

### Request Rate by Endpoint

```promql
sum by (path) (rate(iam_http_requests_total[5m]))
```

### Request Rate by Status Code

```promql
sum by (status) (rate(iam_http_requests_total[5m]))
```

### Error Rate (4xx and 5xx responses)

```promql
sum(rate(iam_http_requests_total{status=~"[45].."}[5m]))
```

## Combined Queries for Dashboards

### RED Method Dashboard

**Rate** - Requests per second by endpoint:
```promql
sum by (path) (rate(iam_http_requests_total[5m]))
```

**Errors** - Error rate percentage:
```promql
sum(rate(iam_http_requests_total{status=~"[45].."}[5m])) 
/ 
sum(rate(iam_http_requests_total[5m])) * 100
```

**Duration** - P95 latency by endpoint:
```promql
histogram_quantile(0.95, 
  sum by (path, le) (
    rate(iam_http_request_duration_seconds_bucket[5m])
  )
)
```

## Grafana Panel Examples

### Latency Percentiles Panel (Graph)

Create a graph panel with multiple queries:
- Query A (P50): `histogram_quantile(0.50, sum by (path, le) (rate(iam_http_request_duration_seconds_bucket[5m])))`
- Query B (P95): `histogram_quantile(0.95, sum by (path, le) (rate(iam_http_request_duration_seconds_bucket[5m])))`
- Query C (P99): `histogram_quantile(0.99, sum by (path, le) (rate(iam_http_request_duration_seconds_bucket[5m])))`

Legend: `{{path}} - p50/p95/p99`

### Heatmap Panel

Query: `sum(increase(iam_http_request_duration_seconds_bucket[1m])) by (le)`

Format: Heatmap

