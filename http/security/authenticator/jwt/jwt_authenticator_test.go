package jwt_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"

	authjwt "github.com/endor42/common-go/http/security/authenticator/jwt"
)

// Package-level RSA key pair generated once in TestMain.
var (
	testPrivateKey *rsa.PrivateKey
	testPublicKey  *rsa.PublicKey
	testKID        = "test-kid-001"
)

func TestMain(m *testing.M) {
	var err error
	testPrivateKey, err = rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic("failed to generate RSA key pair: " + err.Error())
	}
	testPublicKey = &testPrivateKey.PublicKey
	m.Run()
}

// testKeyFunc returns the package-level public key for any kid value.
func testKeyFunc(kid string) (interface{}, error) {
	return testPublicKey, nil
}

// mockDenylist is a simple in-memory DenylistChecker for testing.
type mockDenylist struct {
	revoked map[string]bool
}

func (d *mockDenylist) IsRevoked(_ context.Context, jti string) (bool, error) {
	return d.revoked[jti], nil
}

// signToken creates a signed RS256 JWT with the given claims.
func signToken(t *testing.T, claims jwtlib.Claims) string {
	t.Helper()
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodRS256, claims)
	token.Header["kid"] = testKID
	signed, err := token.SignedString(testPrivateKey)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}
	return signed
}

// newAuthenticator creates a JWTAuthenticator wired with the test key and optional denylist.
func newAuthenticator(denylist authjwt.DenylistChecker) *authjwt.JWTAuthenticator {
	logger, _ := zap.NewDevelopment()
	return authjwt.NewJWTAuthenticator(testKeyFunc, denylist, logger)
}

// ginContext builds a minimal *gin.Context with the given Authorization header value.
func ginContext(authHeader string) *gin.Context {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	if authHeader != "" {
		c.Request.Header.Set("Authorization", authHeader)
	}
	return c
}

// ---------------------------------------------------------------------------
// Supports tests
// ---------------------------------------------------------------------------

func TestSupports_BearerJWT(t *testing.T) {
	a := newAuthenticator(nil)
	c := ginContext("Bearer header.payload.signature")
	assert.True(t, a.Supports(c))
}

func TestSupports_NotJWT(t *testing.T) {
	a := newAuthenticator(nil)
	// Opaque bearer token with no dots — should not be treated as JWT.
	c := ginContext("Bearer opaquetoken123")
	assert.False(t, a.Supports(c))
}

// ---------------------------------------------------------------------------
// GetUser tests
// ---------------------------------------------------------------------------

func TestGetUser_ValidRS256(t *testing.T) {
	a := newAuthenticator(nil)
	claims := authjwt.IAMClaims{
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   "user-sub-001",
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwtlib.NewNumericDate(time.Now()),
			ID:        "jti-001",
		},
		OrganisationID: "org-abc",
		Roles:          []string{"member"},
	}
	tokenStr := signToken(t, &claims)
	u, err := a.GetUser(tokenStr, nil)
	assert.NoError(t, err)
	assert.NotNil(t, u)
	assert.Equal(t, "user-sub-001", u.GetUserIdentifier())

	jwtUser, ok := u.(*authjwt.JWTUser)
	assert.True(t, ok)
	assert.Equal(t, "org-abc", jwtUser.GetOrganisationID())
}

func TestGetUser_AlgNone(t *testing.T) {
	a := newAuthenticator(nil)
	// Craft an alg:none token — golang-jwt requires UnsafeAllowNoneSignatureType as the key.
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodNone, jwtlib.RegisteredClaims{
		Subject:   "attacker",
		ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(15 * time.Minute)),
	})
	tokenStr, err := token.SignedString(jwtlib.UnsafeAllowNoneSignatureType)
	assert.NoError(t, err)

	_, getErr := a.GetUser(tokenStr, nil)
	assert.Error(t, getErr)
}

func TestGetUser_AlgHS256(t *testing.T) {
	a := newAuthenticator(nil)
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.RegisteredClaims{
		Subject:   "attacker",
		ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(15 * time.Minute)),
	})
	tokenStr, err := token.SignedString([]byte("secret"))
	assert.NoError(t, err)

	_, getErr := a.GetUser(tokenStr, nil)
	assert.Error(t, getErr)
}

func TestGetUser_Expired(t *testing.T) {
	a := newAuthenticator(nil)
	claims := authjwt.IAMClaims{
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   "user-expired",
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(-60 * time.Second)), // expired 60s ago
			IssuedAt:  jwtlib.NewNumericDate(time.Now().Add(-75 * time.Second)),
			ID:        "jti-expired",
		},
	}
	tokenStr := signToken(t, &claims)
	_, err := a.GetUser(tokenStr, nil)
	assert.Error(t, err, "expired token (outside 30s leeway) must be rejected")
}

func TestGetUser_ClockSkewAccepted(t *testing.T) {
	a := newAuthenticator(nil)
	claims := authjwt.IAMClaims{
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   "user-skew",
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(-20 * time.Second)), // expired 20s ago — within 30s leeway
			IssuedAt:  jwtlib.NewNumericDate(time.Now().Add(-35 * time.Second)),
			ID:        "jti-skew",
		},
	}
	tokenStr := signToken(t, &claims)
	u, err := a.GetUser(tokenStr, nil)
	assert.NoError(t, err, "token expired 20s ago must be accepted within 30s leeway")
	assert.NotNil(t, u)
}

func TestGetUser_DenylistRevoked(t *testing.T) {
	denylist := &mockDenylist{revoked: map[string]bool{"jti-revoked": true}}
	a := newAuthenticator(denylist)
	claims := authjwt.IAMClaims{
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   "user-revoked",
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwtlib.NewNumericDate(time.Now()),
			ID:        "jti-revoked",
		},
	}
	tokenStr := signToken(t, &claims)
	_, err := a.GetUser(tokenStr, nil)
	assert.ErrorIs(t, err, authjwt.ErrTokenRevoked)
}

// ---------------------------------------------------------------------------
// CheckCredentials test
// ---------------------------------------------------------------------------

func TestCheckCredentials_AlwaysTrue(t *testing.T) {
	a := newAuthenticator(nil)
	assert.True(t, a.CheckCredentials("any-token", nil))
}
