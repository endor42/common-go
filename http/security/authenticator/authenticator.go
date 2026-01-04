package authenticator

import (
	"github.com/gin-gonic/gin"
)

// UserProviderInterface defines the interface for user providers
// User providers are responsible for loading user data from a data source
type UserProviderInterface interface {
	// LoadUserByUsername loads a user from the data source by their username/identifier
	// Returns the user if found, or an error if the user doesn't exist or loading fails
	LoadUserByUsername(identifier string) (UserInterface, error)
}

// UserInterface defines the interface for user objects
type UserInterface interface {
	// GetUserIdentifier returns the unique identifier for the user (username, email, etc.)
	GetUserIdentifier() string

	// GetRoles returns the list of roles assigned to the user
	GetRoles() []string

	// GetEncodedCredentials returns the encoded/hashed credentials for the user
	// This is used to validate credentials during authentication
	// For example, this could return a hashed password, JWT token, or API key
	GetEncodedCredentials() string

	// IsEnabled returns true if the user is enabled, false otherwise
	// Disabled users cannot authenticate
	IsEnabled() bool

	// IsAccountNonExpired returns true if the user's account is non-expired, false otherwise
	// Expired accounts cannot authenticate
	IsAccountNonExpired() bool

	// IsAccountNonLocked returns true if the user is not locked, false otherwise
	// Locked accounts cannot authenticate
	IsAccountNonLocked() bool

	// IsCredentialsNonExpired returns true if the user's credentials are not expired, false otherwise
	// Users with expired credentials cannot authenticate
	IsCredentialsNonExpired() bool

	// EraseCredentials removes sensitive information from the user object
	// This should be called after authentication to prevent sensitive data from being logged or stored
	EraseCredentials()
}

// TokenInterface defines the interface for authentication tokens
type TokenInterface interface {
	// GetUser returns the authenticated user associated with this token
	GetUser() UserInterface

	// GetCredentials returns the credentials used for authentication
	// Use with caution as this may contain sensitive information
	GetCredentials() string
}

// UserCheckerInterface defines the interface for checking user account status
type UserCheckerInterface interface {
	// CheckPreAuth checks the user account status before credential validation
	// This is called after loading the user but before validating credentials
	// Typically checks: IsEnabled, IsAccountNonExpired, IsAccountNonLocked, IsCredentialsNonExpired
	// Returns true if the user can proceed with authentication, false otherwise
	CheckPreAuth(user UserInterface) bool

	// CheckPostAuth checks the user account status after successful credential validation
	// This is called after credentials have been validated successfully
	// Can be used for additional checks like password change requirements, MFA, etc.
	// Returns true if the user authentication should succeed, false otherwise
	CheckPostAuth(user UserInterface) bool
}

// Authenticator defines the interface that all authenticators must implement
type Authenticator interface {
	// Supports checks if this authenticator can handle the given request
	// Returns true if the authenticator should process this request, false otherwise
	Supports(c *gin.Context) bool

	// GetCredentials extracts credentials from the request
	// Returns the credentials as a string
	// This method is only called if Supports() returns true
	GetCredentials(c *gin.Context) string

	// GetUser retrieves the user based on the provided credentials using the user provider
	// Returns a UserInterface if successful, or an error if it fails
	GetUser(credentials string, userProvider UserProviderInterface) (UserInterface, error)

	// CheckCredentials validates if the provided credentials are valid for the given user
	// Returns true if credentials are valid, false otherwise
	CheckCredentials(credentials string, user UserInterface) bool

	// OnAuthenticationSuccess is called immediately after successful credential validation
	// Receives the gin context and the authentication token
	OnAuthenticationSuccess(c *gin.Context, token TokenInterface)

	// OnAuthenticationFailure is called immediately after failed credential validation
	// Receives the gin context
	OnAuthenticationFailure(c *gin.Context)
}
