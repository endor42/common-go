package events

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// MockSubscriber for testing
type MockSubscriber struct {
	mu              sync.Mutex
	Patterns        []string
	HandleCallCount int
	LastEvent       *Event
	HandleError     error
	HandleFunc      func(*Event) error
}

func (m *MockSubscriber) GetSubscribedEvents() []string {
	return m.Patterns
}

func (m *MockSubscriber) Handle(event *Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.HandleCallCount++
	m.LastEvent = event

	if m.HandleFunc != nil {
		return m.HandleFunc(event)
	}

	return m.HandleError
}

func (m *MockSubscriber) GetCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.HandleCallCount
}

func (m *MockSubscriber) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.HandleCallCount = 0
	m.LastEvent = nil
}

func TestRouter_Register(t *testing.T) {
	router := NewRouter()
	subscriber := &MockSubscriber{
		Patterns: []string{"user.*"},
	}

	err := router.Register(subscriber)
	assert.NoError(t, err)

	subscribers := router.GetSubscribers()
	assert.Len(t, subscribers, 1)
}

func TestRouter_RegisterNilSubscriber(t *testing.T) {
	router := NewRouter()

	err := router.Register(nil)
	assert.ErrorIs(t, err, ErrNilSubscriber)
}

func TestRouter_Route_ExactMatch(t *testing.T) {
	router := NewRouter()
	subscriber := &MockSubscriber{
		Patterns: []string{"user.created.v1"},
	}
	router.Register(subscriber)

	event := NewEvent("user.created.v1", nil)
	err := router.Route(event)

	assert.NoError(t, err)
	assert.Equal(t, 1, subscriber.HandleCallCount)
	assert.Equal(t, event, subscriber.LastEvent)
}

func TestRouter_Route_NoMatch(t *testing.T) {
	router := NewRouter()
	subscriber := &MockSubscriber{
		Patterns: []string{"user.created.v1"},
	}
	router.Register(subscriber)

	event := NewEvent("org.created.v1", nil)
	err := router.Route(event)

	assert.NoError(t, err)
	assert.Equal(t, 0, subscriber.HandleCallCount)
}

func TestRouter_Route_WildcardPrefix(t *testing.T) {
	router := NewRouter()
	subscriber := &MockSubscriber{
		Patterns: []string{"user.*"},
	}
	router.Register(subscriber)

	tests := []struct {
		eventName   string
		shouldMatch bool
	}{
		{"user.created.v1", true},
		{"user.updated.v1", true},
		{"user.deleted.v2", true},
		{"org.created.v1", false},
		{"profile.updated.v1", false},
	}

	for _, tt := range tests {
		t.Run(tt.eventName, func(t *testing.T) {
			subscriber.Reset()
			event := NewEvent(tt.eventName, nil)
			router.Route(event)

			if tt.shouldMatch {
				assert.Equal(t, 1, subscriber.GetCallCount(),
					"Expected %s to match user.*", tt.eventName)
			} else {
				assert.Equal(t, 0, subscriber.GetCallCount(),
					"Expected %s to NOT match user.*", tt.eventName)
			}
		})
	}
}

func TestRouter_Route_WildcardSuffix(t *testing.T) {
	router := NewRouter()
	subscriber := &MockSubscriber{
		Patterns: []string{"*.created.v1"},
	}
	router.Register(subscriber)

	tests := []struct {
		eventName   string
		shouldMatch bool
	}{
		{"user.created.v1", true},
		{"org.created.v1", true},
		{"profile.created.v1", true},
		{"user.updated.v1", false},
		{"user.created.v2", false},
	}

	for _, tt := range tests {
		t.Run(tt.eventName, func(t *testing.T) {
			subscriber.Reset()
			event := NewEvent(tt.eventName, nil)
			router.Route(event)

			if tt.shouldMatch {
				assert.Equal(t, 1, subscriber.GetCallCount(),
					"Expected %s to match *.created.v1", tt.eventName)
			} else {
				assert.Equal(t, 0, subscriber.GetCallCount(),
					"Expected %s to NOT match *.created.v1", tt.eventName)
			}
		})
	}
}

func TestRouter_Route_CatchAll(t *testing.T) {
	router := NewRouter()
	subscriber := &MockSubscriber{
		Patterns: []string{"*"},
	}
	router.Register(subscriber)

	events := []string{
		"user.created.v1",
		"org.updated.v2",
		"profile.deleted.v1",
		"anything.at.all.v99",
	}

	for _, eventName := range events {
		subscriber.Reset()
		event := NewEvent(eventName, nil)
		router.Route(event)

		assert.Equal(t, 1, subscriber.GetCallCount(),
			"Expected %s to match * (catch-all)", eventName)
	}
}

func TestRouter_Route_MultipleSubscribers(t *testing.T) {
	router := NewRouter()

	subscriber1 := &MockSubscriber{Patterns: []string{"user.*"}}
	subscriber2 := &MockSubscriber{Patterns: []string{"user.created.*"}}
	subscriber3 := &MockSubscriber{Patterns: []string{"*.created.v1"}}

	router.Register(subscriber1)
	router.Register(subscriber2)
	router.Register(subscriber3)

	event := NewEvent("user.created.v1", nil)
	err := router.Route(event)

	assert.NoError(t, err)
	assert.Equal(t, 1, subscriber1.HandleCallCount) // Matches user.*
	assert.Equal(t, 1, subscriber2.HandleCallCount) // Matches user.created.*
	assert.Equal(t, 1, subscriber3.HandleCallCount) // Matches *.created.v1
}

func TestRouter_Route_NilEvent(t *testing.T) {
	router := NewRouter()

	err := router.Route(nil)
	assert.ErrorIs(t, err, ErrNilEvent)
}
