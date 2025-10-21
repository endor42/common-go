package acl

import (
	"slices"
	"strings"
)

type Rule struct {
	Path            string
	Methods         []string
	IsAuthenticated bool
}

func NewRule(path string, isAuthenticated bool) Rule {
	return Rule{
		IsAuthenticated: true,
	}
}

func (r Rule) GetNameForMethod(method string) string {
	if slices.Contains(r.Methods, method) {
		return method + " " + r.Path

	}

	return r.GetName()
}

func (r Rule) GetName() string {
	return r.GetMethods() + " " + r.Path
}

func (r Rule) GetPath() string {
	return r.Path
}

func (r Rule) GetMethods() string {
	if r.Methods == nil {
		return "*"
	}

	return strings.Join(r.Methods, ", ")
}
