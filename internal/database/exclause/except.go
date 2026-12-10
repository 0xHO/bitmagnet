package exclause

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Except is the EXCEPT set operation.
//
// MySQL implements EXCEPT natively since 8.0.31, so the clause is emitted as a
// plain set operator, exactly as it was on PostgreSQL:
//
//	SELECT * FROM `general_users` EXCEPT SELECT * FROM `admin_users`
//
// The clause is registered before the ORDER BY clause, so the left hand side
// of the operation is the whole outer query (including its WHERE, GROUP BY and
// HAVING clauses), and the ORDER BY / LIMIT clauses that follow apply to the
// result of the set operation - the same semantics as in PostgreSQL.
//
// Note that MySQL 8.0.30 and older do not support the operator at all; the
// minimum supported server version for this clause is MySQL 8.0.31.
type Except struct {
	Statements []clause.Expression
}

// Name except clause name
func (Except) Name() string {
	return "EXCEPT"
}

// Build build except clause
func (except Except) Build(builder clause.Builder) {
	for index, statement := range except.Statements {
		if index != 0 {
			if _, err := builder.WriteString(" EXCEPT "); err != nil {
				panic(err)
			}
		}

		statement.Build(builder)
	}
}

// MergeClause merge Except clauses
func (except Except) MergeClause(mergeClause *clause.Clause) {
	if u, ok := mergeClause.Expression.(Except); ok {
		statements := make([]clause.Expression, len(u.Statements)+len(except.Statements))
		copy(statements, u.Statements)
		copy(statements[len(u.Statements):], except.Statements)
		except.Statements = statements
	}

	mergeClause.Expression = except
}

// NewExcept is easy to create new Except
//
//	// examples
//	// SELECT * FROM `general_users` EXCEPT SELECT * FROM `admin_users`
//	db.Table("general_users").Clauses(exclause.NewExcept("SELECT * FROM `admin_users`")).Scan(&users)
//
//	// SELECT * FROM `general_users` EXCEPT SELECT * FROM `admin_users`
//	db.Table("general_users").Clauses(exclause.NewExcept(db.Table("admin_users"))).Scan(&users)
//
//	// SELECT * FROM `general_users` EXCEPT ALL SELECT * FROM `admin_users`
//	db.Table("general_users").Clauses(exclause.NewExcept("ALL ?", db.Table("admin_users"))).Scan(&users)
func NewExcept(query interface{}, args ...interface{}) Except {
	switch v := query.(type) {
	case *gorm.DB:
		return Except{
			Statements: []clause.Expression{Subquery{DB: v}},
		}
	case string:
		return Except{
			Statements: []clause.Expression{clause.Expr{SQL: v, Vars: args}},
		}
	}

	return Except{}
}
