package exclause

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Intersect is the INTERSECT set operation.
//
// MySQL implements INTERSECT natively since 8.0.31, so the clause is emitted
// as a plain set operator, exactly as it was on PostgreSQL:
//
//	SELECT * FROM `general_users` INTERSECT SELECT * FROM `admin_users`
//
// The clause is registered before the ORDER BY clause, so the left hand side
// of the operation is the whole outer query (including its WHERE, GROUP BY and
// HAVING clauses), and the ORDER BY / LIMIT clauses that follow apply to the
// result of the set operation - the same semantics as in PostgreSQL.
//
// Note that MySQL 8.0.30 and older do not support the operator at all; the
// minimum supported server version for this clause is MySQL 8.0.31.
type Intersect struct {
	Statements []clause.Expression
}

// Name intersect clause name
func (Intersect) Name() string {
	return "INTERSECT"
}

// Build build intersect clause
func (intersect Intersect) Build(builder clause.Builder) {
	for index, statement := range intersect.Statements {
		if index != 0 {
			if _, err := builder.WriteString(" INTERSECT "); err != nil {
				panic(err)
			}
		}

		statement.Build(builder)
	}
}

// MergeClause merge Intersect clauses
func (intersect Intersect) MergeClause(mergeClause *clause.Clause) {
	if u, ok := mergeClause.Expression.(Intersect); ok {
		statements := make([]clause.Expression, len(u.Statements)+len(intersect.Statements))
		copy(statements, u.Statements)
		copy(statements[len(u.Statements):], intersect.Statements)
		intersect.Statements = statements
	}

	mergeClause.Expression = intersect
}

// NewIntersect is easy to create new Intersect
//
//	// examples
//	// SELECT * FROM `general_users` INTERSECT SELECT * FROM `admin_users`
//	db.Table("general_users").Clauses(exclause.NewIntersect("SELECT * FROM `admin_users`")).Scan(&users)
//
//	// SELECT * FROM `general_users` INTERSECT SELECT * FROM `admin_users`
//	db.Table("general_users").Clauses(exclause.NewIntersect(db.Table("admin_users"))).Scan(&users)
//
//	// SELECT * FROM `general_users` INTERSECT ALL SELECT * FROM `admin_users`
//	db.Table("general_users").Clauses(exclause.NewIntersect("ALL ?", db.Table("admin_users"))).Scan(&users)
func NewIntersect(query interface{}, args ...interface{}) Intersect {
	switch v := query.(type) {
	case *gorm.DB:
		return Intersect{
			Statements: []clause.Expression{Subquery{DB: v}},
		}
	case string:
		return Intersect{
			Statements: []clause.Expression{clause.Expr{SQL: v, Vars: args}},
		}
	}

	return Intersect{}
}
