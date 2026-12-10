package dao

import (
	"database/sql"
	"encoding/json"
	"strconv"

	"gorm.io/gorm"
)

func ToSQL(db *gorm.DB) string {
	return db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Find(&[]interface{}{})
	})
}

type BudgetedCountResult struct {
	Count          int64
	Cost           float64
	BudgetExceeded bool
}

// budgetedCount implements the budgeted count for MySQL.
//
// Semantic difference vs. the original PostgreSQL implementation:
// The PostgreSQL version called a plpgsql helper function `budgeted_count(query, budget)` that ran
// `EXPLAIN (FORMAT JSON) <query>`, compared the plan's "Total Cost" against the budget and, if the
// cost was under budget, executed the real COUNT query; otherwise it returned the plan's estimated
// row count with budget_exceeded = true.
//
// MySQL has no equivalent stored function in the schema, so the same logic is implemented here in Go:
//  1. run `EXPLAIN FORMAT=JSON <query>` to obtain the optimizer's estimate;
//  2. compare the estimated cost (query_cost) against the budget;
//  3. if under budget, execute the real COUNT query, otherwise return the estimated row count
//     with budget_exceeded = true.
//
// Note that MySQL's optimizer cost units are not comparable to PostgreSQL's "Total Cost";
// the budget is therefore interpreted as "MySQL optimizer cost units" for MySQL deployments.
// On MySQL < 8.0.18 no cost_info is present in the plan; the estimated row count is then used
// as the cost measure instead.
func budgetedCount(db *gorm.DB, query string, budget float64) (BudgetedCountResult, error) {
	result := BudgetedCountResult{}

	explainJSON, err := explainFormatJSON(db, query)
	if err != nil {
		return result, err
	}

	var plan any
	if err := json.Unmarshal([]byte(explainJSON), &plan); err != nil {
		return result, err
	}

	cost, rows := extractCostAndRows(plan)
	result.Cost = cost

	if budget > 0 && cost > budget {
		result.Count = rows
		result.BudgetExceeded = true

		return result, nil
	}

	if err := db.Raw("SELECT count(*) as count from (" + query + ") t").Row().Scan(&result.Count); err != nil {
		return result, err
	}

	return result, nil
}

// explainFormatJSON runs EXPLAIN FORMAT=JSON for the given SELECT statement and returns the raw
// JSON document as a string.
func explainFormatJSON(db *gorm.DB, query string) (string, error) {
	var explain string

	err := db.Raw("EXPLAIN FORMAT=JSON " + query).Row().Scan(&explain)
	if err != nil {
		return "", err
	}

	return explain, nil
}

// extractCostAndRows pulls the estimated cost and estimated row count out of the parsed plan.
//
// MySQL's JSON EXPLAIN format differs between server versions:
//   - MySQL 8.0.18+ reports "cost_info": {"query_cost": …} on the query block, and
//     "rows_produced_per_scan" / "rows_examined_per_scan" on the individual scans.
//   - Newer servers (and MariaDB-style plans) instead report "estimated_total_cost"
//     and "estimated_rows".
//
// Both shapes are understood here; when no cost information is present at all the
// row estimate is used as the cost measure.
func extractCostAndRows(plan any) (cost float64, rows int64) {
	cost = findCost(plan)
	rows = findRows(plan)

	if cost == 0 {
		// No cost information available: fall back to the row estimate.
		cost = float64(rows)
	}

	return cost, rows
}

func findCost(node any) float64 {
	switch n := node.(type) {
	case map[string]any:
		if costInfo, ok := n["cost_info"].(map[string]any); ok {
			if qc, ok := costInfo["query_cost"]; ok {
				if f, err := strconv.ParseFloat(fmtAny(qc), 64); err == nil {
					return f
				}
			}
		}

		for _, key := range []string{"estimated_total_cost", "query_cost"} {
			if v, ok := n[key]; ok {
				if f, err := strconv.ParseFloat(fmtAny(v), 64); err == nil && f > 0 {
					return f
				}
			}
		}

		for _, v := range n {
			if c := findCost(v); c > 0 {
				return c
			}
		}
	case []any:
		for _, v := range n {
			if c := findCost(v); c > 0 {
				return c
			}
		}
	}

	return 0
}

func findRows(node any) int64 {
	var maxRows int64

	switch n := node.(type) {
	case map[string]any:
		for _, key := range []string{"rows_produced_per_scan", "rows_examined_per_scan", "rows", "estimated_rows"} {
			if v, ok := n[key]; ok {
				if f, err := strconv.ParseFloat(fmtAny(v), 64); err == nil && int64(f) > maxRows {
					maxRows = int64(f)
				}
			}
		}

		for _, v := range n {
			if r := findRows(v); r > maxRows {
				maxRows = r
			}
		}
	case []any:
		for _, v := range n {
			if r := findRows(v); r > maxRows {
				maxRows = r
			}
		}
	}

	return maxRows
}

func fmtAny(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

func BudgetedCount(db *gorm.DB, budget float64) (BudgetedCountResult, error) {
	var row *sql.Row

	q := ToSQL(db)
	if budget > 0 {
		return budgetedCount(db, q, budget)
	}

	row = db.
		Raw("SELECT count(*) as count, 0 as cost, false as budget_exceeded from (" + q + ") t").
		Row()

	result := BudgetedCountResult{}
	err := row.Scan(&result.Count, &result.Cost, &result.BudgetExceeded)

	return result, err
}
