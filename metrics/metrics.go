package metrics

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/viper"
)

type PrometheusMiddleware struct {
	Histogram *prometheus.HistogramVec
	Counter   *prometheus.CounterVec
	Info      *prometheus.GaugeVec
}

func PrometheusHandler() gin.HandlerFunc {
	h := promhttp.Handler()

	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func NewPrometheusMiddleware(namespace string) *PrometheusMiddleware {
	// used for monitoring and alerting (RED method)
	// Custom buckets optimized for API latency measurements (in seconds)
	// Covers: 2ms, 5ms, 10ms, 25ms, 50ms, 100ms, 250ms, 500ms, 1s, 2.5s, 5s
	histogram := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: namespace,
		Subsystem: "http",
		Name:      "request_duration_seconds",
		Help:      "Histogram of HTTP request durations in seconds. Use for calculating p50, p95, p99 latencies per endpoint.",
		Buckets:   []float64{.002, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
	}, []string{"method", "path", "status"})

	// used for horizontal pod auto-scaling (Kubernetes HPA v2)
	counter := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "The total number of HTTP requests.",
		},
		[]string{"status", "path"},
	)

	// App info
	info := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: namespace,
		Subsystem: "app",
		Name:      "info",
		Help:      "Information about the Iam service environment.",
	},
		[]string{"version"},
	)

	prometheus.MustRegister(histogram)
	prometheus.MustRegister(counter)
	prometheus.MustRegister(info)

	// Register app info
	info.With(prometheus.Labels{"version": viper.GetString("APP_VERSION")}).Set(1)

	return &PrometheusMiddleware{
		Histogram: histogram,
		Counter:   counter,
		Info:      info,
	}
}

func (p *PrometheusMiddleware) GinHandler(c *gin.Context) {
	begin := time.Now()
	path := p.getRouteName(c.Request)

	// Pass on to the next-in-chain
	c.Next()
	var (
		status = strconv.Itoa(c.Writer.Status())
		took   = time.Since(begin)
	)

	// Record request duration for percentile calculations (p50, p95, p99)
	p.Histogram.WithLabelValues(c.Request.Method, path, status).Observe(took.Seconds())
	p.Counter.WithLabelValues(status, path).Inc()
}

func (p *PrometheusMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		begin := time.Now()
		interceptor := &interceptor{ResponseWriter: w, statusCode: http.StatusOK}
		path := p.getRouteName(r)
		next.ServeHTTP(interceptor.wrappedResponseWriter(), r)
		var (
			status = strconv.Itoa(interceptor.statusCode)
			took   = time.Since(begin)
		)
		// Record request duration for percentile calculations (p50, p95, p99)
		p.Histogram.WithLabelValues(r.Method, path, status).Observe(took.Seconds())
		p.Counter.WithLabelValues(status, path).Inc()
	})
}

// converts gorilla mux routes from '/api/delay/{wait}' to 'api_delay_wait'
func (p *PrometheusMiddleware) getRouteName(r *http.Request) string {
	if mux.CurrentRoute(r) != nil {
		if name := mux.CurrentRoute(r).GetName(); len(name) > 0 {
			return urlToLabel(name)
		}
		if path, err := mux.CurrentRoute(r).GetPathTemplate(); err == nil {
			if len(path) > 0 {
				return urlToLabel(path)
			}
		}
	}
	return urlToLabel(r.RequestURI)
}

var invalidChars = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// converts a URL path to a string compatible with Prometheus label value.
func urlToLabel(path string) string {
	result := invalidChars.ReplaceAllString(path, "_")
	result = strings.ToLower(strings.Trim(result, "_"))
	if result == "" {
		result = "root"
	}
	return result
}
