package acl

import (
	"regexp"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	ACLMethods   = "GET, POST, PUT, DELETE, PATCH, OPTIONS, HEAD"
	BasePoints   = 2
	MethodPoints = 1
	// Context key for storing the selected ACL rule
	SelectedRuleKey = "acl:selected_rule"
)

type AccessControlList struct {
	Logger *zap.Logger
	rules  []Rule
	acl    map[string][]Rule
}

func NewAccessControl(logger *zap.Logger) *AccessControlList {

	logger.Sugar().Debugw("Creating new Access Control List")

	return &AccessControlList{
		Logger: logger,
		acl:    make(map[string][]Rule),
		rules:  []Rule{},
	}
}

func (acl *AccessControlList) AddRule(rule Rule) {
	acl.rules = append(acl.rules, rule)

	acl.Logger.Sugar().Infow("Added rule", zap.Any("rule", rule))

	// Regenerate the ACL rule map after adding a new rule
	acl.generateACLRuleMap()
}

func (acl *AccessControlList) generateACLRuleMap() map[string][]Rule {
	ruleMap := make(map[string][]Rule)
	for _, method := range regexp.MustCompile(`,\s*`).Split(ACLMethods, -1) {
		ruleMap[method] = []Rule{}
	}

	for _, rule := range acl.rules {
		if len(rule.Methods) == 0 {
			// If no methods are specified, add to all methods
			for method := range ruleMap {
				ruleMap[method] = append(ruleMap[method], rule)
			}
		} else {
			// Add rule to specific methods
			for _, method := range rule.Methods {
				if _, exists := ruleMap[method]; exists {
					ruleMap[method] = append(ruleMap[method], rule)
				} else {
					acl.Logger.Sugar().Warnw("Method not found in ACLMethods", zap.String("method", method))
				}
			}
		}
		acl.Logger.Sugar().Infow("Rule added to methods", zap.String("rule", rule.GetName()), zap.String("methods", strings.Join(rule.Methods, ", ")))
	}

	// Store the rule map in the ACL
	acl.acl = ruleMap

	return ruleMap
}

func (acl *AccessControlList) ApplyACL() gin.HandlerFunc {
	// Ensure the ACL is generated before applying it
	return func(c *gin.Context) {
		matchedRules := make(map[int]Rule)
		acl.Logger.Sugar().Infow("Checking access control for request", zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path))

		for _, rule := range acl.acl[c.Request.Method] {
			re := regexp.MustCompile(rule.Path)
			re.Longest()
			matched := re.MatchString(c.Request.URL.Path)

			if !matched {
				acl.Logger.Sugar().Infow("Rule does not match request", zap.String("rule", rule.GetNameForMethod(c.Request.Method)), zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path))
				continue
			}

			score := len(rule.Path) + BasePoints // Use the length of the path as a score for matching

			acl.Logger.Sugar().Infow("Matched request path to the Rule", zap.String("rule", rule.GetNameForMethod(c.Request.Method)), zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path))

			if slices.Contains(rule.Methods, c.Request.Method) {
				score += MethodPoints // Increase score if the method matches
			}

			matchedRules[score] = rule
		}

		selectedRule := acl.Vote(matchedRules)

		// Store the selected rule in the context for downstream middleware (e.g., Firewall)
		if selectedRule.Path != "" {
			c.Set(SelectedRuleKey, selectedRule)
			acl.Logger.Sugar().Infow("Stored selected rule in context", zap.String("rule", selectedRule.GetName()))
		}

		// Access control logic goes here
		c.Next()
	}
}

func (acl *AccessControlList) Vote(matchedRules map[int]Rule) Rule {
	if len(matchedRules) == 0 {
		acl.Logger.Sugar().Infow("No matching rules found")
		return Rule{}
	}

	// Find the highest score rule
	highestScore := 0
	var selectedRule Rule

	acl.Logger.Sugar().Debugw("Voter is evaluating matched rules")
	for score, rule := range matchedRules {
		acl.Logger.Sugar().Debugw("Voter is evaluating rule", zap.String("rule", rule.GetName()), zap.Int("score", score))
		if score > highestScore {
			acl.Logger.Sugar().Debugw("Voter is selecting rule", zap.String("rule", rule.GetName()), zap.Int("score", score))
			highestScore = score
			selectedRule = rule
		}
	}

	acl.Logger.Sugar().Infow("Selected rule", zap.String("rule", selectedRule.GetName()), zap.Int("score", highestScore))

	return selectedRule
}
