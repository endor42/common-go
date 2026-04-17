package events

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// MockAdapter for testing
type MockAdapter struct {
	mu                 sync.Mutex
	PublishCallCount   int
	LastPublishedEvent *Event
	PublishError       error
	SubscribeCalled    bool
	CloseCalled        bool
	eventChan          chan *Event
	closed             bool
	name               string
}

func NewMockAdapter(name string) *MockAdapter {
	return &MockAdapter{
		eventChan: make(chan *Event, 100),
		name:      name,
	}
}

func (m *MockAdapter) Publish(ctx context.Context, event *Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return ErrAdapterClosed
	}

	m.PublishCallCount++
	m.LastPublishedEvent = event

	if m.PublishError != nil {
		return m.PublishError
	}

	// Send to channel if anyone is listening
	select {
	case m.eventChan <- event:
	default:
		// Channel full, drop event (testing only)
	}

	return nil
}

func (m *MockAdapter) Subscribe(ctx context.Context) (<-chan *Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil, ErrAdapterClosed
	}

	m.SubscribeCalled = true
	return m.eventChan, nil
}

func (m *MockAdapter) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil // Idempotent
	}

	m.closed = true
	m.CloseCalled = true
	close(m.eventChan)
	return nil
}

func (m *MockAdapter) Name() string {
	if m.name != "" {
		return m.name
	}
	return "mock"
}

func TestDispatcher_RegisterAdapter(t *testing.T) {
	dispatcher := NewDispatcher()
	adapter := NewMockAdapter("test")

	err := dispatcher.RegisterAdapter(adapter)
	assert.NoError(t, err)

	adapters := dispatcher.GetAdapters()
	assert.Len(t, adapters, 1)
}

func TestDispatcher_RegisterNilAdapter(t *testing.T) {
	dispatcher := NewDispatcher()

	err := dispatcher.RegisterAdapter(nil)
	assert.ErrorIs(t, err, ErrNilAdapter)
}

func TestDispatcher_Dispatch_Success(t *testing.T) {
	dispatcher := NewDispatcher()
	mockAdapter := NewMockAdapter("test")
	dispatcher.RegisterAdapter(mockAdapter)

	event := NewEvent("test.v1", map[string]interface{}{"foo": "bar"})
	err := dispatcher.Dispatch(context.Background(), event)

	assert.NoError(t, err)
	assert.Equal(t, 1, mockAdapter.PublishCallCount)
	assert.Equal(t, event, mockAdapter.LastPublishedEvent)
}

func TestDispatcher_Dispatch_NilEvent(t *testing.T) {
	dispatcher := NewDispatcher()
	mockAdapter := NewMockAdapter("test")
	dispatcher.RegisterAdapter(mockAdapter)

	err := dispatcher.Dispatch(context.Background(), nil)
	assert.ErrorIs(t, err, ErrNilEvent)
}

func TestDispatcher_Dispatch_NoAdapters(t *testing.T) {
	dispatcher := NewDispatcher()

	event := NewEvent("test.v1", nil)
	err := dispatcher.Dispatch(context.Background(), event)

	assert.ErrorIs(t, err, ErrNoAdapters)
}

func TestDispatcher_Dispatch_AdapterError(t *testing.T) {
	dispatcher := NewDispatcher()
	mockAdapter := NewMockAdapter("test")
	mockAdapter.PublishError = errors.New("connection failed")
	dispatcher.RegisterAdapter(mockAdapter)

	event := NewEvent("test.v1", nil)
	err := dispatcher.Dispatch(context.Background(), event)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connection failed")
	assert.Contains(t, err.Error(), "test") // Adapter name in error
}

func TestDispatcher_Dispatch_MultipleAdapters_PartialSuccess(t *testing.T) {
	dispatcher := NewDispatcher()

	adapter1 := NewMockAdapter("adapter1")
	adapter1.PublishError = errors.New("adapter1 failed")

	adapter2 := NewMockAdapter("adapter2")
	// adapter2 will succeed

	dispatcher.RegisterAdapter(adapter1)
	dispatcher.RegisterAdapter(adapter2)

	event := NewEvent("test.v1", nil)
	err := dispatcher.Dispatch(context.Background(), event)

	// Should succeed because adapter2 succeeded
	assert.NoError(t, err)
	assert.Equal(t, 1, adapter1.PublishCallCount)
	assert.Equal(t, 1, adapter2.PublishCallCount)
}

func TestDispatcher_Dispatch_MultipleAdapters_AllFail(t *testing.T) {
	dispatcher := NewDispatcher()

	adapter1 := NewMockAdapter("adapter1")
	adapter1.PublishError = errors.New("adapter1 failed")

	adapter2 := NewMockAdapter("adapter2")
	adapter2.PublishError = errors.New("adapter2 failed")

	dispatcher.RegisterAdapter(adapter1)
	dispatcher.RegisterAdapter(adapter2)

	event := NewEvent("test.v1", nil)
	err := dispatcher.Dispatch(context.Background(), event)

	// Should return last error
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "adapter2 failed")
}

func TestDispatcher_Dispatch_ThreadSafety(t *testing.T) {
	dispatcher := NewDispatcher()
	adapter := NewMockAdapter("test")
	dispatcher.RegisterAdapter(adapter)

	var wg sync.WaitGroup
	eventCount := 100

	for i := 0; i < eventCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			event := NewEvent("test.v1", map[string]interface{}{"id": id})
			dispatcher.Dispatch(context.Background(), event)
		}(i)
	}

	wg.Wait()
	assert.Equal(t, eventCount, adapter.PublishCallCount)
}

func TestDispatcher_Close(t *testing.T) {
	dispatcher := NewDispatcher()

	adapter1 := NewMockAdapter("adapter1")
	adapter2 := NewMockAdapter("adapter2")

	dispatcher.RegisterAdapter(adapter1)
	dispatcher.RegisterAdapter(adapter2)

	err := dispatcher.Close()
	assert.NoError(t, err)
	assert.True(t, adapter1.CloseCalled)
	assert.True(t, adapter2.CloseCalled)
}
