package authenticator

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TestAuthenticationManagerMultipleRequestsSameUser tests that the same user can authenticate multiple times
// This verifies that the authentication manager doesn't modify the user object in a way that breaks subsequent authentications
func TestAuthenticationManagerMultipleRequestsSameUser(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("alice", "token-123", []string{"ROLE_USER"}, true, "test-namespace")

	authManager := NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(NewMockBearerAuthenticator(logger))

	// Create a test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if !authManager.Authenticate(c) {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	})
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	// Test 1: First authentication
	req1, _ := http.NewRequest("GET", "/test", nil)
	req1.Header.Set("Authorization", "Bearer token-123")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("First request: Expected status 200, got %d", w1.Code)
	}

	// Test 2: Second authentication with same user
	req2, _ := http.NewRequest("GET", "/test", nil)
	req2.Header.Set("Authorization", "Bearer token-123")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != 200 {
		t.Errorf("Second request: Expected status 200, got %d. This indicates the user object was modified during first authentication", w2.Code)
	}

	// Test 3: Third authentication with same user
	req3, _ := http.NewRequest("GET", "/test", nil)
	req3.Header.Set("Authorization", "Bearer token-123")
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)

	if w3.Code != 200 {
		t.Errorf("Third request: Expected status 200, got %d", w3.Code)
	}
}

// TestAuthenticationManagerMultipleUsers tests that different users can authenticate
func TestAuthenticationManagerMultipleUsers(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("alice", "token-alice", []string{"ROLE_USER"}, true, "test-namespace")
	userProvider.CreateUser("bob", "token-bob", []string{"ROLE_ADMIN"}, true, "test-namespace")
	userProvider.CreateUser("charlie", "token-charlie", []string{"ROLE_MODERATOR"}, true, "test-namespace")

	authManager := NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(NewMockBearerAuthenticator(logger))

	// Create a test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if !authManager.Authenticate(c) {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	})
	router.GET("/test", func(c *gin.Context) {
		userObj, _ := c.Get("user")
		u := userObj.(user.UserInterface)
		c.JSON(200, gin.H{"user": u.GetUserIdentifier()})
	})

	// Test Alice
	reqAlice, _ := http.NewRequest("GET", "/test", nil)
	reqAlice.Header.Set("Authorization", "Bearer token-alice")
	wAlice := httptest.NewRecorder()
	router.ServeHTTP(wAlice, reqAlice)

	if wAlice.Code != 200 {
		t.Errorf("Alice request: Expected status 200, got %d", wAlice.Code)
	}

	// Test Bob
	reqBob, _ := http.NewRequest("GET", "/test", nil)
	reqBob.Header.Set("Authorization", "Bearer token-bob")
	wBob := httptest.NewRecorder()
	router.ServeHTTP(wBob, reqBob)

	if wBob.Code != 200 {
		t.Errorf("Bob request: Expected status 200, got %d", wBob.Code)
	}

	// Test Charlie
	reqCharlie, _ := http.NewRequest("GET", "/test", nil)
	reqCharlie.Header.Set("Authorization", "Bearer token-charlie")
	wCharlie := httptest.NewRecorder()
	router.ServeHTTP(wCharlie, reqCharlie)

	if wCharlie.Code != 200 {
		t.Errorf("Charlie request: Expected status 200, got %d", wCharlie.Code)
	}

	// Test Alice again to ensure her credentials still work
	reqAlice2, _ := http.NewRequest("GET", "/test", nil)
	reqAlice2.Header.Set("Authorization", "Bearer token-alice")
	wAlice2 := httptest.NewRecorder()
	router.ServeHTTP(wAlice2, reqAlice2)

	if wAlice2.Code != 200 {
		t.Errorf("Alice second request: Expected status 200, got %d", wAlice2.Code)
	}
}

// TestAuthenticationManagerWithUnauthenticatedRequestsInBetween tests that unauthenticated requests don't affect subsequent authentications
func TestAuthenticationManagerWithUnauthenticatedRequestsInBetween(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("alice", "token-alice", []string{"ROLE_USER"}, true, "test-namespace")
	userProvider.CreateUser("bob", "token-bob", []string{"ROLE_ADMIN"}, true, "test-namespace")

	authManager := NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(NewMockBearerAuthenticator(logger))

	// Create a test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if !authManager.Authenticate(c) {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	})
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	// Test 1: Alice authenticates successfully
	req1, _ := http.NewRequest("GET", "/test", nil)
	req1.Header.Set("Authorization", "Bearer token-alice")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != 200 {
		t.Errorf("Alice first request: Expected status 200, got %d", w1.Code)
	}

	// Test 2: Unauthenticated request (no token)
	req2, _ := http.NewRequest("GET", "/test", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != 401 {
		t.Errorf("Unauthenticated request: Expected status 401, got %d", w2.Code)
	}

	// Test 3: Alice authenticates again (should still work)
	req3, _ := http.NewRequest("GET", "/test", nil)
	req3.Header.Set("Authorization", "Bearer token-alice")
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)

	if w3.Code != 200 {
		t.Errorf("Alice second request: Expected status 200, got %d", w3.Code)
	}

	// Test 4: Invalid token
	req4, _ := http.NewRequest("GET", "/test", nil)
	req4.Header.Set("Authorization", "Bearer invalid-token")
	w4 := httptest.NewRecorder()
	router.ServeHTTP(w4, req4)

	if w4.Code != 401 {
		t.Errorf("Invalid token request: Expected status 401, got %d", w4.Code)
	}

	// Test 5: Bob authenticates successfully
	req5, _ := http.NewRequest("GET", "/test", nil)
	req5.Header.Set("Authorization", "Bearer token-bob")
	w5 := httptest.NewRecorder()
	router.ServeHTTP(w5, req5)

	if w5.Code != 200 {
		t.Errorf("Bob request: Expected status 200, got %d", w5.Code)
	}

	// Test 6: Alice authenticates again (should still work after Bob's request)
	req6, _ := http.NewRequest("GET", "/test", nil)
	req6.Header.Set("Authorization", "Bearer token-alice")
	w6 := httptest.NewRecorder()
	router.ServeHTTP(w6, req6)

	if w6.Code != 200 {
		t.Errorf("Alice third request: Expected status 200, got %d", w6.Code)
	}
}

// TestAuthenticationManagerStateless tests that the authenticator is stateless
func TestAuthenticationManagerStateless(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("user1", "token-1", []string{"ROLE_USER"}, true, "test-namespace")

	authManager := NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(NewMockBearerAuthenticator(logger))

	// Create a test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if !authManager.Authenticate(c) {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	})
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	// Perform 10 requests with the same user to ensure statelessness
	for i := 0; i < 10; i++ {
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer token-1")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != 200 {
			t.Errorf("Request %d: Expected status 200, got %d. Authenticator is not stateless", i+1, w.Code)
		}
	}
}

// MockBearerAuthenticator is a simple mock authenticator for testing
type MockBearerAuthenticator struct {
	Logger *zap.Logger
}

func NewMockBearerAuthenticator(logger *zap.Logger) *MockBearerAuthenticator {
	return &MockBearerAuthenticator{Logger: logger}
}

func (m *MockBearerAuthenticator) Supports(c *gin.Context) bool {
	authHeader := c.GetHeader("Authorization")
	return authHeader != "" && len(authHeader) > 7 && authHeader[:7] == "Bearer "
}

func (m *MockBearerAuthenticator) GetCredentials(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if len(authHeader) > 7 {
		return authHeader[7:]
	}
	return ""
}

func (m *MockBearerAuthenticator) GetUser(credentials string, userProvider user.UserProviderInterface) (user.UserInterface, error) {
	return userProvider.LoadUserByIdentifier(credentials)
}

func (m *MockBearerAuthenticator) CheckCredentials(credentials string, u user.UserInterface) bool {
	return credentials == u.GetEncodedCredentials()
}

func (m *MockBearerAuthenticator) OnAuthenticationSuccess(c *gin.Context, token user.TokenInterface) {
	c.Set("auth_token", token)
	c.Set("user", token.GetUser())
	c.Next()
}

func (m *MockBearerAuthenticator) OnAuthenticationFailure(c *gin.Context) {
	c.JSON(401, gin.H{"error": "Unauthorized"})
	c.Abort()
}

// TestAuthenticationToken tests the AuthenticationToken implementation
func TestAuthenticationToken(t *testing.T) {
	mockUser := &user.InMemoryUser{
		Username:              "testuser",
		EncodedCredentials:    "encoded",
		Roles:                 []string{"ROLE_USER"},
		Enabled:               true,
		AccountNonExpired:     true,
		AccountNonLocked:      true,
		CredentialsNonExpired: true,
	}

	// Test without namespace
	token := NewAuthenticationToken(mockUser, "credentials")
	if token.GetUser() != mockUser {
		t.Error("Expected user to match")
	}
	if token.GetCredentials() != "credentials" {
		t.Error("Expected credentials to match")
	}
	if token.GetOrganisation() != "" {
		t.Errorf("Expected empty organisation, got %s", token.GetOrganisation())
	}

	// Test with organisation
	tokenWithOrg := NewAuthenticationTokenWithOrganisation(mockUser, "credentials", "org-123")
	if tokenWithOrg.GetUser() != mockUser {
		t.Error("Expected user to match")
	}
	if tokenWithOrg.GetCredentials() != "credentials" {
		t.Error("Expected credentials to match")
	}
	if tokenWithOrg.GetOrganisation() != "org-123" {
		t.Errorf("Expected organisation 'org-123', got %s", tokenWithOrg.GetOrganisation())
	}
}
