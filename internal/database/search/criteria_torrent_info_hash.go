package search

import (
	"fmt"
	"strings"

	"github.com/bitmagnet-io/bitmagnet/internal/database/query"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
)

func TorrentInfoHashCriteria(infoHashes ...protocol.ID) query.Criteria {
	return infoHashCriteria(model.TableNameTorrent, infoHashes...)
}

func infoHashCriteria(table string, infoHashes ...protocol.ID) query.Criteria {
	if len(infoHashes) == 0 {
		return query.DBCriteria{
			SQL: "FALSE",
		}
	}

	// MySQL has no DECODE() function: UNHEX() converts a hex string into the
	// binary value. The hex strings are bound as parameters instead of being
	// interpolated into the SQL.
	placeholders := make([]string, len(infoHashes))
	args := make([]interface{}, len(infoHashes))

	for i, infoHash := range infoHashes {
		placeholders[i] = "UNHEX(?)"
		args[i] = infoHash.String()
	}

	return query.DBCriteria{
		SQL:  fmt.Sprintf("%s.info_hash IN (%s)", table, strings.Join(placeholders, ", ")),
		Args: args,
	}
}
