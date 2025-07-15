package acl

import (
	"fmt"
	"log"
	"regexp"

	"github.com/gin-gonic/gin"
)

type AccessControlList struct {
	Logger       *log.Logger
	Rules        []Rule
	MatchedRules map[int]Rule
}

func NewAccessControl() *AccessControlList {
	return &AccessControlList{
		Logger:       log.Default(),
		MatchedRules: make(map[int]Rule),
	}
}

func (acl *AccessControlList) AddRule(rule Rule) {
	acl.Rules = append(acl.Rules, rule)
	acl.Logger.Printf("Added rule: %+v", rule)
}

func (acl *AccessControlList) ApplyACL() gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, rule := range acl.Rules {
			re := regexp.MustCompile(rule.Path)
			re.Longest()
			matched := re.MatchString(c.Request.URL.Path)
			if matched {
				acl.MatchedRules[len(rule.Path)] = rule
				acl.Logger.Printf("Matched rule: %s", rule.Path)
			}
		}

		fmt.Println("Matched rules:", acl.MatchedRules)
		acl.Logger.Printf("Applying access control for %s %s", c.Request.Method, c.Request.URL.Path)

		// Access control logic goes here
		c.Next()
	}
}
