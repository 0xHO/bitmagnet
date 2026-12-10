package fts_test

import (
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/database/fts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tsvector is stored in MySQL as a plain, space-separated lexeme sequence
// (fulltext index column maintained by the application); the Postgres
// tsvector literal grammar (`'lex':1A`, weights, labels) is gone. These
// tests pin the plaintext contract.

func TestParseTsvector(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		wantTsv fts.Tsvector
		wantStr string
	}{
		{
			input:   "the matrix movie",
			wantTsv: fts.Tsvector{"the": {1: 'A'}, "matrix": {2: 'A'}, "movie": {3: 'A'}},
			wantStr: "the matrix movie",
		},
		{
			input:   " 'quoted tokens' movie_2 ",
			wantTsv: fts.Tsvector{"'quoted": {1: 'A'}, "tokens'": {2: 'A'}, "movie_2": {3: 'A'}},
			wantStr: "'quoted tokens' movie_2",
		},
		{
			input:   "",
			wantTsv: fts.Tsvector{},
			wantStr: "",
		},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			got, err := fts.ParseTsvector(test.input)

			require.NoError(t, err)
			assert.Equal(t, test.wantTsv, got)
			assert.Equal(t, test.wantStr, got.String())
		})
	}
}

func TestTsvectorRoundTrip(t *testing.T) {
	t.Parallel()

	tsv := fts.Tsvector{}
	tsv.AddText("the matrix", fts.TsvectorWeightA)
	tsv.AddText("movie", fts.TsvectorWeightB)

	// Weights are not persisted to the fulltext column (InnoDB has no
	// tsvector weights); the round trip normalises everything to plain
	// lexemes in position order.
	assert.Equal(t, "the matrix movie", tsv.String())

	parsed, err := fts.ParseTsvector(tsv.String())
	require.NoError(t, err)
	assert.Equal(t, fts.Tsvector{
		"the":    {1: 'A'},
		"matrix": {2: 'A'},
		"movie":  {3: 'A'},
	}, parsed)
}

func TestScanAndValue(t *testing.T) {
	t.Parallel()

	// MySQL drivers return longtext columns as []byte; string covers the
	// hand-built/ORM-constructed path.
	fromBytes := fts.Tsvector{}
	require.NoError(t, fromBytes.Scan([]byte("the matrix movie")))
	assert.Equal(t, fts.Tsvector{"the": {1: 'A'}, "matrix": {2: 'A'}, "movie": {3: 'A'}}, fromBytes)

	fromString := fts.Tsvector{}
	require.NoError(t, fromString.Scan("the matrix movie"))
	assert.Equal(t, fts.Tsvector{"the": {1: 'A'}, "matrix": {2: 'A'}, "movie": {3: 'A'}}, fromString)

	val, err := fromString.Value()
	require.NoError(t, err)
	assert.Equal(t, "the matrix movie", val)

	var nilTsv fts.Tsvector

	nullVal, err := fts.Tsvector{}.Value()
	require.NoError(t, err)

	_ = nullVal
	_ = nilTsv
}

func TestGormDataType(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "longtext", fts.Tsvector{}.GormDataType())
}
