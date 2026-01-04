package authenticator

import "go.uber.org/zap"

// DefaultUserChecker is the default implementation of UserCheckerInterface
// It performs standard account status checks before and after authentication
type DefaultUserChecker struct {
	Logger *zap.Logger
}

// NewDefaultUserChecker creates a new default user checker
func NewDefaultUserChecker(logger *zap.Logger) *DefaultUserChecker {
	return &DefaultUserChecker{
		Logger: logger,
	}
}

// CheckPreAuth checks the user account status before authentication
// This validates that the account is enabled, not expired, not locked, and credentials are not expired
func (c *DefaultUserChecker) CheckPreAuth(user UserInterface) bool {
	// Check if user account is enabled
	if !user.IsEnabled() {
		c.Logger.Sugar().Warnw("User account is disabled",
			zap.String("user", user.GetUserIdentifier()))
		return false
	}

	// Check if user account is not expired
	if !user.IsAccountNonExpired() {
		c.Logger.Sugar().Warnw("User account is expired",
			zap.String("user", user.GetUserIdentifier()))
		return false
	}

	// Check if user account is not locked
	if !user.IsAccountNonLocked() {
		c.Logger.Sugar().Warnw("User account is locked",
			zap.String("user", user.GetUserIdentifier()))
		return false
	}

	// Check if user credentials are not expired
	if !user.IsCredentialsNonExpired() {
		c.Logger.Sugar().Warnw("User credentials are expired",
			zap.String("user", user.GetUserIdentifier()))
		return false
	}

	c.Logger.Sugar().Debugw("Pre-authentication checks passed",
		zap.String("user", user.GetUserIdentifier()))
	return true
}

// CheckPostAuth checks the user account status after authentication
// This can be used for additional checks after successful credential validation
// By default, it always returns true as all checks are done in CheckPreAuth
func (c *DefaultUserChecker) CheckPostAuth(user UserInterface) bool {
	c.Logger.Sugar().Debugw("Post-authentication checks passed",
		zap.String("user", user.GetUserIdentifier()))
	return true
}
