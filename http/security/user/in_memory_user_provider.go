package user

import (
	"fmt"
	"sync"
)

// InMemoryUserProvider is a simple in-memory implementation of UserProviderInterface
// This is useful for testing and simple use cases where users are stored in memory
type InMemoryUserProvider struct {
	users map[string]*InMemoryUser // Map of username/token -> user
	mu    sync.RWMutex             // Mutex for thread-safe access
}

// NewInMemoryUserProvider creates a new in-memory user provider
func NewInMemoryUserProvider() *InMemoryUserProvider {
	return &InMemoryUserProvider{
		users: make(map[string]*InMemoryUser),
	}
}

// LoadUserByIdentifier loads a user from memory by their identifier (username, token, email, etc.)
// This method is required by the UserProviderInterface
func (p *InMemoryUserProvider) LoadUserByIdentifier(identifier string) (UserInterface, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	user, exists := p.users[identifier]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", identifier)
	}

	return user, nil
}

// CreateUser creates a new user and adds it to the provider
// The user is indexed by both username and encoded credentials (token)
// The namespace parameter specifies which tenant/namespace this user belongs to
func (p *InMemoryUserProvider) CreateUser(username, credentials string, roles []string, isEnabled bool, namespace string) *InMemoryUser {
	p.mu.Lock()
	defer p.mu.Unlock()

	user := NewInMemoryUser(username, credentials, roles)
	user.SetEnabled(isEnabled)
	user.SetOrganisation(namespace)

	// Store by username
	p.users[username] = user

	// Also store by credentials (token) for token-based lookup
	// This allows LoadUserByIdentifier to work with both username and token
	if credentials != "" {
		p.users[credentials] = user
	}

	return user
}

// AddUser adds an existing InMemoryUser to the provider
// The user is indexed by both username and encoded credentials (token)
func (p *InMemoryUserProvider) AddUser(user *InMemoryUser) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Store by username
	p.users[user.Username] = user

	// Also store by credentials (token) for token-based lookup
	if user.EncodedCredentials != "" {
		p.users[user.EncodedCredentials] = user
	}
}

// RemoveUser removes a user from the provider by username
func (p *InMemoryUserProvider) RemoveUser(username string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if user, exists := p.users[username]; exists {
		// Remove by username
		delete(p.users, username)

		// Remove by credentials (token) if it exists
		if user.EncodedCredentials != "" {
			delete(p.users, user.EncodedCredentials)
		}
	}
}

// GetUser retrieves a user by username (not by token)
func (p *InMemoryUserProvider) GetUser(username string) (*InMemoryUser, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	user, exists := p.users[username]
	return user, exists
}

// UserExists checks if a user exists by username
func (p *InMemoryUserProvider) UserExists(username string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	_, exists := p.users[username]
	return exists
}

// Count returns the number of unique users in the provider
func (p *InMemoryUserProvider) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Count unique usernames (not tokens)
	uniqueUsers := make(map[string]bool)
	for _, user := range p.users {
		uniqueUsers[user.Username] = true
	}

	return len(uniqueUsers)
}

// Clear removes all users from the provider
func (p *InMemoryUserProvider) Clear() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.users = make(map[string]*InMemoryUser)
}
