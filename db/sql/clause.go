package sql

import "strings"

type Clause interface {
	GetSql() string
}

type SqlClause struct {
	Statement  string
	Parameters map[string]string
}

func (c *SqlClause) GetSql() string {
	sql := c.Statement
	for key, value := range c.Parameters {
		sql = strings.Replace(sql, ":"+key, value, -1)
	}

	return sql
}
