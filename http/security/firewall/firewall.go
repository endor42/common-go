package firewall

import (
	"github.com/endor42/common-go/http/security/acl"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Firewall struct {
	Logger *zap.Logger
}

func NewFirewall(logger *zap.Logger) *Firewall {
	return &Firewall{
		Logger: logger,
	}
}

func (f *Firewall) ApplyFirewall() gin.HandlerFunc {
	return func(c *gin.Context) {
		f.Logger.Sugar().Infow("Checking firewall for request", zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path))

		// Retrieve the selected ACL rule from context
		if ruleValue, exists := c.Get(acl.SelectedRuleKey); exists {
			if selectedRule, ok := ruleValue.(acl.Rule); ok {
				f.Logger.Sugar().Infow("Retrieved selected ACL rule",
					zap.String("rule", selectedRule.GetName()),
					zap.String("path", selectedRule.Path),
					zap.Bool("isAuthenticated", selectedRule.IsAuthenticated),
					zap.Strings("methods", selectedRule.Methods))

				// TODO: Implement firewall logic based on the selected rule
				// For example, check if authentication is required
				if selectedRule.IsAuthenticated {
					f.Logger.Sugar().Infow("Rule requires authentication", zap.String("rule", selectedRule.GetName()))
					// Add authentication check logic here
				}
			} else {
				f.Logger.Sugar().Warnw("Failed to cast selected rule to acl.Rule type")
			}
		} else {
			f.Logger.Sugar().Debugw("No ACL rule was selected for this request")
		}

		c.Next()
	}
}
