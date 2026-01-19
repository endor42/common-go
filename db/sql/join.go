package sql

const (
	JoinTypeInner = "INNER"
	JoinTypeLeft  = "LEFT"
	JoinTypeRight = "RIGHT"
	JoinTypeFull  = "FULL"
)

type Join struct {
	Owner     Member
	Foreigner Member
	Type      string
}

type Member struct {
	Field string
	Table string
	Alias string
}

type Joiner interface {
	GetJoins() []Join
}

// NewMember creates a new Member with the specified table and field.
// The alias is optional and can be set later if needed.
func NewMember(table, field string) Member {
	return Member{
		Table: table,
		Field: field,
	}
}

// NewMemberWithAlias creates a new Member with the specified table, field, and alias.
func NewMemberWithAlias(table, field, alias string) Member {
	return Member{
		Table: table,
		Field: field,
		Alias: alias,
	}
}

// NewJoin creates a new INNER JOIN (the most common type).
// Use NewJoinWithType for other join types.
func NewJoin(ownerTable, ownerField, foreignTable, foreignField string) Join {
	return Join{
		Owner: Member{
			Table: ownerTable,
			Field: ownerField,
		},
		Foreigner: Member{
			Table: foreignTable,
			Field: foreignField,
		},
		Type: JoinTypeInner,
	}
}

// NewJoinWithType creates a new JOIN with the specified type (INNER, LEFT, RIGHT, FULL).
func NewJoinWithType(ownerTable, ownerField, foreignTable, foreignField, joinType string) Join {
	return Join{
		Owner: Member{
			Table: ownerTable,
			Field: ownerField,
		},
		Foreigner: Member{
			Table: foreignTable,
			Field: foreignField,
		},
		Type: joinType,
	}
}

// NewLeftJoin creates a new LEFT JOIN.
func NewLeftJoin(ownerTable, ownerField, foreignTable, foreignField string) Join {
	return NewJoinWithType(ownerTable, ownerField, foreignTable, foreignField, JoinTypeLeft)
}

// NewRightJoin creates a new RIGHT JOIN.
func NewRightJoin(ownerTable, ownerField, foreignTable, foreignField string) Join {
	return NewJoinWithType(ownerTable, ownerField, foreignTable, foreignField, JoinTypeRight)
}

// NewFullJoin creates a new FULL OUTER JOIN.
func NewFullJoin(ownerTable, ownerField, foreignTable, foreignField string) Join {
	return NewJoinWithType(ownerTable, ownerField, foreignTable, foreignField, JoinTypeFull)
}

// WithAlias sets an alias for the foreign table in the join.
func (j Join) WithAlias(alias string) Join {
	j.Foreigner.Alias = alias
	return j
}
