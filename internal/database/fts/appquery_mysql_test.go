package fts

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppQueryToMySQLSearch(t *testing.T) {
	t.Parallel()

	// Expected SQL/args are the calibrated output of the compiler (docs/CONTRACT.md
	// invariants): AND groups render as one BOOLEAN MATCH (indexable); OR splits
	// into `(MATCH..) OR (MATCH..)` groups with GREATEST of NATURAL LANGUAGE
	// matches for ranking. Negated words are folded into the same BOOLEAN string
	// as `-word`; negated-only clauses render `NOT MATCH`; negated multi-word
	// phrases become extra `NOT MATCH` conditions. These tests are regression
	// locks, not semantic re-derivations.
	type want struct {
		filterSQL  string
		filterArgs []string
		rankSQL    string
		rankArgs   []string
	}

	cases := []struct {
		query string
		want  want
	}{
		{query: "", want: want{filterSQL: "", rankSQL: "0"}},
		{
			query: "matrix",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+matrix"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"matrix"},
			},
		},
		{
			query: "the matrix movie",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+the +matrix +movie"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"the matrix movie"},
			},
		},
		{
			query: "the matrix | tron",
			want: want{
				filterSQL: `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)) OR ` +
					`(MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+the +matrix", "+tron"},
				rankSQL: `GREATEST(MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE), ` +
					`MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE))`,
				rankArgs: []string{"the matrix", "tron"},
			},
		},
		{
			query: "!village",
			want: want{
				filterSQL:  `((NOT MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"village"},
				rankSQL:    "0",
			},
		},
		{
			query: "village !hannibal",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+village -hannibal"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"village"},
			},
		},
		{
			query: "big bunny",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+big +bunny"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"big bunny"},
			},
		},
		{
			query: `"big bunny"`,
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{`"big bunny"`},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"big bunny"},
			},
		},
		{
			query: "big bunny*",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+big +bunny*"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"big bunny"},
			},
		},
		{
			query: "!big*",
			want: want{
				filterSQL:  `((NOT MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"big"},
				rankSQL:    "0",
			},
		},
		{
			query: "a (b | c)",
			want: want{
				filterSQL: `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)) OR ` +
					`(MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+a +b", "+a +c"},
				rankSQL: `GREATEST(MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE), ` +
					`MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE))`,
				rankArgs: []string{"a b", "a c"},
			},
		},
		{
			query: "a ! (b | c)",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+a -b -c"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"a"},
			},
		},
		{
			query: "\u706b\u5f71\u5fcd\u8005",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{`"Huo Ying Ren Zhe"`},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"Huo Ying Ren Zhe"},
			},
		},
		{
			query: "the.matrix",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+the +matrix"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"the matrix"},
			},
		},
		{
			// `^2` boost token is dropped by the app query lexer; the trailing
			// number becomes a required term (documented artifact, same as the
			// Postgres path where `2` becomes a lexeme).
			query: "movie^2",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+movie +2"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"movie 2"},
			},
		},
		{
			query: "+movie -trailer",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+movie -trailer"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"movie"},
			},
		},
		{
			query: "-movie",
			want: want{
				filterSQL:  `((NOT MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"movie"},
				rankSQL:    "0",
			},
		},
		{
			query: "!village +movie",
			want: want{
				filterSQL:  `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+movie -village"},
				rankSQL:    `MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE)`,
				rankArgs:   []string{"movie"},
			},
		},
		{
			query: "the matrix (movie | show)",
			want: want{
				filterSQL: `((MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)) OR ` +
					`(MATCH(tc.tsv) AGAINST(? IN BOOLEAN MODE)))`,
				filterArgs: []string{"+the +matrix +movie", "+the +matrix +show"},
				rankSQL: `GREATEST(MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE), ` +
					`MATCH(tc.tsv) AGAINST(? IN NATURAL LANGUAGE MODE))`,
				rankArgs: []string{"the matrix movie", "the matrix show"},
			},
		},
	}

	for _, tt := range cases {
		t.Run(tt.query, func(t *testing.T) {
			t.Parallel()

			ms := AppQueryToMySQLSearch(tt.query)

			filterSQL, filterArgs := ms.FilterSQL("tc.tsv")
			require.Equal(t, tt.want.filterSQL, filterSQL)
			require.Equal(t, tt.want.filterArgs, toStrings(filterArgs))

			rankSQL, rankArgs := ms.RankSQL("tc.tsv")
			require.Equal(t, tt.want.rankSQL, rankSQL)
			require.Equal(t, tt.want.rankArgs, toStrings(rankArgs))

			// args order must line up with `?` occurrence order
			require.Len(t, filterArgs, countBytes([]byte(filterSQL), '?'),
				"filter placeholder/arg count mismatch")
			require.Len(t, rankArgs, countBytes([]byte(rankSQL), '?'),
				"rank placeholder/arg count mismatch")
		})
	}
}

func TestAppQueryToMySQLSearchEmpty(t *testing.T) {
	t.Parallel()

	require.True(t, AppQueryToMySQLSearch("").IsZero())
	fSQL, fArgs := AppQueryToMySQLSearch("").FilterSQL("tc.tsv")
	require.Empty(t, fSQL)
	require.Empty(t, fArgs)

	rSQL, rArgs := AppQueryToMySQLSearch("").RankSQL("tc.tsv")
	require.Equal(t, "0", rSQL)
	require.Empty(t, rArgs)
}

func toStrings(values []any) []string {
	if values == nil {
		return nil
	}

	out := make([]string, len(values))

	for i, v := range values {
		s, _ := v.(string)
		out[i] = s
	}

	return out
}

func countBytes(b []byte, c byte) int {
	n := 0

	for _, x := range b {
		if x == c {
			n++
		}
	}

	return n
}
