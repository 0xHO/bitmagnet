package fts

import (
	"strings"
)

// MySQLSearch is the InnoDB FULLTEXT compilation of a DHTCrawler app query
// string (the same dialect accepted by AppQueryToTsquery). Clauses are a
// disjunctive normal form: disjuncts joined in SQL with OR, each disjunct
// matched by one BOOLEAN MODE MATCH so the fulltext index stays usable (two
// MATCH() combined with SQL OR would degrade to a table scan). InnoDB cannot
// represent Postgres tsquery exactly: negation of a phrase and proximity are
// approximated (see FilterSQL/RankSQL), which is the accepted "near parity"
// tradeoff for supporting MySQL-family engines.
type MySQLSearch struct {
	Clauses []MySQLClause
}

// MySQLClause is one conjunction of the DNF.
type MySQLClause struct {
	// Positive is the BOOLEAN MODE string for the main MATCH, with every
	// required lexeme as `+word` (or `+word*` for a prefix search) and every
	// forbidden single word as `-word` in the same string.
	Positive string
	// Negative is the string for `NOT MATCH(tsv) AGAINST(Negative IN BOOLEAN
	// MODE)` when the clause has no required term at all (InnoDB treats plain
	// `dog cat` in BOOLEAN MODE as OR, so NOT MATCH excludes any of them).
	Negative string
	// Ranking is the NATURAL LANGUAGE MODE string used for relevance scoring;
	// phrase quoting and wildcards are stripped because natural mode ignores
	// them.
	Ranking string
	// NotPhrases are phrases that must not appear, e.g. `"the matrix"` (with
	// quotes); InnoDB boolean mode cannot negate a phrase term, so each becomes
	// an extra `AND NOT MATCH(tsv) AGAINST(? IN BOOLEAN MODE)` condition.
	NotPhrases []string
}

// AppQueryToMySQLSearch compiles an app query string into MySQLSearch. It
// reuses the token reader of AppQueryToTsquery and mirrors its grammar: bare
// terms are implicitly ANDed, `|` is OR, `&` is AND, `.` (followed-by) is
// treated as adjacency, `!` negates the following atom, quoted strings are
// phrases and `word*` is a prefix search. Negation is pushed down to atoms
// (De Morgan) so the result can be written in DNF.
func AppQueryToMySQLSearch(str string) MySQLSearch {
	l := queryLexer{newLexer(str)}

	var tokens []TokenValue

	for {
		token, ok := l.readQueryToken()
		if !ok {
			break
		}

		tokens = append(tokens, token)
	}

	root := parseMySQLQuery(tokens, 0)
	if root == nil {
		return MySQLSearch{}
	}

	return buildMySQLSearch(root.dnf())
}

// node is the parsed app query tree; dnf() converts it to a [][]queryLiteral
// (outer slice = OR, inner slice = AND).
type node interface {
	dnf() [][]queryLiteral
}

type queryLiteral struct {
	// boolean is one term of the BOOLEAN MODE string (e.g. `+matrix`, `+matrix*`,
	// `"the matrix"`, `-dog`, `"dog cat"`); neg is whether it arrived under a
	// `!`.
	boolean string
	// ranking is the lexeme(s) in natural form (no operators, no quotes, no
	// trailing wildcard), space joined.
	ranking string
	// phrase is true for quoted/adjacent-word phrases; negated phrases cannot be
	// expressed as a boolean-mode term and become NOT MATCH conditions.
	phrase bool
	neg    bool
}

type orNode struct {
	nodes []node
}

type andNode struct {
	nodes []node
}

type notNode struct {
	child node
}

type literalNode struct {
	lit queryLiteral
}

func (n literalNode) dnf() [][]queryLiteral { return [][]queryLiteral{{n.lit}} }

func (n orNode) dnf() [][]queryLiteral {
	var out [][]queryLiteral

	for _, child := range n.nodes {
		out = append(out, child.dnf()...)
	}

	return out
}

func (n andNode) dnf() [][]queryLiteral {
	var out [][]queryLiteral

	for _, child := range n.nodes {
		groups := child.dnf()
		if out == nil {
			out = groups

			continue
		}

		var next [][]queryLiteral

		for _, existing := range out {
			for _, group := range groups {
				merged := make([]queryLiteral, 0, len(existing)+len(group))
				merged = append(merged, existing...)
				merged = append(merged, group...)
				next = append(next, merged)
			}
		}

		out = next
	}

	return out
}

func (n notNode) dnf() [][]queryLiteral {
	switch child := n.child.(type) {
	case literalNode:
		lit := child.lit
		lit.neg = !lit.neg

		return [][]queryLiteral{{lit}}
	case orNode:
		// ! (a | b) = !a & !b
		var nodes []node

		for _, g := range child.nodes {
			nodes = append(nodes, notNode{g})
		}

		return andNode{nodes}.dnf()
	case andNode:
		// ! (a & b) = !a | !b
		var nodes []node

		for _, g := range child.nodes {
			nodes = append(nodes, notNode{g})
		}

		return orNode{nodes}.dnf()
	case notNode:
		return child.dnf()
	}

	return nil
}

// parseMySQLQuery is a recursive-descent parse of the token stream produced by
// readQueryToken. Precedence (low to high): OR, AND (including implicit
// adjacency and `.` followed-by), unary `!`.
func parseMySQLQuery(tokens []TokenValue, depth int) node {
	if depth > 64 {
		return nil
	}

	p := &mySQLParser{tokens: tokens}
	n := p.parseOr()

	if n == nil {
		return nil
	}

	return n
}

type mySQLParser struct {
	tokens []TokenValue
	i      int
}

func (p *mySQLParser) parseOr() node {
	left := p.parseAnd()

	for p.i < len(p.tokens) {
		if tok := p.tokens[p.i]; tok.Token == TokenOperator && tok.Value == string(OperatorOr) {
			p.i++

			right := p.parseAnd()
			if right == nil {
				continue
			}

			if left == nil {
				left = right

				continue
			}

			if or, ok := left.(orNode); ok {
				or.nodes = append(or.nodes, right)
			} else {
				left = orNode{nodes: []node{left, right}}
			}

			continue
		}

		break
	}

	return left
}

func (p *mySQLParser) parseAnd() node {
	var parts []node

	for p.i < len(p.tokens) {
		tok := p.tokens[p.i]

		switch {
		case tok.Token == TokenOperator && tok.Value == string(OperatorOr):
			// handled by parseOr
			if len(parts) == 0 {
				return nil
			}

			return andNodeOrNil(parts)
		case tok.Token == TokenOperator && tok.Value == string(OperatorAnd):
			p.i++

			right := p.parseUnary()
			if right != nil {
				parts = append(parts, right)
			}

			continue
		case tok.Token == TokenOperator && tok.Value == string(OperatorFollowedBy):
			// Postgres `<~`/`<->` proximity is approximated as adjacency (plain
			// AND); see the package comment on the accepted parity tradeoff.
			p.i++

			continue
		case tok.Token == TokenNegation || tok.Token == TokenPhrase ||
			tok.Token == TokenQuoted || tok.Token == TokenOpenParens:
			n := p.parseUnary()
			if n != nil {
				parts = append(parts, n)
			}

			continue
		default:
			// stray operator/wildcard token at this position; skip
			p.i++
		}
	}

	return andNodeOrNil(parts)
}

func andNodeOrNil(parts []node) node {
	switch len(parts) {
	case 0:
		return nil
	case 1:
		return parts[0]
	default:
		return andNode{nodes: parts}
	}
}

func (p *mySQLParser) parseUnary() node {
	if p.i >= len(p.tokens) {
		return nil
	}

	tok := p.tokens[p.i]

	switch tok.Token {
	case TokenNegation:
		p.i++

		child := p.parseUnary()
		if child == nil {
			return nil
		}

		return notNode{child}
	case TokenOpenParens:
		return p.parseParens()
	case TokenPhrase, TokenQuoted:
		return p.parseWords()
	default:
		// stray token
		p.i++

		return nil
	}
}

// parseParens consumes a balanced paren group and parses its contents at the
// same OR precedence.
func (p *mySQLParser) parseParens() node {
	p.i++ // consume '('
	start := p.i
	depth := 1
	end := len(p.tokens)

	for j := p.i; j < len(p.tokens); j++ {
		switch p.tokens[j].Token {
		case TokenOpenParens:
			depth++
		case TokenCloseParens:
			depth--

			if depth == 0 {
				end = j

				break
			}
		}
	}

	if end == len(p.tokens) {
		// unbalanced; consume to end
		p.i = len(p.tokens)
	} else {
		p.i = end + 1 // consume ')'
	}

	inner := parseMySQLQuery(p.tokens[start:end], 1)

	if inner == nil {
		return nil
	}

	return inner
}

// parseWords turns a TokenPhrase/TokenQuoted token into a literal. The stored
// tsv column is the flat token stream produced by TokenizeFlat, so a boolean
// phrase is the space-joined group in quotes and the ranking string is the
// same words without quotes.
func (p *mySQLParser) parseWords() node {
	tok := p.tokens[p.i]
	p.i++

	var words []string

	switch tok.Token {
	case TokenQuoted:
		words = TokenizeFlat(tok.Value)
	case TokenPhrase:
		// take the first word group (a Tokenize group is already adjacency AND)
		for _, group := range Tokenize(tok.Value) {
			if len(group) > 0 {
				words = group

				break
			}
		}

		if len(words) == 0 {
			return nil
		}
	}

	if len(words) == 0 {
		return nil
	}

	boolean := `"` + strings.Join(words, " ") + `"`
	if len(words) == 1 {
		boolean = words[0]
	}

	// check trailing wildcard
	wildcard := false

	if p.i < len(p.tokens) && p.tokens[p.i].Token == TokenWildcard {
		wildcard = true
		p.i++
	}

	if wildcard && len(words) == 1 {
		boolean = words[0] + "*"
	}

	return literalNode{lit: queryLiteral{
		boolean: boolean,
		ranking: strings.Join(words, " "),
		phrase:  len(words) > 1,
	}}
}

// buildMySQLSearch turns DNF groups into MySQLClauses.
func buildMySQLSearch(groups [][]queryLiteral) MySQLSearch {
	s := MySQLSearch{}

	for _, group := range groups {
		var positiveTerms, negativeTerms, rankingTerms, negativeRanking []string

		var notPhrases []string

		for _, lit := range group {
			if lit.neg {
				if lit.phrase {
					notPhrases = append(notPhrases, lit.boolean)
				} else {
					negativeTerms = append(negativeTerms, "-"+lit.boolean)
					negativeRanking = append(negativeRanking, lit.ranking)
				}

				continue
			}

			if lit.phrase {
				positiveTerms = append(positiveTerms, lit.boolean)
			} else {
				positiveTerms = append(positiveTerms, "+"+lit.boolean)
			}

			rankingTerms = append(rankingTerms, lit.ranking)
		}

		clause := MySQLClause{NotPhrases: notPhrases}
		if len(positiveTerms) > 0 {
			clause.Positive = strings.Join(append(positiveTerms, negativeTerms...), " ")
			clause.Ranking = strings.Join(rankingTerms, " ")
		} else {
			// pure negation clause: NOT MATCH on the negative words (a single
			// MATCH stays index-usable); negated phrases handled via notPhrases
			negated := make([]string, 0, len(negativeRanking))
			negated = append(negated, negativeRanking...)
			clause.Negative = strings.Join(negated, " ")
		}

		if clause.Positive == "" && clause.Negative == "" && len(notPhrases) == 0 {
			continue
		}

		s.Clauses = append(s.Clauses, clause)
	}

	return s
}

// IsZero reports whether there is nothing to filter on.
func (s MySQLSearch) IsZero() bool { return len(s.Clauses) == 0 }

// FilterSQL returns the WHERE condition for the given fulltext column. Each
// disjunct is `(MATCH(tsv) AGAINST(? IN BOOLEAN MODE)` with optional `AND NOT
// MATCH(tsv) AGAINST(? IN BOOLEAN MODE)` for negated phrases, or, for a pure
// negation clause, `NOT MATCH(tsv) AGAINST(? IN BOOLEAN MODE)`; disjuncts are
// joined with OR and the whole result is wrapped in parentheses so it can be
// ANDed with other conditions. Args are the parameter values in the same
// order as the ? placeholders.
func (s MySQLSearch) FilterSQL(column string) (string, []interface{}) {
	var sql strings.Builder

	var args []interface{}

	for i, clause := range s.Clauses {
		if i > 0 {
			writeString(&sql, " OR ")
		}

		writeString(&sql, "(")

		switch {
		case clause.Positive != "":
			writeString(&sql, "MATCH(")
			writeString(&sql, column)
			writeString(&sql, ") AGAINST(? IN BOOLEAN MODE)")

			args = append(args, clause.Positive)
		case clause.Negative != "":
			writeString(&sql, "NOT MATCH(")
			writeString(&sql, column)
			writeString(&sql, ") AGAINST(? IN BOOLEAN MODE)")

			args = append(args, clause.Negative)
		}

		for _, phrase := range clause.NotPhrases {
			if clause.Positive != "" || clause.Negative != "" {
				writeString(&sql, " AND ")
			}

			writeString(&sql, "NOT MATCH(")
			writeString(&sql, column)
			writeString(&sql, ") AGAINST(? IN BOOLEAN MODE)")

			args = append(args, phrase)
		}

		writeString(&sql, ")")
	}

	if sql.Len() == 0 {
		return "", nil
	}

	return "(" + sql.String() + ")", args
}

// RankSQL returns the relevance-score expression for the given column: one
// MATCH against the clause's ranking string in NATURAL LANGUAGE MODE per
// disjunct, combined with GREATEST (verified supported in nested GROUP BY
// POC); a clause with no positive term scores 0.
func (s MySQLSearch) RankSQL(column string) (string, []interface{}) {
	exprs := make([]string, 0, len(s.Clauses))
	args := make([]interface{}, 0, len(s.Clauses))

	for _, clause := range s.Clauses {
		if clause.Ranking == "" {
			exprs = append(exprs, "0")

			continue
		}

		exprs = append(exprs, "MATCH("+column+") AGAINST(? IN NATURAL LANGUAGE MODE)")
		args = append(args, clause.Ranking)
	}

	if len(args) == 0 {
		// keep the original nil-slice semantics for clauses without a ranking term
		args = nil
	}

	switch len(exprs) {
	case 0:
		return "0", nil
	case 1:
		return exprs[0], args
	default:
		return "GREATEST(" + strings.Join(exprs, ", ") + ")", args
	}
}

// writeString appends s to b. strings.Builder never fails, so the returned
// error is deliberately ignored.
func writeString(b *strings.Builder, s string) {
	_, _ = b.WriteString(s)
}
