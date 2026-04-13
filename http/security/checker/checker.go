package checker

import (
	"net/http"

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

// HasPermission checks if the user has the specified permission on the subject
// It iterates through all voters and returns true if ANY voter grants permission
// This implements an "affirmative" strategy where one positive vote is enough
func (c *Checker) HasPermission(subject string, permission string, token user.TokenInterface) bool {
	if token == nil {
		c.Logger.Sugar().Debugw("Permission check failed: no token provided",
			zap.String("subject", subject),
			zap.String("permission", permission))
		return false
	}

	if len(c.Voters) == 0 {
		c.Logger.Sugar().Warnw("No voters registered in checker",
			zap.String("subject", subject),
			zap.String("permission", permission))
		return false
	}

	for _, v := range c.Voters {
		if v.HasPermission(subject, permission, token) {
			c.Logger.Sugar().Debugw("Permission granted by voter",
				zap.String("subject", subject),
				zap.String("permission", permission),
				zap.String("user", token.GetUser().GetUserIdentifier()))
			return true
		}
	}

	c.Logger.Sugar().Debugw("Permission denied by all voters",
		zap.String("subject", subject),
		zap.String("permission", permission),
		zap.String("user", token.GetUser().GetUserIdentifier()))
	return false
}

// DenyAccessUnlessGranted checks if the user has permission and returns false if access is denied
// This is a convenience method for Gin handlers that automatically sends a 403 Forbidden response
// using RFC 7807 Problem Details format
// Returns true if access is granted, false if denied (and response already sent)
func (c *Checker) DenyAccessUnlessGranted(ctx *gin.Context, subject string, permission string) bool {
	// Get the authentication token from the context
	tokenValue, exists := ctx.Get("auth_token")
	if !exists {
		c.Logger.Error("Token not found in context")
		ctx.Header("Content-Type", "application/problem+json")
		ctx.JSON(http.StatusForbidden, gin.H{
			"type":   "https://common-go.endor42.com/problems/access-denied",
			"title":  "Access denied",
			"status": http.StatusForbidden,
			"detail": "Authentication token not found in context",
		})
		return false
	}

	// Type assert to TokenInterface
	token, ok := tokenValue.(user.TokenInterface)
	if !ok {
		c.Logger.Error("Invalid token type in context")
		ctx.Header("Content-Type", "application/problem+json")
		ctx.JSON(http.StatusForbidden, gin.H{
			"type":   "https://common-go.endor42.com/problems/access-denied",
			"title":  "Access denied",
			"status": http.StatusForbidden,
			"detail": "Invalid authentication token type",
		})
		return false
	}

	// Get organisation from token for logging
	organisation := ""
	if token != nil {
		organisation = token.GetOrganisation()
	}

	// Use Security Checker to check permission
	hasPermission := c.HasPermission(subject, permission, token)

	if !hasPermission {
		c.Logger.Sugar().Warnw("Access denied - insufficient permissions",
			zap.String("user", token.GetUser().GetUserIdentifier()),
			zap.String("organisation", organisation),
			zap.String("subject", subject),
			zap.String("permission", permission))

		ctx.Header("Content-Type", "application/problem+json")
		ctx.JSON(http.StatusForbidden, gin.H{
			"type":   "https://common-go.endor42.com/problems/access-denied",
			"title":  "Access denied",
			"status": http.StatusForbidden,
			"detail": "Insufficient permissions",
		})
		return false
	}

	// Log successful access
	c.Logger.Sugar().Debugw("Access granted",
		zap.String("user", token.GetUser().GetUserIdentifier()),
		zap.String("organisation", organisation),
		zap.String("subject", subject),
		zap.String("permission", permission))

	return true
}
