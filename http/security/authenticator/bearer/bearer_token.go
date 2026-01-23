package bearer

import (
	"strings"

	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// BearerTokenAuthenticator implements the Authenticator interface for Bearer token authentication
// with support for multi-tenancy via namespace extraction from request headers
type BearerTokenAuthenticator struct {
	Logger           *zap.Logger
	NamespaceHeader  string // Header name to extract namespace from (e.g., "X-Tenant-ID", "X-Namespace")
	DefaultNamespace string // Default namespace if header is not present
}

// NewBearerTokenAuthenticator creates a new Bearer token authenticator with default settings
// By default, it looks for namespace in "X-Tenant-ID" header and uses empty string as default
func NewBearerTokenAuthenticator(logger *zap.Logger) *BearerTokenAuthenticator {
	return &BearerTokenAuthenticator{
		Logger:           logger,
		NamespaceHeader:  "X-Tenant-ID",
		DefaultNamespace: "",
	}
}

// NewBearerTokenAuthenticatorWithNamespace creates a new Bearer token authenticator with custom namespace settings
func NewBearerTokenAuthenticatorWithNamespace(logger *zap.Logger, namespaceHeader string, defaultNamespace string) *BearerTokenAuthenticator {
	return &BearerTokenAuthenticator{
		Logger:           logger,
		NamespaceHeader:  namespaceHeader,
		DefaultNamespace: defaultNamespace,
	}
}

// AuthenticationToken is a simple implementation of TokenInterface with namespace support
type AuthenticationToken struct {
	User        user.UserInterface
	Credentials string
	Namespace   string
}

// GetUser returns the user associated with this token
func (t *AuthenticationToken) GetUser() user.UserInterface {
	return t.User
}

// GetCredentials returns the credentials associated with this token
func (t *AuthenticationToken) GetCredentials() string {
	return t.Credentials
}

// GetNamespace returns the namespace associated with this token
func (t *AuthenticationToken) GetNamespace() string {
	return t.Namespace
}

// Supports checks if the request contains a Bearer token in the Authorization header
// Expected format: "Authorization: Bearer <token>"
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

	// Check if token is not empty after removing "Bearer " prefix
	if strings.TrimSpace(token) == "" {
		b.Logger.Sugar().Debugw("Bearer token is empty")
		return false
	}

	b.Logger.Sugar().Debugw("Valid Bearer token found in Authorization header")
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
	u, err := userProvider.LoadUserByUsername(credentials)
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
// This method extracts the namespace from the request header and creates a new token with namespace
func (b *BearerTokenAuthenticator) OnAuthenticationSuccess(c *gin.Context, token user.TokenInterface) {
	// Extract namespace from request header
	namespace := b.extractNamespace(c)

	b.Logger.Sugar().Infow("Bearer token authentication successful",
		zap.String("user", token.GetUser().GetUserIdentifier()),
		zap.String("namespace", namespace))

	// Create a new token with namespace
	// We need to import the authenticator package to use NewAuthenticationTokenWithNamespace
	tokenWithNamespace := &AuthenticationToken{
		User:        token.GetUser(),
		Credentials: token.GetCredentials(),
		Namespace:   namespace,
	}

	// Store the token with namespace in the context
	c.Set("auth_token", tokenWithNamespace)

	// Store the user in the context for easy access
	c.Set("user", tokenWithNamespace.GetUser())

	// Continue to the next middleware
	c.Next()
}

// extractNamespace extracts the namespace from the request header
// Returns the namespace from the configured header, or the default namespace if not present
func (b *BearerTokenAuthenticator) extractNamespace(c *gin.Context) string {
	// Try to get namespace from header
	namespace := c.GetHeader(b.NamespaceHeader)

	// Trim whitespace
	namespace = strings.TrimSpace(namespace)

	// If empty, use default namespace
	if namespace == "" {
		namespace = b.DefaultNamespace
		b.Logger.Sugar().Debugw("Using default namespace",
			zap.String("namespace", namespace))
	} else {
		b.Logger.Sugar().Debugw("Extracted namespace from header",
			zap.String("header", b.NamespaceHeader),
			zap.String("namespace", namespace))
	}

	return namespace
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
