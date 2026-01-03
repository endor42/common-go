package authenticator

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthenticationManager orchestrates the authentication process
// It manages multiple authenticators and executes them in the correct order
type AuthenticationManager struct {
	Authenticators []Authenticator
	UserProvider   UserProviderInterface
	Logger         *zap.Logger
}

// NewAuthenticationManager creates a new authentication manager
func NewAuthenticationManager(userProvider UserProviderInterface, logger *zap.Logger) *AuthenticationManager {
	return &AuthenticationManager{
		Authenticators: []Authenticator{},
		UserProvider:   userProvider,
		Logger:         logger,
	}
}

// AddAuthenticator adds an authenticator to the manager
func (am *AuthenticationManager) AddAuthenticator(auth Authenticator) {
	am.Authenticators = append(am.Authenticators, auth)
	am.Logger.Sugar().Infow("Added authenticator to authentication manager")
}

// Authenticate attempts to authenticate the request using the registered authenticators
// It tries each authenticator in order until one succeeds
// Returns true if authentication succeeded, false otherwise
func (am *AuthenticationManager) Authenticate(c *gin.Context) bool {
	am.Logger.Sugar().Infow("Starting authentication process",
		zap.String("path", c.Request.URL.Path),
		zap.String("method", c.Request.Method))

	// Try each authenticator in order
	for _, auth := range am.Authenticators {
		// Step 1: Check if this authenticator supports the request
		if !auth.Supports(c) {
			am.Logger.Sugar().Debugw("Authenticator does not support this request, trying next")
			continue
		}

		am.Logger.Sugar().Infow("Authenticator supports this request, attempting authentication")

		// Step 2: Extract credentials from the request
		credentials := auth.GetCredentials(c)
		if credentials == "" {
			am.Logger.Sugar().Warnw("Failed to extract credentials")
			auth.OnAuthenticationFailure(c)
			return false
		}

		am.Logger.Sugar().Debugw("Credentials extracted successfully")

		// Step 3: Load the user using the credentials
		user, err := auth.GetUser(credentials, am.UserProvider)
		if err != nil {
			am.Logger.Sugar().Errorw("Failed to load user",
				zap.Error(err))
			auth.OnAuthenticationFailure(c)
			return false
		}

		am.Logger.Sugar().Infow("User loaded successfully",
			zap.String("user", user.GetUserIdentifier()))

		// Step 4: Check if user account is enabled
		if !user.IsEnabled() {
			am.Logger.Sugar().Warnw("User account is disabled",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		// Step 5: Check if user account is not expired
		if !user.IsAccountNonExpired() {
			am.Logger.Sugar().Warnw("User account is expired",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		// Step 6: Check if user account is not locked
		if !user.IsAccountNonLocked() {
			am.Logger.Sugar().Warnw("User account is locked",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		// Step 7: Check if user credentials are not expired
		if !user.IsCredentialsNonExpired() {
			am.Logger.Sugar().Warnw("User credentials are expired",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		// Step 8: Validate the credentials
		if !auth.CheckCredentials(credentials, user) {
			am.Logger.Sugar().Warnw("Credential validation failed",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		am.Logger.Sugar().Infow("Credentials validated successfully",
			zap.String("user", user.GetUserIdentifier()))

		// Step 9: Erase sensitive credentials from user object
		user.EraseCredentials()

		// Step 10: Create authentication token
		token := NewAuthenticationToken(user, credentials)

		// Step 11: Call success handler
		auth.OnAuthenticationSuccess(c, token)

		am.Logger.Sugar().Infow("Authentication successful",
			zap.String("user", user.GetUserIdentifier()))

		return true
	}

	// No authenticator could handle the request
	am.Logger.Sugar().Debugw("No authenticator could handle this request")
	return false
}

// AuthenticationToken is a simple implementation of TokenInterface
type AuthenticationToken struct {
	User        UserInterface
	Credentials string
}

// NewAuthenticationToken creates a new authentication token
func NewAuthenticationToken(user UserInterface, credentials string) *AuthenticationToken {
	return &AuthenticationToken{
		User:        user,
		Credentials: credentials,
	}
}

// GetUser returns the authenticated user
func (t *AuthenticationToken) GetUser() UserInterface {
	return t.User
}

// GetCredentials returns the credentials (should be used carefully)
func (t *AuthenticationToken) GetCredentials() string {
	return t.Credentials
}
