package jwt

import "github.com/golang-jwt/jwt/v5"

// IAMClaims is the JWT claims struct for tokens issued by IAM.
type IAMClaims struct {
	jwt.RegisteredClaims
	OrganisationID string   `json:"org_id"`
	Roles          []string `json:"roles,omitempty"`
}

// JWTUser implements user.UserInterface built from JWT claims.
type JWTUser struct {
	claims *IAMClaims
}

// NewJWTUser creates a new JWTUser from IAM claims.
func NewJWTUser(claims *IAMClaims) *JWTUser { return &JWTUser{claims: claims} }

// GetUserIdentifier returns the subject (sub) claim — the user's unique identifier.
func (u *JWTUser) GetUserIdentifier() string { return u.claims.Subject }

// GetRoles returns the roles embedded in the JWT claims.
func (u *JWTUser) GetRoles() []string { return u.claims.Roles }

// GetEncodedCredentials returns the JWT ID (jti) — used as the token identifier.
func (u *JWTUser) GetEncodedCredentials() string { return u.claims.ID }

// IsEnabled always returns true — account status is not embedded in JWT claims.
func (u *JWTUser) IsEnabled() bool { return true }

// IsAccountNonExpired always returns true — token expiry is validated by the JWT library.
func (u *JWTUser) IsAccountNonExpired() bool { return true }

// IsAccountNonLocked always returns true — lock status is not embedded in JWT claims.
func (u *JWTUser) IsAccountNonLocked() bool { return true }

// IsCredentialsNonExpired always returns true — credential expiry is validated by the JWT library.
func (u *JWTUser) IsCredentialsNonExpired() bool { return true }

// EraseCredentials is a no-op — JWT claims carry no mutable credential state.
func (u *JWTUser) EraseCredentials() {}

// GetOrganisationID returns the organisation identifier from the org_id claim.
func (u *JWTUser) GetOrganisationID() string { return u.claims.OrganisationID }

// GetJTI returns the JWT ID (jti) — used for denylist revocation checks.
func (u *JWTUser) GetJTI() string { return u.claims.ID }
