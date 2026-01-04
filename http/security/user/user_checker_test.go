package user

import (
	"testing"

	"go.uber.org/zap"
)

// TestNewDefaultUserChecker tests the creation of a new user checker
func TestNewDefaultUserChecker(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	if checker == nil {
		t.Fatal("Expected user checker to be created, got nil")
	}

	if checker.Logger != logger {
		t.Error("Expected logger to be set")
	}
}

// TestCheckPreAuthWithValidUser tests pre-auth check with a valid user
func TestCheckPreAuthWithValidUser(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})

	// All checks should pass for a default user
	if !checker.CheckPreAuth(user) {
		t.Error("Expected CheckPreAuth to return true for valid user")
	}
}

// TestCheckPreAuthWithDisabledUser tests pre-auth check with disabled user
func TestCheckPreAuthWithDisabledUser(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})
	user.SetEnabled(false)

	// Should fail because user is disabled
	if checker.CheckPreAuth(user) {
		t.Error("Expected CheckPreAuth to return false for disabled user")
	}
}

// TestCheckPreAuthWithExpiredAccount tests pre-auth check with expired account
func TestCheckPreAuthWithExpiredAccount(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})
	user.SetAccountNonExpired(false)

	// Should fail because account is expired
	if checker.CheckPreAuth(user) {
		t.Error("Expected CheckPreAuth to return false for expired account")
	}
}

// TestCheckPreAuthWithLockedAccount tests pre-auth check with locked account
func TestCheckPreAuthWithLockedAccount(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})
	user.SetAccountNonLocked(false)

	// Should fail because account is locked
	if checker.CheckPreAuth(user) {
		t.Error("Expected CheckPreAuth to return false for locked account")
	}
}

// TestCheckPreAuthWithExpiredCredentials tests pre-auth check with expired credentials
func TestCheckPreAuthWithExpiredCredentials(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})
	user.SetCredentialsNonExpired(false)

	// Should fail because credentials are expired
	if checker.CheckPreAuth(user) {
		t.Error("Expected CheckPreAuth to return false for expired credentials")
	}
}

// TestCheckPreAuthWithMultipleIssues tests pre-auth check with multiple issues
func TestCheckPreAuthWithMultipleIssues(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})
	user.SetEnabled(false)
	user.SetAccountNonExpired(false)
	user.SetAccountNonLocked(false)
	user.SetCredentialsNonExpired(false)

	// Should fail because of multiple issues
	if checker.CheckPreAuth(user) {
		t.Error("Expected CheckPreAuth to return false for user with multiple issues")
	}
}

// TestCheckPostAuthWithValidUser tests post-auth check with a valid user
func TestCheckPostAuthWithValidUser(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})

	// Post-auth should always pass by default
	if !checker.CheckPostAuth(user) {
		t.Error("Expected CheckPostAuth to return true for valid user")
	}
}

// TestCheckPostAuthWithDisabledUser tests post-auth check with disabled user
func TestCheckPostAuthWithDisabledUser(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	user := NewInMemoryUser("testuser", "token", []string{"ROLE_USER"})
	user.SetEnabled(false)

	// Post-auth should still pass (checks are done in pre-auth)
	if !checker.CheckPostAuth(user) {
		t.Error("Expected CheckPostAuth to return true (default implementation)")
	}
}

// TestCheckPreAuthSequence tests the typical authentication sequence
func TestCheckPreAuthSequence(t *testing.T) {
	logger := zap.NewNop()
	checker := NewDefaultUserChecker(logger)

	// Create a valid user
	user := NewInMemoryUser("alice", "token-123", []string{"ROLE_USER", "ROLE_ADMIN"})

	// Pre-auth should pass
	if !checker.CheckPreAuth(user) {
		t.Error("Expected CheckPreAuth to pass for valid user")
	}

	// Simulate successful credential validation (would happen here)

	// Post-auth should pass
	if !checker.CheckPostAuth(user) {
		t.Error("Expected CheckPostAuth to pass for valid user")
	}
}

