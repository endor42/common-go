package acl

type Rule struct {
	Path            string
	IsAuthenticated bool
}

func NewRule(path string, isAuthenticated bool) Rule {
	return Rule{
		IsAuthenticated: true,
	}
}
