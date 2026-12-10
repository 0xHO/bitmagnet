package exclause

import (
	"slices"

	"gorm.io/gorm"
)

// ExtraClausePlugin support plugin that not supported clause by gorm
type ExtraClausePlugin struct{}

// Name return plugin name
func (*ExtraClausePlugin) Name() string {
	return "ExtraClausePlugin"
}

// Initialize register BuildClauses
func (*ExtraClausePlugin) Initialize(db *gorm.DB) error {
	db.Callback().Query().Clauses = merge(db.Callback().Query().Clauses, queryClauses)
	db.Callback().Row().Clauses = merge(db.Callback().Row().Clauses, queryClauses)
	db.Callback().Update().Clauses = merge(db.Callback().Update().Clauses, updateClauses)

	return nil
}

// New create new ExtraClausePlugin
//
//	// example
//	db.Use(extraClausePlugin.New())
func New() *ExtraClausePlugin {
	return &ExtraClausePlugin{}
}

type pluginClause struct {
	name   string
	before string
}

var (
	// queryClauses are the clauses added to the query/row callbacks.
	//
	// The set operation clauses (UNION, INTERSECT, EXCEPT) are inserted after
	// GROUP BY and before ORDER BY, so that the whole outer query is the left
	// hand side of the set operation, and any ORDER BY / LIMIT that follows
	// applies to the result of the set operation. This is the same semantics
	// as in PostgreSQL, and MySQL (8.0.31 and newer) behaves identically.
	queryClauses = []pluginClause{
		{name: "WITH", before: "SELECT"},
		{name: "UNION", before: "ORDER BY"},
		{name: "INTERSECT", before: "ORDER BY"},
		{name: "EXCEPT", before: "ORDER BY"},
	}
	updateClauses = []pluginClause{
		{name: "WITH", before: "UPDATE"},
	}
)

func merge(origin []string, pluginClauses []pluginClause) []string {
	collect := func(target string) []string {
		found := []string{}
		for _, clause := range pluginClauses {
			if clause.before == target {
				found = append(found, clause.name)
			}
		}
		return found
	}
	result := []string{}
	for i := 0; i < len(origin); i++ {
		clause := origin[i]
		appendClauses := collect(clause)
		result = append(result, appendClauses...)
		result = append(result, clause)
	}
	return slices.Compact(result)
}
