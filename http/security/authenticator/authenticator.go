package authenticator

import (
	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
)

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
	GetUser(credentials string, userProvider user.UserProviderInterface) (user.UserInterface, error)

	// CheckCredentials validates if the provided credentials are valid for the given user
	// Returns true if credentials are valid, false otherwise
	CheckCredentials(credentials string, user user.UserInterface) bool

	// OnAuthenticationSuccess is called immediately after successful credential validation
	// Receives the gin context and the authentication token
	OnAuthenticationSuccess(c *gin.Context, token user.TokenInterface)

	// OnAuthenticationFailure is called immediately after failed credential validation
	// Receives the gin context
	OnAuthenticationFailure(c *gin.Context)
}
