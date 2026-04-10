package user

import (
	"sync"
	"testing"
)

// TestNewInMemoryUserProvider tests the creation of a new provider
func TestNewInMemoryUserProvider(t *testing.T) {
	provider := NewInMemoryUserProvider()

	if provider == nil {
		t.Fatal("Expected provider to be created, got nil")
	}

	if provider.Count() != 0 {
		t.Errorf("Expected empty provider, got %d users", provider.Count())
	}
}

// TestCreateUser tests creating a new user
func TestCreateUser(t *testing.T) {
	provider := NewInMemoryUserProvider()

	user := provider.CreateUser("john", "token-123", []string{"ROLE_USER"}, true, "test-namespace")

	if user == nil {
		t.Fatal("Expected user to be created, got nil")
	}

	if user.GetUserIdentifier() != "john" {
		t.Errorf("Expected username 'john', got %s", user.GetUserIdentifier())
	}

	if user.GetEncodedCredentials() != "token-123" {
		t.Errorf("Expected credentials 'token-123', got %s", user.GetEncodedCredentials())
	}

	if user.GetOrganisation() != "test-namespace" {
		t.Errorf("Expected organisation 'test-namespace', got %s", user.GetOrganisation())
	}

	if !user.IsEnabled() {
		t.Error("Expected user to be enabled")
	}

	if provider.Count() != 1 {
		t.Errorf("Expected 1 user, got %d", provider.Count())
	}
}

// TestLoadUserByIdentifier tests loading a user by identifier (username)
func TestLoadUserByIdentifier(t *testing.T) {
	provider := NewInMemoryUserProvider()
	provider.CreateUser("alice", "token-456", []string{"ROLE_ADMIN"}, true, "admin-namespace")

	// Load by username
	user, err := provider.LoadUserByIdentifier("alice")
	if err != nil {
		t.Fatalf("Expected to load user, got error: %v", err)
	}

	if user.GetUserIdentifier() != "alice" {
		t.Errorf("Expected username 'alice', got %s", user.GetUserIdentifier())
	}
}

// TestLoadUserByToken tests loading a user by token (credentials)
func TestLoadUserByToken(t *testing.T) {
	provider := NewInMemoryUserProvider()
	provider.CreateUser("bob", "secret-token-789", []string{"ROLE_USER"}, true, "user-namespace")

	// Load by token (credentials)
	user, err := provider.LoadUserByIdentifier("secret-token-789")
	if err != nil {
		t.Fatalf("Expected to load user by token, got error: %v", err)
	}

	if user.GetUserIdentifier() != "bob" {
		t.Errorf("Expected username 'bob', got %s", user.GetUserIdentifier())
	}
}

// TestLoadUserByIdentifierNotFound tests loading a non-existent user
func TestLoadUserByIdentifierNotFound(t *testing.T) {
	provider := NewInMemoryUserProvider()

	user, err := provider.LoadUserByIdentifier("nonexistent")
	if err == nil {
		t.Error("Expected error when loading non-existent user")
	}

	if user != nil {
		t.Error("Expected nil user when not found")
	}
}

// TestAddUser tests adding an existing user to the provider
func TestAddUser(t *testing.T) {
	provider := NewInMemoryUserProvider()

	user := NewInMemoryUser("charlie", "token-abc", []string{"ROLE_MODERATOR"})
	provider.AddUser(user)

	if provider.Count() != 1 {
		t.Errorf("Expected 1 user, got %d", provider.Count())
	}

	// Load by username
	loadedUser, err := provider.LoadUserByIdentifier("charlie")
	if err != nil {
		t.Fatalf("Expected to load user, got error: %v", err)
	}

	if loadedUser.GetUserIdentifier() != "charlie" {
		t.Errorf("Expected username 'charlie', got %s", loadedUser.GetUserIdentifier())
	}

	// Load by token
	loadedByToken, err := provider.LoadUserByIdentifier("token-abc")
	if err != nil {
		t.Fatalf("Expected to load user by token, got error: %v", err)
	}

	if loadedByToken.GetUserIdentifier() != "charlie" {
		t.Errorf("Expected username 'charlie', got %s", loadedByToken.GetUserIdentifier())
	}
}

// TestRemoveUser tests removing a user from the provider
func TestRemoveUser(t *testing.T) {
	provider := NewInMemoryUserProvider()
	provider.CreateUser("david", "token-def", []string{"ROLE_USER"}, true, "test-namespace")

	if provider.Count() != 1 {
		t.Errorf("Expected 1 user before removal, got %d", provider.Count())
	}

	// Remove user
	provider.RemoveUser("david")

	if provider.Count() != 0 {
		t.Errorf("Expected 0 users after removal, got %d", provider.Count())
	}

	// Verify user cannot be loaded by username
	_, err := provider.LoadUserByIdentifier("david")
	if err == nil {
		t.Error("Expected error when loading removed user by username")
	}

	// Verify user cannot be loaded by token
	_, err = provider.LoadUserByIdentifier("token-def")
	if err == nil {
		t.Error("Expected error when loading removed user by token")
	}
}

// TestGetUser tests retrieving a user by username
func TestGetUser(t *testing.T) {
	provider := NewInMemoryUserProvider()
	provider.CreateUser("eve", "token-ghi", []string{"ROLE_USER"}, true, "test-namespace")

	// Get existing user
	user, exists := provider.GetUser("eve")
	if !exists {
		t.Error("Expected user to exist")
	}

	if user.GetUserIdentifier() != "eve" {
		t.Errorf("Expected username 'eve', got %s", user.GetUserIdentifier())
	}

	// Get non-existent user
	_, exists = provider.GetUser("nonexistent")
	if exists {
		t.Error("Expected user to not exist")
	}
}

// TestUserExists tests checking if a user exists
func TestUserExists(t *testing.T) {
	provider := NewInMemoryUserProvider()
	provider.CreateUser("frank", "token-jkl", []string{"ROLE_USER"}, true, "test-namespace")

	// Check existing user
	if !provider.UserExists("frank") {
		t.Error("Expected user 'frank' to exist")
	}

	// Check non-existent user
	if provider.UserExists("nonexistent") {
		t.Error("Expected user 'nonexistent' to not exist")
	}
}

// TestCount tests counting users in the provider
func TestCount(t *testing.T) {
	provider := NewInMemoryUserProvider()

	if provider.Count() != 0 {
		t.Errorf("Expected 0 users initially, got %d", provider.Count())
	}

	// Add users
	provider.CreateUser("user1", "token1", []string{}, true, "ns1")
	if provider.Count() != 1 {
		t.Errorf("Expected 1 user, got %d", provider.Count())
	}

	provider.CreateUser("user2", "token2", []string{}, true, "ns2")
	if provider.Count() != 2 {
		t.Errorf("Expected 2 users, got %d", provider.Count())
	}

	provider.CreateUser("user3", "token3", []string{}, true, "ns3")
	if provider.Count() != 3 {
		t.Errorf("Expected 3 users, got %d", provider.Count())
	}

	// Remove a user
	provider.RemoveUser("user2")
	if provider.Count() != 2 {
		t.Errorf("Expected 2 users after removal, got %d", provider.Count())
	}
}

// TestClear tests clearing all users from the provider
func TestClear(t *testing.T) {
	provider := NewInMemoryUserProvider()

	// Add multiple users
	provider.CreateUser("user1", "token1", []string{}, true, "ns1")
	provider.CreateUser("user2", "token2", []string{}, true, "ns2")
	provider.CreateUser("user3", "token3", []string{}, true, "ns3")

	if provider.Count() != 3 {
		t.Errorf("Expected 3 users before clear, got %d", provider.Count())
	}

	// Clear all users
	provider.Clear()

	if provider.Count() != 0 {
		t.Errorf("Expected 0 users after clear, got %d", provider.Count())
	}

	// Verify users cannot be loaded
	_, err := provider.LoadUserByIdentifier("user1")
	if err == nil {
		t.Error("Expected error when loading user after clear")
	}
}

// TestCreateUserWithEmptyCredentials tests creating a user with empty credentials
func TestCreateUserWithEmptyCredentials(t *testing.T) {
	provider := NewInMemoryUserProvider()

	user := provider.CreateUser("grace", "", []string{"ROLE_USER"}, true, "test-namespace")

	if user == nil {
		t.Fatal("Expected user to be created, got nil")
	}

	// Should be able to load by username
	loadedUser, err := provider.LoadUserByIdentifier("grace")
	if err != nil {
		t.Fatalf("Expected to load user by username, got error: %v", err)
	}

	if loadedUser.GetUserIdentifier() != "grace" {
		t.Errorf("Expected username 'grace', got %s", loadedUser.GetUserIdentifier())
	}

	// Should NOT be able to load by empty credentials
	_, err = provider.LoadUserByIdentifier("")
	if err == nil {
		t.Error("Expected error when loading by empty credentials")
	}
}

// TestAddUserWithEmptyCredentials tests adding a user with empty credentials
func TestAddUserWithEmptyCredentials(t *testing.T) {
	provider := NewInMemoryUserProvider()

	user := NewInMemoryUser("henry", "", []string{"ROLE_USER"})
	provider.AddUser(user)

	// Should be able to load by username
	loadedUser, err := provider.LoadUserByIdentifier("henry")
	if err != nil {
		t.Fatalf("Expected to load user by username, got error: %v", err)
	}

	if loadedUser.GetUserIdentifier() != "henry" {
		t.Errorf("Expected username 'henry', got %s", loadedUser.GetUserIdentifier())
	}
}

// TestConcurrentAccess tests thread-safe concurrent access to the provider
func TestConcurrentAccess(t *testing.T) {
	provider := NewInMemoryUserProvider()

	var wg sync.WaitGroup
	numGoroutines := 10

	// Concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			username := "user" + string(rune('0'+id))
			token := "token" + string(rune('0'+id))
			provider.CreateUser(username, token, []string{"ROLE_USER"}, true, "test-namespace")
		}(i)
	}

	wg.Wait()

	// Verify all users were created
	if provider.Count() != numGoroutines {
		t.Errorf("Expected %d users, got %d", numGoroutines, provider.Count())
	}

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			username := "user" + string(rune('0'+id))
			_, err := provider.LoadUserByIdentifier(username)
			if err != nil {
				t.Errorf("Expected to load user %s, got error: %v", username, err)
			}
		}(i)
	}

	wg.Wait()
}
