package bearer

import (
	"strings"

	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// BearerTokenAuthenticator implements the Authenticator interface for Bearer token authentication
// with support for multi-tenancy via organisation stored with the user
type BearerTokenAuthenticator struct {
	Logger *zap.Logger
}

// NewBearerTokenAuthenticator creates a new Bearer token authenticator
func NewBearerTokenAuthenticator(logger *zap.Logger) *BearerTokenAuthenticator {
	return &BearerTokenAuthenticator{
		Logger: logger,
	}
}

// AuthenticationToken is a simple implementation of TokenInterface with organisation support
type AuthenticationToken struct {
	User         user.UserInterface
	Credentials  string
	Organisation string
}

// GetUser returns the user associated with this token
func (t *AuthenticationToken) GetUser() user.UserInterface {
	return t.User
}

// GetCredentials returns the credentials associated with this token
func (t *AuthenticationToken) GetCredentials() string {
	return t.Credentials
}

// GetOrganisation returns the organisation associated with this token
func (t *AuthenticationToken) GetOrganisation() string {
	return t.Organisation
}

// Supports checks if the request contains an opaque Bearer token in the Authorization header.
// JWT-shaped tokens (three dot-separated parts: header.payload.signature) are excluded so
// that the JWTAuthenticator handles them without any dependency on registration order.
// Expected format: "Authorization: Bearer <opaque-token>"
func (b *BearerTokenAuthenticator) Supports(c *gin.Context) bool {
	authHeader := c.GetHeader("Authorization")

	// Check if Authorization header exists
	if authHeader == "" {
		b.Logger.Sugar().Debugw("No Authorization header found")
		return false
	}

	// Check if it starts with "Bearer "
	if !strings.HasPrefix(authHeader, "Bearer ") {
		b.Logger.Sugar().Debugw("Authorization header does not contain Bearer token",
			zap.String("header", authHeader))
		return false
	}

	// Extract the token part
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	// Check if token is not empty after removing "Bearer " prefix
	if token == "" {
		b.Logger.Sugar().Debugw("Bearer token is empty")
		return false
	}

	// Exclude JWT-shaped tokens (three dot-separated parts).
	// JWTs are handled by JWTAuthenticator; claiming to support them here would cause
	// this authenticator to intercept them and fail via the opaque-token user provider.
	if len(strings.Split(token, ".")) == 3 {
		b.Logger.Sugar().Debugw("Bearer token looks like a JWT — deferring to JWTAuthenticator")
		return false
	}

	b.Logger.Sugar().Debugw("Valid opaque Bearer token found in Authorization header")
	return true
}

// GetCredentials extracts the Bearer token from the Authorization header
// Returns the token string without the "Bearer " prefix
func (b *BearerTokenAuthenticator) GetCredentials(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")

	// Remove "Bearer " prefix (7 characters)
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Trim any whitespace
	token = strings.TrimSpace(token)

	b.Logger.Sugar().Debugw("Extracted Bearer token",
		zap.String("token_prefix", token[:min(10, len(token))]))

	return token
}

// GetUser retrieves the user based on the Bearer token using the user provider
func (b *BearerTokenAuthenticator) GetUser(credentials string, userProvider user.UserProviderInterface) (user.UserInterface, error) {
	b.Logger.Sugar().Infow("Getting user from Bearer token",
		zap.String("token_prefix", credentials[:min(10, len(credentials))]))

	// Load user by the token (credentials)
	// The token is treated as a random string identifier
	u, err := userProvider.LoadUserByIdentifier(credentials)
	if err != nil {
		b.Logger.Sugar().Errorw("Failed to load user from Bearer token",
			zap.String("token_prefix", credentials[:min(10, len(credentials))]),
			zap.Error(err))
		return nil, err
	}

	b.Logger.Sugar().Infow("Successfully loaded user from Bearer token",
		zap.String("token_prefix", credentials[:min(10, len(credentials))]),
		zap.String("user", u.GetUserIdentifier()))

	return u, nil
}

// CheckCredentials validates if the Bearer token is valid for the given user
// The credentials parameter is the token without the "Bearer " prefix
// This authenticator treats the token as a random string and compares it directly
func (b *BearerTokenAuthenticator) CheckCredentials(credentials string, u user.UserInterface) bool {
	b.Logger.Sugar().Debugw("Checking Bearer token credentials",
		zap.String("token_prefix", credentials[:min(10, len(credentials))]),
		zap.String("user", u.GetUserIdentifier()))

	// Get the encoded credentials from the user
	encodedCredentials := u.GetEncodedCredentials()

	// Compare the provided token with the user's stored token
	if credentials == encodedCredentials {
		b.Logger.Sugar().Infow("Bearer token credentials validated successfully",
			zap.String("user", u.GetUserIdentifier()))
		return true
	}

	b.Logger.Sugar().Warnw("Bearer token credentials validation failed",
		zap.String("user", u.GetUserIdentifier()))
	return false
}

// OnAuthenticationSuccess is called when authentication succeeds
// This method retrieves the organisation from the authenticated user and creates a token with organisation
func (b *BearerTokenAuthenticator) OnAuthenticationSuccess(c *gin.Context, token user.TokenInterface) {
	// Get organisation from the authenticated user object
	// Use type assertion to check if user implements GetOrganisation()
	var organisation string
	if userWithOrganisation, ok := token.GetUser().(interface{ GetOrganisation() string }); ok {
		organisation = userWithOrganisation.GetOrganisation()
	}

	b.Logger.Sugar().Infow("Bearer token authentication successful",
		zap.String("user", token.GetUser().GetUserIdentifier()),
		zap.String("organisation", organisation))

	// Create a new token with organisation from the authenticated user
	tokenWithOrganisation := &AuthenticationToken{
		User:         token.GetUser(),
		Credentials:  token.GetCredentials(),
		Organisation: organisation,
	}

	// Store the token with organisation in the context
	c.Set("auth_token", tokenWithOrganisation)

	// Store the user in the context for easy access
	c.Set("user", tokenWithOrganisation.GetUser())

	// Continue to the next middleware
	c.Next()
}

// OnAuthenticationFailure is called when authentication fails
func (b *BearerTokenAuthenticator) OnAuthenticationFailure(c *gin.Context) {
	b.Logger.Sugar().Warnw("Bearer token authentication failed")

	// Return 401 Unauthorized
	c.JSON(401, gin.H{
		"error":   "Unauthorized",
		"message": "Invalid or expired Bearer token",
	})

	// Abort the request chain
	c.Abort()
}

// Helper function to get minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
