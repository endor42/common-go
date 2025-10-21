package acl

import (
	"log"
	"regexp"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	ACLMethods   = "GET, POST, PUT, DELETE, PATCH, OPTIONS, HEAD"
	BasePoints   = 2
	MethodPoints = 1
)

type AccessControlList struct {
	Logger *log.Logger
	rules  []Rule
	acl    map[string][]Rule
}

func NewAccessControl() *AccessControlList {
	return &AccessControlList{
		Logger: log.Default(),
		acl:    make(map[string][]Rule),
		rules:  []Rule{},
	}
}

func (acl *AccessControlList) AddRule(rule Rule) {
	acl.rules = append(acl.rules, rule)
	acl.Logger.Printf("Added rule: %+v", rule)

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
					acl.Logger.Printf("Warning: Method %s not found in ACLMethods", method)
				}
			}
		}
		acl.Logger.Printf("Rule %s added to methods: %s", rule.GetName(), strings.Join(rule.Methods, ", "))
	}

	// Store the rule map in the ACL
	acl.acl = ruleMap

	return ruleMap
}

func (acl *AccessControlList) ApplyACL() gin.HandlerFunc {
	// Ensure the ACL is generated before applying it
	return func(c *gin.Context) {
		matchedRules := make(map[int]Rule)
		acl.Logger.Printf("Checking access control for %s %s", c.Request.Method, c.Request.URL.Path)

		for _, rule := range acl.acl[c.Request.Method] {
			re := regexp.MustCompile(rule.Path)
			re.Longest()
			matched := re.MatchString(c.Request.URL.Path)

			if !matched {
				acl.Logger.Printf("Rule %s does not match request: %s %s", rule.GetNameForMethod(c.Request.Method), c.Request.Method, c.Request.URL.Path)
				continue
			}

			score := len(rule.Path) + BasePoints // Use the length of the path as a score for matching

			acl.Logger.Printf("Matched request path to the Rule: %s", rule.GetNameForMethod(c.Request.Method))

			if slices.Contains(rule.Methods, c.Request.Method) {
				score += MethodPoints // Increase score if the method matches
			}

			matchedRules[score] = rule
		}

		acl.Vote(matchedRules)

		// Access control logic goes here
		c.Next()
	}
}

func (acl *AccessControlList) Vote(matchedRules map[int]Rule) Rule {
	if len(matchedRules) == 0 {
		acl.Logger.Printf("No matching rules found")
		return Rule{}
	}

	// Find the highest score rule
	highestScore := 0
	var selectedRule Rule
	for score, rule := range matchedRules {
		if score > highestScore {
			highestScore = score
			selectedRule = rule
		}
	}

	acl.Logger.Printf("Selected rule: %s with score: %d", selectedRule.GetName(), highestScore)

	return selectedRule
}
