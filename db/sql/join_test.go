package sql

import "testing"

// TestNewMember tests the NewMember constructor
func TestNewMember(t *testing.T) {
	m := NewMember("users", "id")

	if m.Table != "users" {
		t.Errorf("Expected table 'users', got %q", m.Table)
	}
	if m.Field != "id" {
		t.Errorf("Expected field 'id', got %q", m.Field)
	}
	if m.Alias != "" {
		t.Errorf("Expected empty alias, got %q", m.Alias)
	}
}

// TestNewMemberWithAlias tests the NewMemberWithAlias constructor
func TestNewMemberWithAlias(t *testing.T) {
	m := NewMemberWithAlias("candidates", "id", "c")

	if m.Table != "candidates" {
		t.Errorf("Expected table 'candidates', got %q", m.Table)
	}
	if m.Field != "id" {
		t.Errorf("Expected field 'id', got %q", m.Field)
	}
	if m.Alias != "c" {
		t.Errorf("Expected alias 'c', got %q", m.Alias)
	}
}

// TestNewJoin tests the NewJoin constructor (defaults to INNER)
func TestNewJoin(t *testing.T) {
	j := NewJoin("assessments", "candidate_id", "candidates", "id")

	if j.Owner.Table != "assessments" {
		t.Errorf("Expected owner table 'assessments', got %q", j.Owner.Table)
	}
	if j.Owner.Field != "candidate_id" {
		t.Errorf("Expected owner field 'candidate_id', got %q", j.Owner.Field)
	}
	if j.Foreigner.Table != "candidates" {
		t.Errorf("Expected foreigner table 'candidates', got %q", j.Foreigner.Table)
	}
	if j.Foreigner.Field != "id" {
		t.Errorf("Expected foreigner field 'id', got %q", j.Foreigner.Field)
	}
	if j.Type != JoinTypeInner {
		t.Errorf("Expected join type 'INNER', got %q", j.Type)
	}
}

// TestNewJoinWithType tests the NewJoinWithType constructor
func TestNewJoinWithType(t *testing.T) {
	tests := []struct {
		name     string
		joinType string
	}{
		{"inner join", JoinTypeInner},
		{"left join", JoinTypeLeft},
		{"right join", JoinTypeRight},
		{"full join", JoinTypeFull},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := NewJoinWithType("orders", "user_id", "users", "id", tt.joinType)

			if j.Type != tt.joinType {
				t.Errorf("Expected join type %q, got %q", tt.joinType, j.Type)
			}
		})
	}
}

// TestNewLeftJoin tests the NewLeftJoin constructor
func TestNewLeftJoin(t *testing.T) {
	j := NewLeftJoin("orders", "user_id", "users", "id")

	if j.Type != JoinTypeLeft {
		t.Errorf("Expected join type 'LEFT', got %q", j.Type)
	}
}

// TestNewRightJoin tests the NewRightJoin constructor
func TestNewRightJoin(t *testing.T) {
	j := NewRightJoin("users", "department_id", "departments", "id")

	if j.Type != JoinTypeRight {
		t.Errorf("Expected join type 'RIGHT', got %q", j.Type)
	}
}

// TestNewFullJoin tests the NewFullJoin constructor
func TestNewFullJoin(t *testing.T) {
	j := NewFullJoin("users", "id", "profiles", "user_id")

	if j.Type != JoinTypeFull {
		t.Errorf("Expected join type 'FULL', got %q", j.Type)
	}
}

// TestWithAlias tests the WithAlias method
func TestWithAlias(t *testing.T) {
	j := NewJoin("assessments", "candidate_id", "candidates", "id").WithAlias("c")

	if j.Foreigner.Alias != "c" {
		t.Errorf("Expected foreigner alias 'c', got %q", j.Foreigner.Alias)
	}
	if j.Owner.Alias != "" {
		t.Errorf("Expected owner alias to be empty, got %q", j.Owner.Alias)
	}
}

// TestGetJoins tests the Joiner interface implementation
func TestGetJoins(t *testing.T) {
	q := NewSqlQuery("users")

	// Initially should be empty
	joins := q.GetJoins()
	if len(joins) != 0 {
		t.Errorf("Expected 0 joins, got %d", len(joins))
	}

	// Add some joins
	q.Joins = []Join{
		NewJoin("users", "id", "profiles", "user_id"),
		NewLeftJoin("users", "department_id", "departments", "id"),
	}

	joins = q.GetJoins()
	if len(joins) != 2 {
		t.Errorf("Expected 2 joins, got %d", len(joins))
	}
}

// TestConstructorUsageExample demonstrates the improved API
func TestConstructorUsageExample(t *testing.T) {
	// Example 1: Simple INNER JOIN (most common case)
	q1 := NewSqlQuery("assessments")
	q1.Joins = []Join{
		NewJoin("assessments", "candidate_id", "candidates", "id"),
	}

	sql1 := q1.buildJoins()
	expected1 := " INNER JOIN `candidates` ON `assessments`.`candidate_id` = `candidates`.`id`"
	if sql1 != expected1 {
		t.Errorf("Example 1 failed:\nGot:      %q\nExpected: %q", sql1, expected1)
	}

	// Example 2: LEFT JOIN with alias
	q2 := NewSqlQuery("orders")
	q2.Joins = []Join{
		NewLeftJoin("orders", "user_id", "users", "id").WithAlias("u"),
	}

	sql2 := q2.buildJoins()
	expected2 := " LEFT JOIN `users` AS `u` ON `orders`.`user_id` = `u`.`id`"
	if sql2 != expected2 {
		t.Errorf("Example 2 failed:\nGot:      %q\nExpected: %q", sql2, expected2)
	}

	// Example 3: Multiple joins with different types
	q3 := NewSqlQuery("orders")
	q3.Joins = []Join{
		NewJoin("orders", "user_id", "users", "id"),
		NewLeftJoin("orders", "product_id", "products", "id"),
		NewLeftJoin("orders", "shipping_id", "shipping", "id").WithAlias("s"),
	}

	sql3 := q3.buildJoins()
	expected3 := " INNER JOIN `users` ON `orders`.`user_id` = `users`.`id` LEFT JOIN `products` ON `orders`.`product_id` = `products`.`id` LEFT JOIN `shipping` AS `s` ON `orders`.`shipping_id` = `s`.`id`"
	if sql3 != expected3 {
		t.Errorf("Example 3 failed:\nGot:      %q\nExpected: %q", sql3, expected3)
	}

	// Example 4: Using Member constructors
	q4 := NewSqlQuery("assessments")
	q4.Joins = []Join{
		{
			Owner:     NewMember("assessments", "candidate_id"),
			Foreigner: NewMemberWithAlias("candidates", "id", "c"),
			Type:      JoinTypeInner,
		},
	}

	sql4 := q4.buildJoins()
	expected4 := " INNER JOIN `candidates` AS `c` ON `assessments`.`candidate_id` = `c`.`id`"
	if sql4 != expected4 {
		t.Errorf("Example 4 failed:\nGot:      %q\nExpected: %q", sql4, expected4)
	}
}
