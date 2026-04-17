package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/endor42/common-go/contracts/events"
	"github.com/endor42/common-go/contracts/events/adapters/memory"
	"github.com/endor42/common-go/contracts/events/metrics"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// DataProcessor simulates varying processing times.
type DataProcessor struct{}

func (s *DataProcessor) GetSubscribedEvents() []string {
	return []string{"data.*"}
}

func (s *DataProcessor) Handle(event *events.Event) error {
	payload := event.Payload.(map[string]interface{})
	processingTime := payload["processing_time"].(float64)

	fmt.Printf("[DataProcessor] Processing %s (%.0fms)\n", event.Name, processingTime)
	time.Sleep(time.Duration(processingTime) * time.Millisecond)

	// Simulate occasional failures
	if time.Now().UnixNano()%5 == 0 {
		return fmt.Errorf("processing failed")
	}

	return nil
}

// FastProcessor for comparison.
type FastProcessor struct{}

func (s *FastProcessor) GetSubscribedEvents() []string {
	return []string{"data.small.v1"}
}

func (s *FastProcessor) Handle(event *events.Event) error {
	fmt.Printf("[FastProcessor] Quick processing\n")
	time.Sleep(10 * time.Millisecond)
	return nil
}

func main() {
	fmt.Println("=== Event Dispatcher Metrics Example ===\n")

	// Step 1: Start Prometheus metrics endpoint
	http.Handle("/metrics", promhttp.Handler())
	go func() {
		fmt.Println("✓ Metrics endpoint: http://localhost:9090/metrics\n")
		if err := http.ListenAndServe(":9090", nil); err != nil {
			log.Fatalf("Failed to start metrics server: %v", err)
		}
	}()

	// Step 2: Create components
	adapter := memory.NewAdapter()
	defer adapter.Close()

	dispatcher := events.NewDispatcher()
	dispatcher.RegisterAdapter(adapter)

	listener := events.NewListener(adapter, 5)
	listener.RegisterSubscriber(&DataProcessor{})
	listener.RegisterSubscriber(&FastProcessor{})

	// Step 3: Start listener
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := listener.Listen(ctx); err != nil {
			log.Printf("Listener error: %v", err)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	// Step 4: Publish events with varying characteristics
	fmt.Println("Publishing events to generate metrics...\n")

	eventTypes := []struct {
		name           string
		processingTime float64
		count          int
	}{
		{"data.small.v1", 10, 20},
		{"data.medium.v1", 50, 10},
		{"data.large.v1", 200, 5},
	}

	for _, et := range eventTypes {
		fmt.Printf("Publishing %d x %s events...\n", et.count, et.name)
		for i := 0; i < et.count; i++ {
			event := events.NewEvent(et.name, map[string]interface{}{
				"processing_time": et.processingTime,
			})

			if err := dispatcher.Dispatch(ctx, event); err != nil {
				log.Printf("Dispatch error: %v", err)
			}

			time.Sleep(50 * time.Millisecond)
		}
	}

	fmt.Println("\n✓ All events published")
	fmt.Println("\nWaiting for processing...\n")
	time.Sleep(3 * time.Second)

	// Step 5: Show metrics information
	fmt.Println("=== Available Metrics ===\n")
	fmt.Println("Visit http://localhost:9090/metrics to see:\n")

	fmt.Println("Event Throughput:")
	fmt.Println("  - events_dispatched_total")
	fmt.Println("  - events_received_total")
	fmt.Println("  - events_processed_total")
	fmt.Println("")

	fmt.Println("Errors:")
	fmt.Println("  - events_dispatch_failed_total")
	fmt.Println("  - events_failed_total")
	fmt.Println("")

	fmt.Println("Latency:")
	fmt.Println("  - events_dispatch_duration_seconds")
	fmt.Println("  - events_processing_duration_seconds")
	fmt.Println("")

	fmt.Println("Worker Pool:")
	fmt.Println("  - events_listener_workers_active")
	fmt.Println("  - events_listener_queue_depth")
	fmt.Println("")

	fmt.Println("Example Prometheus Queries:")
	fmt.Println("  # Events per second")
	fmt.Println("  rate(events_dispatched_total[1m])")
	fmt.Println("")
	fmt.Println("  # Error rate")
	fmt.Println("  rate(events_failed_total[1m]) / rate(events_processed_total[1m])")
	fmt.Println("")
	fmt.Println("  # 95th percentile latency")
	fmt.Println("  histogram_quantile(0.95, rate(events_processing_duration_seconds_bucket[1m]))")
	fmt.Println("")

	fmt.Println("Press Ctrl+C to stop...\n")

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n✅ Shutdown complete")
}
