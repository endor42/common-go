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
	Name           string
	Weight         int
	Pattern        string                        // Optional regex pattern to match request path
	regex          *regexp.Regexp                // Compiled regex pattern
	Authenticators []authenticator.Authenticator // List of authenticators for this firewall
	Logger         *zap.Logger
}

func NewFirewall(name string, logger *zap.Logger) *Firewall {
	return &Firewall{
		Name:           name,
		Weight:         DefaultWeight,
		Pattern:        "", // Empty pattern matches all requests
		regex:          nil,
		Authenticators: []authenticator.Authenticator{},
		Logger:         logger,
	}
}

func NewFirewallWithWeight(name string, weight int, logger *zap.Logger) *Firewall {
	return &Firewall{
		Name:           name,
		Weight:         weight,
		Pattern:        "",
		regex:          nil,
		Authenticators: []authenticator.Authenticator{},
		Logger:         logger,
	}
}

func NewFirewallWithPattern(name string, pattern string, logger *zap.Logger) (*Firewall, error) {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	return &Firewall{
		Name:           name,
		Weight:         DefaultWeight,
		Pattern:        pattern,
		regex:          regex,
		Authenticators: []authenticator.Authenticator{},
		Logger:         logger,
	}, nil
}

func NewFirewallWithWeightAndPattern(name string, weight int, pattern string, logger *zap.Logger) (*Firewall, error) {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	return &Firewall{
		Name:           name,
		Weight:         weight,
		Pattern:        pattern,
		regex:          regex,
		Authenticators: []authenticator.Authenticator{},
		Logger:         logger,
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

// AddAuthenticator adds an authenticator to the firewall
func (f *Firewall) AddAuthenticator(auth authenticator.Authenticator) {
	f.Authenticators = append(f.Authenticators, auth)
	f.Logger.Sugar().Infow("Added authenticator to firewall",
		zap.String("firewall", f.Name))
}

// GetAuthenticators returns all authenticators for this firewall
func (f *Firewall) GetAuthenticators() []authenticator.Authenticator {
	return f.Authenticators
}

func (f *Firewall) ApplyFirewall() gin.HandlerFunc {
	return func(c *gin.Context) {
		f.Logger.Sugar().Infow("Checking firewall for request",
			zap.String("firewall", f.Name),
			zap.Int("weight", f.Weight),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path))

		// Retrieve the selected ACL rule from context
		if ruleValue, exists := c.Get(acl.SelectedRuleKey); exists {
			if selectedRule, ok := ruleValue.(acl.Rule); ok {
				f.Logger.Sugar().Infow("Retrieved selected ACL rule",
					zap.String("firewall", f.Name),
					zap.String("rule", selectedRule.GetName()),
					zap.String("path", selectedRule.Path),
					zap.Bool("isAuthenticated", selectedRule.IsAuthenticated),
					zap.Strings("methods", selectedRule.Methods))

				// TODO: Implement firewall logic based on the selected rule
				// For example, check if authentication is required
				if selectedRule.IsAuthenticated {
					f.Logger.Sugar().Infow("Rule requires authentication",
						zap.String("firewall", f.Name),
						zap.String("rule", selectedRule.GetName()))
					// Add authentication check logic here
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
