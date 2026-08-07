package checker

import (
	"net/http"

	"github.com/endor42/common-go/http/problem"
	"github.com/endor42/common-go/http/security/user"
	"github.com/endor42/common-go/http/security/voter"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Checker is responsible for checking permissions using multiple voters
type Checker struct {
	Voters []voter.VoterInterface
	Logger *zap.Logger
}

// NewChecker creates a new Checker instance
func NewChecker(logger *zap.Logger) *Checker {
	return &Checker{
		Voters: []voter.VoterInterface{},
		Logger: logger,
	}
}

// AddVoter adds a voter to the checker
func (c *Checker) AddVoter(v voter.VoterInterface) {
	c.Voters = append(c.Voters, v)
	c.Logger.Sugar().Debugw("Added voter to checker",
		zap.Int("total_voters", len(c.Voters)))
}

// HasPermission checks if the subject has the requested permission using all registered voters.
// It iterates through all voters and returns true if ANY voter grants permission.
// This implements an "affirmative" strategy where one positive vote is enough.
//
// When Owner is non-empty, the caller's Organisation must match Owner before voters
// are consulted. This prevents cross-organisation access to org-scoped resources.
func (c *Checker) HasPermission(ctx voter.AuthorizationContext) bool {
	// Ownership check: if Owner is set, the caller's org must match the resource owner
	if ctx.Owner != "" && ctx.Owner != ctx.Organisation {
		c.Logger.Sugar().Warnw("Ownership check failed — caller org does not match resource owner",
			zap.String("subject", ctx.Subject),
			zap.String("organisation", ctx.Organisation),
			zap.String("owner", ctx.Owner),
			zap.String("resource", ctx.Resource),
			zap.String("action", ctx.Action))
		return false
	}

	if len(c.Voters) == 0 {
		c.Logger.Sugar().Warnw("No voters registered in checker",
			zap.String("resource", ctx.Resource),
			zap.String("action", ctx.Action))
		return false
	}

	for _, v := range c.Voters {
		if v.HasPermission(ctx) {
			c.Logger.Sugar().Debugw("Permission granted by voter",
				zap.String("subject", ctx.Subject),
				zap.String("resource", ctx.Resource),
				zap.String("action", ctx.Action))
			return true
		}
	}

	c.Logger.Sugar().Debugw("Permission denied by all voters",
		zap.String("subject", ctx.Subject),
		zap.String("resource", ctx.Resource),
		zap.String("action", ctx.Action))
	return false
}

// DenyAccessUnlessGranted checks if the user has permission and returns false if access is denied.
// This is a convenience method for Gin handlers that automatically sends a 403 Forbidden response
// using RFC 7807 Problem Details format.
// resourceOwner is the organisation that owns the resource being accessed. When non-empty,
// access is denied if the caller's organisation (from the token) does not match.
// Pass an empty string when the resource is not org-scoped.
// Returns true if access is granted, false if denied (and response already sent).
func (c *Checker) DenyAccessUnlessGranted(ctx *gin.Context, subject string, permission string, resourceOwner string) bool {
	// Get the authentication token from the context
	tokenValue, exists := ctx.Get("auth_token")
	if !exists {
		c.Logger.Error("Token not found in context")
		problem.Write(ctx, http.StatusForbidden,
			"https://common-go.endor42.com/problems/access-denied",
			"Access denied",
			"Authentication token not found in context")
		return false
	}

	// Type assert to TokenInterface
	token, ok := tokenValue.(user.TokenInterface)
	if !ok {
		c.Logger.Error("Invalid token type in context")
		problem.Write(ctx, http.StatusForbidden,
			"https://common-go.endor42.com/problems/access-denied",
			"Access denied",
			"Invalid authentication token type")
		return false
	}

	// Build AuthorizationContext from the authenticated token.
	// Organisation is sourced from the token only — never from request params (T-04-01-01).
	authCtx := voter.AuthorizationContext{
		Subject:      token.GetUser().GetUserIdentifier(),
		Resource:     subject,
		Action:       permission,
		Organisation: token.GetOrganisation(),
		Owner:        resourceOwner,
		Attributes:   map[string]any{},
	}

	// Use Security Checker to check permission
	hasPermission := c.HasPermission(authCtx)

	if !hasPermission {
		c.Logger.Sugar().Warnw("Access denied - insufficient permissions",
			zap.String("user", authCtx.Subject),
			zap.String("organisation", authCtx.Organisation),
			zap.String("subject", subject),
			zap.String("permission", permission))

		problem.Write(ctx, http.StatusForbidden,
			"https://common-go.endor42.com/problems/access-denied",
			"Access denied",
			"Insufficient permissions")
		return false
	}

	// Log successful access
	c.Logger.Sugar().Debugw("Access granted",
		zap.String("user", authCtx.Subject),
		zap.String("organisation", authCtx.Organisation),
		zap.String("subject", subject),
		zap.String("permission", permission))

	return true
}
