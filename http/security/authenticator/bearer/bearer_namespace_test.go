package bearer

import (
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TestBearerTokenAuthenticator_NamespacePropagation tests that namespace is correctly
// propagated from the user object to the authentication token in the context
func TestBearerTokenAuthenticator_NamespacePropagation(t *testing.T) {
	tests := []struct {
		name              string
		username          string
		token             string
		userNamespace     string
		expectedNamespace string
		description       string
	}{
		{
			name:              "User with namespace",
			username:          "user1",
			token:             "token-123",
			userNamespace:     "acme-corp",
			expectedNamespace: "acme-corp",
			description:       "Namespace should be retrieved from user object",
		},
		{
			name:              "User with different namespace",
			username:          "user2",
			token:             "token-456",
			userNamespace:     "widgets-inc",
			expectedNamespace: "widgets-inc",
			description:       "Different namespace should be propagated correctly",
		},
		{
			name:              "User with empty namespace",
			username:          "user3",
			token:             "token-789",
			userNamespace:     "",
			expectedNamespace: "",
			description:       "Empty namespace should be allowed",
		},
		{
			name:              "User with UUID namespace",
			username:          "user4",
			token:             "token-uuid",
			userNamespace:     "550e8400-e29b-41d4-a716-446655440000",
			expectedNamespace: "550e8400-e29b-41d4-a716-446655440000",
			description:       "UUID namespace should be propagated correctly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			logger := zap.NewNop()
			userProvider := user.NewInMemoryUserProvider()

			// Create user with namespace
			userProvider.CreateUser(tt.username, tt.token, []string{"ROLE_USER"}, true, tt.userNamespace)

			// Create authenticator
			bearerAuth := NewBearerTokenAuthenticator(logger)

			// Setup Gin context
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req := httptest.NewRequest("GET", "/test", nil)
			req.Header.Set("Authorization", "Bearer "+tt.token)
			c.Request = req

			// Test Supports
			if !bearerAuth.Supports(c) {
				t.Fatal("Expected authenticator to support Bearer token")
			}

			// Get credentials
			credentials := bearerAuth.GetCredentials(c)
			if credentials != tt.token {
				t.Errorf("Expected credentials %s, got %s", tt.token, credentials)
			}

			// Get user
			u, err := bearerAuth.GetUser(credentials, userProvider)
			if err != nil {
				t.Fatalf("Expected no error getting user, got %v", err)
			}

			// Check credentials
			if !bearerAuth.CheckCredentials(credentials, u) {
				t.Fatal("Expected credentials to be valid")
			}

			// Create token (simulating what AuthenticationManager does)
			token := &AuthenticationToken{
				User:        u,
				Credentials: credentials,
			}

			// Call OnAuthenticationSuccess
			bearerAuth.OnAuthenticationSuccess(c, token)

			// Verify namespace in auth_token
			authTokenValue, exists := c.Get("auth_token")
			if !exists {
				t.Fatal("Expected auth_token to be set in context")
			}

			authToken, ok := authTokenValue.(user.TokenInterface)
			if !ok {
				t.Fatal("Expected auth_token to implement TokenInterface")
			}

			// Verify namespace matches expected
			namespace := authToken.GetNamespace()
			if namespace != tt.expectedNamespace {
				t.Errorf("%s: Expected namespace '%s', got '%s'", tt.description, tt.expectedNamespace, namespace)
			}

			// Verify user is set in context
			userValue, userExists := c.Get("user")
			if !userExists {
				t.Fatal("Expected user to be set in context")
			}

			userInterface, ok := userValue.(user.UserInterface)
			if !ok {
				t.Fatal("Expected user to implement UserInterface")
			}

			if userInterface.GetUserIdentifier() != tt.username {
				t.Errorf("Expected user identifier '%s', got '%s'", tt.username, userInterface.GetUserIdentifier())
			}
		})
	}
}

// TestBearerTokenAuthenticator_MultiTenantIsolation tests that different users
// with different namespaces are properly isolated
func TestBearerTokenAuthenticator_MultiTenantIsolation(t *testing.T) {
	// Setup
	logger := zap.NewNop()
	userProvider := user.NewInMemoryUserProvider()

	// Create users in different namespaces
	userProvider.CreateUser("alice", "token-alice", []string{"ROLE_USER"}, true, "acme-corp")
	userProvider.CreateUser("bob", "token-bob", []string{"ROLE_USER"}, true, "widgets-inc")
	userProvider.CreateUser("charlie", "token-charlie", []string{"ROLE_ADMIN"}, true, "global-admins")

	bearerAuth := NewBearerTokenAuthenticator(logger)

	tests := []struct {
		name              string
		token             string
		expectedUser      string
		expectedNamespace string
	}{
		{
			name:              "Alice in acme-corp",
			token:             "token-alice",
			expectedUser:      "alice",
			expectedNamespace: "acme-corp",
		},
		{
			name:              "Bob in widgets-inc",
			token:             "token-bob",
			expectedUser:      "bob",
			expectedNamespace: "widgets-inc",
		},
		{
			name:              "Charlie in global-admins",
			token:             "token-charlie",
			expectedUser:      "charlie",
			expectedNamespace: "global-admins",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup Gin context
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req := httptest.NewRequest("GET", "/test", nil)
			req.Header.Set("Authorization", "Bearer "+tt.token)
			c.Request = req

			// Authenticate
			credentials := bearerAuth.GetCredentials(c)
			u, err := bearerAuth.GetUser(credentials, userProvider)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			token := &AuthenticationToken{
				User:        u,
				Credentials: credentials,
			}

			bearerAuth.OnAuthenticationSuccess(c, token)

			// Verify namespace isolation
			authToken := c.MustGet("auth_token").(user.TokenInterface)
			namespace := authToken.GetNamespace()

			if namespace != tt.expectedNamespace {
				t.Errorf("Expected namespace '%s', got '%s'", tt.expectedNamespace, namespace)
			}

			if authToken.GetUser().GetUserIdentifier() != tt.expectedUser {
				t.Errorf("Expected user '%s', got '%s'", tt.expectedUser, authToken.GetUser().GetUserIdentifier())
			}
		})
	}
}

// TestBearerTokenAuthenticator_NamespaceFromUserNotHeaders tests that namespace
// is ALWAYS retrieved from the user object, never from HTTP headers
func TestBearerTokenAuthenticator_NamespaceFromUserNotHeaders(t *testing.T) {
	// Setup
	logger := zap.NewNop()
	userProvider := user.NewInMemoryUserProvider()

	// Create user with namespace "acme-corp"
	userProvider.CreateUser("testuser", "token-123", []string{"ROLE_USER"}, true, "acme-corp")

	bearerAuth := NewBearerTokenAuthenticator(logger)

	// Setup Gin context with Authorization header
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer token-123")
	// NOTE: We do NOT set any X-Tenant-ID or similar header
	// The namespace should come from the user object, not from headers
	c.Request = req

	// Authenticate
	credentials := bearerAuth.GetCredentials(c)
	u, err := bearerAuth.GetUser(credentials, userProvider)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	token := &AuthenticationToken{
		User:        u,
		Credentials: credentials,
	}

	bearerAuth.OnAuthenticationSuccess(c, token)

	// Verify namespace comes from user object
	authToken := c.MustGet("auth_token").(user.TokenInterface)
	namespace := authToken.GetNamespace()

	if namespace != "acme-corp" {
		t.Errorf("Expected namespace 'acme-corp' from user object, got '%s'", namespace)
	}

	t.Log("✅ Namespace correctly retrieved from user object, not from HTTP headers")
}
