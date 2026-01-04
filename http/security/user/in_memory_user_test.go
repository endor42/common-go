package user

import "testing"

// TestNewInMemoryUser tests the creation of a new in-memory user
func TestNewInMemoryUser(t *testing.T) {
	username := "testuser"
	credentials := "test-token-123"
	roles := []string{"ROLE_USER", "ROLE_ADMIN"}

	user := NewInMemoryUser(username, credentials, roles)

	if user == nil {
		t.Fatal("Expected user to be created, got nil")
	}

	if user.GetUserIdentifier() != username {
		t.Errorf("Expected username %s, got %s", username, user.GetUserIdentifier())
	}

	if user.GetEncodedCredentials() != credentials {
		t.Errorf("Expected credentials %s, got %s", credentials, user.GetEncodedCredentials())
	}

	if len(user.GetRoles()) != 2 {
		t.Errorf("Expected 2 roles, got %d", len(user.GetRoles()))
	}

	// Check default values
	if !user.IsEnabled() {
		t.Error("Expected user to be enabled by default")
	}

	if !user.IsAccountNonExpired() {
		t.Error("Expected account to be non-expired by default")
	}

	if !user.IsAccountNonLocked() {
		t.Error("Expected account to be non-locked by default")
	}

	if !user.IsCredentialsNonExpired() {
		t.Error("Expected credentials to be non-expired by default")
	}
}

// TestInMemoryUserGetters tests all getter methods
func TestInMemoryUserGetters(t *testing.T) {
	user := NewInMemoryUser("john", "secret123", []string{"ROLE_USER"})

	if user.GetUserIdentifier() != "john" {
		t.Errorf("Expected identifier 'john', got %s", user.GetUserIdentifier())
	}

	if user.GetEncodedCredentials() != "secret123" {
		t.Errorf("Expected credentials 'secret123', got %s", user.GetEncodedCredentials())
	}

	roles := user.GetRoles()
	if len(roles) != 1 || roles[0] != "ROLE_USER" {
		t.Errorf("Expected roles [ROLE_USER], got %v", roles)
	}
}

// TestInMemoryUserSetEnabled tests the SetEnabled method
func TestInMemoryUserSetEnabled(t *testing.T) {
	user := NewInMemoryUser("testuser", "token", []string{})

	// Initially enabled
	if !user.IsEnabled() {
		t.Error("Expected user to be enabled by default")
	}

	// Disable user
	result := user.SetEnabled(false)
	if user.IsEnabled() {
		t.Error("Expected user to be disabled after SetEnabled(false)")
	}

	// Check fluent interface
	if result != user {
		t.Error("Expected SetEnabled to return the same user instance")
	}

	// Re-enable user
	user.SetEnabled(true)
	if !user.IsEnabled() {
		t.Error("Expected user to be enabled after SetEnabled(true)")
	}
}

// TestInMemoryUserSetAccountNonExpired tests the SetAccountNonExpired method
func TestInMemoryUserSetAccountNonExpired(t *testing.T) {
	user := NewInMemoryUser("testuser", "token", []string{})

	// Initially non-expired
	if !user.IsAccountNonExpired() {
		t.Error("Expected account to be non-expired by default")
	}

	// Expire account
	result := user.SetAccountNonExpired(false)
	if user.IsAccountNonExpired() {
		t.Error("Expected account to be expired after SetAccountNonExpired(false)")
	}

	// Check fluent interface
	if result != user {
		t.Error("Expected SetAccountNonExpired to return the same user instance")
	}

	// Un-expire account
	user.SetAccountNonExpired(true)
	if !user.IsAccountNonExpired() {
		t.Error("Expected account to be non-expired after SetAccountNonExpired(true)")
	}
}

// TestInMemoryUserSetAccountNonLocked tests the SetAccountNonLocked method
func TestInMemoryUserSetAccountNonLocked(t *testing.T) {
	user := NewInMemoryUser("testuser", "token", []string{})

	// Initially non-locked
	if !user.IsAccountNonLocked() {
		t.Error("Expected account to be non-locked by default")
	}

	// Lock account
	result := user.SetAccountNonLocked(false)
	if user.IsAccountNonLocked() {
		t.Error("Expected account to be locked after SetAccountNonLocked(false)")
	}

	// Check fluent interface
	if result != user {
		t.Error("Expected SetAccountNonLocked to return the same user instance")
	}

	// Unlock account
	user.SetAccountNonLocked(true)
	if !user.IsAccountNonLocked() {
		t.Error("Expected account to be non-locked after SetAccountNonLocked(true)")
	}
}

// TestInMemoryUserSetCredentialsNonExpired tests the SetCredentialsNonExpired method
func TestInMemoryUserSetCredentialsNonExpired(t *testing.T) {
	user := NewInMemoryUser("testuser", "token", []string{})

	// Initially non-expired
	if !user.IsCredentialsNonExpired() {
		t.Error("Expected credentials to be non-expired by default")
	}

	// Expire credentials
	result := user.SetCredentialsNonExpired(false)
	if user.IsCredentialsNonExpired() {
		t.Error("Expected credentials to be expired after SetCredentialsNonExpired(false)")
	}

	// Check fluent interface
	if result != user {
		t.Error("Expected SetCredentialsNonExpired to return the same user instance")
	}

	// Un-expire credentials
	user.SetCredentialsNonExpired(true)
	if !user.IsCredentialsNonExpired() {
		t.Error("Expected credentials to be non-expired after SetCredentialsNonExpired(true)")
	}
}

// TestInMemoryUserEraseCredentials tests the EraseCredentials method
func TestInMemoryUserEraseCredentials(t *testing.T) {
	user := NewInMemoryUser("testuser", "secret-token-123", []string{})

	// Verify credentials exist
	if user.GetEncodedCredentials() != "secret-token-123" {
		t.Errorf("Expected credentials 'secret-token-123', got %s", user.GetEncodedCredentials())
	}

	// Erase credentials
	user.EraseCredentials()

	// Verify credentials are erased
	if user.GetEncodedCredentials() != "" {
		t.Errorf("Expected credentials to be empty after EraseCredentials(), got %s", user.GetEncodedCredentials())
	}
}

// TestInMemoryUserFluentInterface tests chaining setter methods
func TestInMemoryUserFluentInterface(t *testing.T) {
	user := NewInMemoryUser("testuser", "token", []string{})

	// Chain multiple setters
	result := user.
		SetEnabled(false).
		SetAccountNonExpired(false).
		SetAccountNonLocked(false).
		SetCredentialsNonExpired(false)

	// Verify all setters were applied
	if user.IsEnabled() {
		t.Error("Expected user to be disabled")
	}

	if user.IsAccountNonExpired() {
		t.Error("Expected account to be expired")
	}

	if user.IsAccountNonLocked() {
		t.Error("Expected account to be locked")
	}

	if user.IsCredentialsNonExpired() {
		t.Error("Expected credentials to be expired")
	}

	// Verify fluent interface returns the same instance
	if result != user {
		t.Error("Expected fluent interface to return the same user instance")
	}
}

// TestInMemoryUserWithEmptyRoles tests user creation with empty roles
func TestInMemoryUserWithEmptyRoles(t *testing.T) {
	user := NewInMemoryUser("testuser", "token", []string{})

	roles := user.GetRoles()
	if roles == nil {
		t.Error("Expected roles to be an empty slice, not nil")
	}

	if len(roles) != 0 {
		t.Errorf("Expected 0 roles, got %d", len(roles))
	}
}

// TestInMemoryUserWithMultipleRoles tests user creation with multiple roles
func TestInMemoryUserWithMultipleRoles(t *testing.T) {
	roles := []string{"ROLE_USER", "ROLE_ADMIN", "ROLE_MODERATOR"}
	user := NewInMemoryUser("testuser", "token", roles)

	userRoles := user.GetRoles()
	if len(userRoles) != 3 {
		t.Errorf("Expected 3 roles, got %d", len(userRoles))
	}

	// Verify all roles are present
	expectedRoles := map[string]bool{
		"ROLE_USER":      false,
		"ROLE_ADMIN":     false,
		"ROLE_MODERATOR": false,
	}

	for _, role := range userRoles {
		if _, exists := expectedRoles[role]; exists {
			expectedRoles[role] = true
		}
	}

	for role, found := range expectedRoles {
		if !found {
			t.Errorf("Expected role %s to be present", role)
		}
	}
}
