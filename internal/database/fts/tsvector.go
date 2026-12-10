package fts

import (
	"context"
	"database/sql/driver"
	"errors"
	"regexp"
	"sort"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TsvectorWeight rune

const (
	TsvectorWeightA TsvectorWeight = 'A'
	TsvectorWeightB TsvectorWeight = 'B'
	TsvectorWeightC TsvectorWeight = 'C'
	TsvectorWeightD TsvectorWeight = 'D'
)

type TsvectorLabel struct {
	Position int
	Weight   TsvectorWeight
}

type Tsvector map[string]map[int]TsvectorWeight

func (v Tsvector) Copy() Tsvector {
	c := Tsvector{}
	for lexeme, labels := range v {
		c[lexeme] = make(map[int]TsvectorWeight)
		for pos, weight := range labels {
			c[lexeme][pos] = weight
		}
	}

	return c
}

// String serializes the vector as a plain, position-ordered token string
// ("the matrix movie"), which is what the InnoDB fulltext parser indexes on
// the tsv longtext column. InnoDB derives token positions from word order and
// has no lexeme weights, so position/weight metadata present in Postgres
// tsvector (kept in the struct for upstream compatibility) is not written
// here.
func (v Tsvector) String() string {
	type occurrence struct {
		position int
		lexeme   string
	}

	occurrences := make([]occurrence, 0, len(v))

	for lexeme, labelsMap := range v {
		for pos := range labelsMap {
			occurrences = append(occurrences, occurrence{position: pos, lexeme: lexeme})
		}
	}

	sort.Slice(occurrences, func(i, j int) bool {
		if occurrences[i].position != occurrences[j].position {
			return occurrences[i].position < occurrences[j].position
		}

		return occurrences[i].lexeme < occurrences[j].lexeme
	})

	parts := make([]string, 0, len(occurrences))
	for _, o := range occurrences {
		parts = append(parts, o.lexeme)
	}

	return strings.Join(parts, " ")
}

// ParseTsvector parses the plain, position-ordered token string stored in the
// MySQL tsv longtext column. Lexeme positions are taken from token order
// (InnoDB derives them the same way); weights are not serialized, so each
// token gets the default weight.
func ParseTsvector(str string) (Tsvector, error) {
	tsv := Tsvector{}

	for i, lexeme := range strings.Fields(strings.TrimSpace(str)) {
		if _, ok := tsv[lexeme]; !ok {
			tsv[lexeme] = make(map[int]TsvectorWeight)
		}

		tsv[lexeme][i+1] = TsvectorWeightA
	}

	return tsv, nil
}

func (v Tsvector) AddText(text string, weight TsvectorWeight) {
	nextPos := 1

	for _, pls := range v {
		for pos := range pls {
			if pos >= nextPos {
				nextPos = pos + 1
			}
		}
	}

	if nextPos > 1 {
		nextPos++
	}

	for _, lexeme := range TokenizeFlat(text) {
		if _, ok := v[lexeme]; !ok {
			v[lexeme] = make(map[int]TsvectorWeight)
		}

		v[lexeme][nextPos] = weight
		nextPos++
	}
}

var nonWordChar = regexp.MustCompile(`\W`)

func quoteLexeme(str string, force bool) string {
	if force || nonWordChar.MatchString(str) {
		str = "'" + strings.ReplaceAll(str, "'", "''") + "'"
	}

	return str
}

func (v *Tsvector) Scan(val interface{}) error {
	if val == nil {
		return nil
	}

	// The MySQL driver returns longtext as []byte.
	var str string
	switch t := val.(type) {
	case string:
		str = t
	case []byte:
		str = string(t)
	default:
		return errors.New("invalid type")
	}

	parsed, err := ParseTsvector(str)
	if err != nil {
		return err
	}

	*v = parsed

	return nil
}

func (v Tsvector) Value() (driver.Value, error) {
	return v.String(), nil
}

func (Tsvector) GormDataType() string {
	return "longtext"
}

func (v Tsvector) GormValue(context.Context, *gorm.DB) clause.Expr {
	return clause.Expr{
		SQL:  "?",
		Vars: []interface{}{v.String()},
	}
}
