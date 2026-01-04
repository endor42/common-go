package firewall

import (
	"regexp"

	"github.com/endor42/common-go/http/security/acl"
	"github.com/endor42/common-go/http/security/authenticator"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	DefaultWeight       = 0
	SelectedFirewallKey = "selected_firewall"
)

type Firewall struct {
	Name                  string
	Weight                int
	Pattern               string                               // Optional regex pattern to match request path
	regex                 *regexp.Regexp                       // Compiled regex pattern
	Security              bool                                 // Whether to apply security checks (default: true)
	AuthenticationManager *authenticator.AuthenticationManager // Authentication manager for this firewall
	Logger                *zap.Logger
}

func NewFirewall(name string, logger *zap.Logger) *Firewall {
	return &Firewall{
		Name:                  name,
		Weight:                DefaultWeight,
		Pattern:               "", // Empty pattern matches all requests
		regex:                 nil,
		Security:              true, // Security enabled by default
		AuthenticationManager: nil,  // No authentication manager by default
		Logger:                logger,
	}
}

func NewFirewallWithWeight(name string, weight int, logger *zap.Logger) *Firewall {
	return &Firewall{
		Name:                  name,
		Weight:                weight,
		Pattern:               "",
		regex:                 nil,
		Security:              true, // Security enabled by default
		AuthenticationManager: nil,
		Logger:                logger,
	}
}

func NewFirewallWithPattern(name string, pattern string, logger *zap.Logger) (*Firewall, error) {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	return &Firewall{
		Name:                  name,
		Weight:                DefaultWeight,
		Pattern:               pattern,
		regex:                 regex,
		Security:              true, // Security enabled by default
		AuthenticationManager: nil,
		Logger:                logger,
	}, nil
}

func NewFirewallWithWeightAndPattern(name string, weight int, pattern string, logger *zap.Logger) (*Firewall, error) {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	return &Firewall{
		Name:                  name,
		Weight:                weight,
		Pattern:               pattern,
		regex:                 regex,
		Security:              true, // Security enabled by default
		AuthenticationManager: nil,
		Logger:                logger,
	}, nil
}

// SetPattern sets the pattern for the firewall and compiles the regex
func (f *Firewall) SetPattern(pattern string) error {
	if pattern == "" {
		f.Pattern = ""
		f.regex = nil
		return nil
	}

	regex, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}

	f.Pattern = pattern
	f.regex = regex
	return nil
}

// MatchesPath returns true if the firewall's pattern matches the given path
// If no pattern is set, it matches all paths
func (f *Firewall) MatchesPath(path string) bool {
	if f.Pattern == "" || f.regex == nil {
		return true // No pattern means match all
	}
	return f.regex.MatchString(path)
}

// SetAuthenticationManager sets the authentication manager for this firewall
func (f *Firewall) SetAuthenticationManager(authManager *authenticator.AuthenticationManager) {
	f.AuthenticationManager = authManager
	f.Logger.Sugar().Infow("Set authentication manager for firewall",
		zap.String("firewall", f.Name))
}

// GetAuthenticationManager returns the authentication manager for this firewall
func (f *Firewall) GetAuthenticationManager() *authenticator.AuthenticationManager {
	return f.AuthenticationManager
}

// SetSecurity sets whether security checks should be applied by this firewall
func (f *Firewall) SetSecurity(enabled bool) {
	f.Security = enabled
	f.Logger.Sugar().Infow("Set security for firewall",
		zap.String("firewall", f.Name),
		zap.Bool("enabled", enabled))
}

// GetSecurity returns whether security checks are enabled for this firewall
func (f *Firewall) GetSecurity() bool {
	return f.Security
}

func (f *Firewall) ApplyFirewall() gin.HandlerFunc {
	return func(c *gin.Context) {
		f.Logger.Sugar().Infow("Checking firewall for request",
			zap.String("firewall", f.Name),
			zap.Int("weight", f.Weight),
			zap.Bool("security", f.Security),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path))

		// Check if security is disabled for this firewall
		if !f.Security {
			f.Logger.Sugar().Infow("Security disabled for this firewall, skipping authentication",
				zap.String("firewall", f.Name))
			c.Next()
			return
		}

		// Retrieve the selected ACL rule from context
		if ruleValue, exists := c.Get(acl.SelectedRuleKey); exists {
			if selectedRule, ok := ruleValue.(acl.Rule); ok {
				f.Logger.Sugar().Infow("Retrieved selected ACL rule",
					zap.String("firewall", f.Name),
					zap.String("rule", selectedRule.GetName()),
					zap.String("path", selectedRule.Path),
					zap.Bool("isAuthenticated", selectedRule.IsAuthenticated),
					zap.Strings("methods", selectedRule.Methods))

				// Check if authentication is required by the ACL rule
				if selectedRule.IsAuthenticated {
					f.Logger.Sugar().Infow("Rule requires authentication",
						zap.String("firewall", f.Name),
						zap.String("rule", selectedRule.GetName()))

					// Check if authentication manager is configured
					if f.AuthenticationManager == nil {
						f.Logger.Sugar().Errorw("Authentication required but no authentication manager configured",
							zap.String("firewall", f.Name),
							zap.String("rule", selectedRule.GetName()))
						c.AbortWithStatus(401)
						return
					}

					// Attempt authentication
					if !f.AuthenticationManager.Authenticate(c) {
						f.Logger.Sugar().Warnw("Authentication failed",
							zap.String("firewall", f.Name),
							zap.String("rule", selectedRule.GetName()),
							zap.String("path", c.Request.URL.Path))
						c.AbortWithStatus(401)
						return
					}

					f.Logger.Sugar().Infow("Authentication successful",
						zap.String("firewall", f.Name),
						zap.String("rule", selectedRule.GetName()))
				} else {
					f.Logger.Sugar().Infow("Rule does not require authentication, skipping",
						zap.String("firewall", f.Name),
						zap.String("rule", selectedRule.GetName()))
				}
			} else {
				f.Logger.Sugar().Warnw("Failed to cast selected rule to acl.Rule type",
					zap.String("firewall", f.Name))
			}
		} else {
			f.Logger.Sugar().Debugw("No ACL rule was selected for this request",
				zap.String("firewall", f.Name))
		}

		c.Next()
	}
}
