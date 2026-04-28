package authenticator

import (
	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthenticationManager orchestrates the authentication process
// It manages multiple authenticators and executes them in the correct order
type AuthenticationManager struct {
	Authenticators []Authenticator
	UserProvider   user.UserProviderInterface
	UserChecker    user.UserCheckerInterface
	Logger         *zap.Logger
}

// NewAuthenticationManager creates a new authentication manager
func NewAuthenticationManager(userProvider user.UserProviderInterface, logger *zap.Logger) *AuthenticationManager {
	return &AuthenticationManager{
		Authenticators: []Authenticator{},
		UserProvider:   userProvider,
		UserChecker:    user.NewDefaultUserChecker(logger), // Use default user checker
		Logger:         logger,
	}
}

// AddAuthenticator adds an authenticator to the manager
func (am *AuthenticationManager) AddAuthenticator(auth Authenticator) {
	am.Authenticators = append(am.Authenticators, auth)
	am.Logger.Sugar().Infow("Added authenticator to authentication manager")
}

// SetUserChecker sets a custom user checker for the authentication manager
func (am *AuthenticationManager) SetUserChecker(userChecker user.UserCheckerInterface) {
	am.UserChecker = userChecker
	am.Logger.Sugar().Infow("Set custom user checker for authentication manager")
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
			// Warn, not Error: a rejected credential is an expected outcome
			// (expired/revoked token, bad signature, unknown key…) — not a
			// programming fault. Logging at ERROR would attach a stack trace in
			// development mode and produce misleading "panic-like" output.
			am.Logger.Sugar().Warnw("Failed to load user",
				zap.Error(err))
			auth.OnAuthenticationFailure(c)
			return false
		}

		am.Logger.Sugar().Infow("User loaded successfully",
			zap.String("user", user.GetUserIdentifier()))

		// Step 4: Pre-authentication checks (enabled, not expired, not locked, credentials not expired)
		if !am.UserChecker.CheckPreAuth(user) {
			am.Logger.Sugar().Warnw("Pre-authentication checks failed",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		// Step 5: Validate the credentials
		if !auth.CheckCredentials(credentials, user) {
			am.Logger.Sugar().Warnw("Credential validation failed",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		am.Logger.Sugar().Infow("Credentials validated successfully",
			zap.String("user", user.GetUserIdentifier()))

		// Step 6: Post-authentication checks (additional checks after credential validation)
		if !am.UserChecker.CheckPostAuth(user) {
			am.Logger.Sugar().Warnw("Post-authentication checks failed",
				zap.String("user", user.GetUserIdentifier()))
			auth.OnAuthenticationFailure(c)
			return false
		}

		// Step 7: Create authentication token
		// Note: We don't call user.EraseCredentials() here because:
		// 1. The user object may be stored by reference in the user provider
		// 2. Modifying it would affect subsequent authentication attempts
		// 3. The credentials are stored separately in the token
		// 4. The user object is only stored in the request context temporarily
		token := NewAuthenticationToken(user, credentials)

		// Step 8: Call success handler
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
	User         user.UserInterface
	Credentials  string
	Organisation string
}

// NewAuthenticationToken creates a new authentication token
func NewAuthenticationToken(u user.UserInterface, credentials string) *AuthenticationToken {
	return &AuthenticationToken{
		User:         u,
		Credentials:  credentials,
		Organisation: "", // Default to empty organisation
	}
}

// NewAuthenticationTokenWithOrganisation creates a new authentication token with organisation
func NewAuthenticationTokenWithOrganisation(u user.UserInterface, credentials string, organisation string) *AuthenticationToken {
	return &AuthenticationToken{
		User:         u,
		Credentials:  credentials,
		Organisation: organisation,
	}
}

// GetUser returns the authenticated user
func (t *AuthenticationToken) GetUser() user.UserInterface {
	return t.User
}

// GetCredentials returns the credentials (should be used carefully)
func (t *AuthenticationToken) GetCredentials() string {
	return t.Credentials
}

// GetOrganisation returns the organisation context for this token
func (t *AuthenticationToken) GetOrganisation() string {
	return t.Organisation
}
