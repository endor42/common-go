package jwt

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"

	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrTokenRevoked is returned when the JWT ID (jti) is found in the denylist.
var ErrTokenRevoked = errors.New("token has been revoked")

// DenylistChecker checks if a JTI (JWT ID) has been revoked.
// Implementations must be safe for concurrent use.
type DenylistChecker interface {
	IsRevoked(ctx context.Context, jti string) (bool, error)
}

// KeyFunc is a function that returns the RSA public key for a given kid.
// Returns *rsa.PublicKey or error if kid is unknown.
type KeyFunc func(kid string) (interface{}, error)

// JWTAuthenticator validates RS256 JWTs and builds a user from claims.
// It does NOT use the UserProvider — validation is purely cryptographic.
type JWTAuthenticator struct {
	keyFunc  KeyFunc
	denylist DenylistChecker
	logger   *zap.Logger
}

// NewJWTAuthenticator creates a new JWTAuthenticator with the given key lookup function,
// optional denylist checker, and logger.
func NewJWTAuthenticator(keyFunc KeyFunc, denylist DenylistChecker, logger *zap.Logger) *JWTAuthenticator {
	return &JWTAuthenticator{keyFunc: keyFunc, denylist: denylist, logger: logger}
}

// Supports returns true if the request carries a Bearer token that looks like a JWT
// (three dot-separated parts: header.payload.signature).
func (a *JWTAuthenticator) Supports(c *gin.Context) bool {
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return false
	}
	token := strings.TrimPrefix(header, "Bearer ")
	parts := strings.Split(token, ".")
	return len(parts) == 3
}

// GetCredentials extracts the raw token string from the Authorization header.
func (a *JWTAuthenticator) GetCredentials(c *gin.Context) string {
	return strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
}

// GetUser parses and validates the JWT, checks the denylist, and returns a JWTUser.
// The userProvider parameter is intentionally ignored — JWT is self-describing.
func (a *JWTAuthenticator) GetUser(credentials string, _ user.UserProviderInterface) (user.UserInterface, error) {
	claims := &IAMClaims{}
	_, err := jwtlib.ParseWithClaims(
		credentials,
		claims,
		func(token *jwtlib.Token) (interface{}, error) {
			// Explicit type assertion prevents algorithm confusion attacks (e.g. RS256 → HS256).
			if _, ok := token.Method.(*jwtlib.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			kid, _ := token.Header["kid"].(string)
			if kid == "" {
				return nil, fmt.Errorf("missing kid header")
			}
			return a.keyFunc(kid)
		},
		jwtlib.WithValidMethods([]string{"RS256"}),
		jwtlib.WithLeeway(30*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("jwt validation failed: %w", err)
	}

	if a.denylist != nil {
		revoked, dErr := a.denylist.IsRevoked(context.Background(), claims.ID)
		if dErr != nil {
			// Denylist is best-effort: log the failure but allow the token through.
			// Revocation SLA is a Phase 6 concern.
			a.logger.Warn("denylist check failed — allowing token through", zap.Error(dErr))
		} else if revoked {
			return nil, ErrTokenRevoked
		}
	}

	return NewJWTUser(claims), nil
}

// CheckCredentials always returns true — validation was performed in GetUser.
func (a *JWTAuthenticator) CheckCredentials(_ string, _ user.UserInterface) bool { return true }

// jwtAuthToken implements user.TokenInterface for JWT-authenticated requests.
// It carries the authenticated user plus the organisation extracted from the JWT claims.
type jwtAuthToken struct {
	u            user.UserInterface
	credentials  string
	organisation string
}

func (t *jwtAuthToken) GetUser() user.UserInterface { return t.u }
func (t *jwtAuthToken) GetCredentials() string      { return t.credentials }
func (t *jwtAuthToken) GetOrganisation() string     { return t.organisation }

// OnAuthenticationSuccess stores the authenticated user and a fully-populated token
// (including organisation from the JWT org_id claim) in the gin context so that
// downstream security checkers and handlers can access them via c.Get("auth_token")
// and c.Get("user").
func (a *JWTAuthenticator) OnAuthenticationSuccess(c *gin.Context, token user.TokenInterface) {
	var organisation string
	if jwtUser, ok := token.GetUser().(*JWTUser); ok {
		organisation = jwtUser.GetOrganisationID()
	}

	enriched := &jwtAuthToken{
		u:            token.GetUser(),
		credentials:  token.GetCredentials(),
		organisation: organisation,
	}

	c.Set("auth_token", enriched)
	c.Set("user", token.GetUser())
}

// OnAuthenticationFailure responds with 401 Unauthorized when JWT validation fails.
func (a *JWTAuthenticator) OnAuthenticationFailure(c *gin.Context) {
	c.AbortWithStatusJSON(401, gin.H{"error": "authentication failed"})
}
