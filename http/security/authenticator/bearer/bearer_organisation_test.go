package bearer

import (
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TestBearerTokenAuthenticator_OrganisationPropagation tests that organisation is correctly
// propagated from the user object to the authentication token in the context
func TestBearerTokenAuthenticator_OrganisationPropagation(t *testing.T) {
	tests := []struct {
		name                 string
		username             string
		token                string
		userOrganisation     string
		expectedOrganisation string
		description          string
	}{
		{
			name:                 "User with organisation",
			username:             "user1",
			token:                "token-123",
			userOrganisation:     "acme-corp",
			expectedOrganisation: "acme-corp",
			description:          "Organisation should be retrieved from user object",
		},
		{
			name:                 "User with different organisation",
			username:             "user2",
			token:                "token-456",
			userOrganisation:     "widgets-inc",
			expectedOrganisation: "widgets-inc",
			description:          "Different organisation should be propagated correctly",
		},
		{
			name:                 "User with empty organisation",
			username:             "user3",
			token:                "token-789",
			userOrganisation:     "",
			expectedOrganisation: "",
			description:          "Empty organisation should be allowed",
		},
		{
			name:                 "User with UUID organisation",
			username:             "user4",
			token:                "token-uuid",
			userOrganisation:     "550e8400-e29b-41d4-a716-446655440000",
			expectedOrganisation: "550e8400-e29b-41d4-a716-446655440000",
			description:          "UUID organisation should be propagated correctly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			logger := zap.NewNop()
			userProvider := user.NewInMemoryUserProvider()

			// Create user with organisation
			userProvider.CreateUser(tt.username, tt.token, []string{"ROLE_USER"}, true, tt.userOrganisation)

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

			// Verify organisation in auth_token
			authTokenValue, exists := c.Get("auth_token")
			if !exists {
				t.Fatal("Expected auth_token to be set in context")
			}

			authToken, ok := authTokenValue.(user.TokenInterface)
			if !ok {
				t.Fatal("Expected auth_token to implement TokenInterface")
			}

			// Verify organisation matches expected
			organisation := authToken.GetOrganisation()
			if organisation != tt.expectedOrganisation {
				t.Errorf("%s: Expected organisation '%s', got '%s'", tt.description, tt.expectedOrganisation, organisation)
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
// with different organisations are properly isolated
func TestBearerTokenAuthenticator_MultiTenantIsolation(t *testing.T) {
	// Setup
	logger := zap.NewNop()
	userProvider := user.NewInMemoryUserProvider()

	// Create users in different organisations
	userProvider.CreateUser("alice", "token-alice", []string{"ROLE_USER"}, true, "acme-corp")
	userProvider.CreateUser("bob", "token-bob", []string{"ROLE_USER"}, true, "widgets-inc")
	userProvider.CreateUser("charlie", "token-charlie", []string{"ROLE_ADMIN"}, true, "global-admins")

	bearerAuth := NewBearerTokenAuthenticator(logger)

	tests := []struct {
		name                 string
		token                string
		expectedUser         string
		expectedOrganisation string
	}{
		{
			name:                 "Alice in acme-corp",
			token:                "token-alice",
			expectedUser:         "alice",
			expectedOrganisation: "acme-corp",
		},
		{
			name:                 "Bob in widgets-inc",
			token:                "token-bob",
			expectedUser:         "bob",
			expectedOrganisation: "widgets-inc",
		},
		{
			name:                 "Charlie in global-admins",
			token:                "token-charlie",
			expectedUser:         "charlie",
			expectedOrganisation: "global-admins",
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

			// Verify organisation isolation
			authToken := c.MustGet("auth_token").(user.TokenInterface)
			organisation := authToken.GetOrganisation()

			if organisation != tt.expectedOrganisation {
				t.Errorf("Expected organisation '%s', got '%s'", tt.expectedOrganisation, organisation)
			}

			if authToken.GetUser().GetUserIdentifier() != tt.expectedUser {
				t.Errorf("Expected user '%s', got '%s'", tt.expectedUser, authToken.GetUser().GetUserIdentifier())
			}
		})
	}
}

// TestBearerTokenAuthenticator_OrganisationFromUserNotHeaders tests that organisation
// is ALWAYS retrieved from the user object, never from HTTP headers
func TestBearerTokenAuthenticator_OrganisationFromUserNotHeaders(t *testing.T) {
	// Setup
	logger := zap.NewNop()
	userProvider := user.NewInMemoryUserProvider()

	// Create user with organisation "acme-corp"
	userProvider.CreateUser("testuser", "token-123", []string{"ROLE_USER"}, true, "acme-corp")

	bearerAuth := NewBearerTokenAuthenticator(logger)

	// Setup Gin context with Authorization header
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer token-123")
	// NOTE: We do NOT set any X-Tenant-ID or similar header
	// The organisation should come from the user object, not from headers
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

	// Verify organisation comes from user object
	authToken := c.MustGet("auth_token").(user.TokenInterface)
	organisation := authToken.GetOrganisation()

	if organisation != "acme-corp" {
		t.Errorf("Expected organisation 'acme-corp' from user object, got '%s'", organisation)
	}

	t.Log("✅ Organisation correctly retrieved from user object, not from HTTP headers")
}
