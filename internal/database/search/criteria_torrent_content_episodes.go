package search

import (
	"fmt"
	"strings"

	"github.com/bitmagnet-io/bitmagnet/internal/database/query"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
)

// seasonPath returns the MySQL JSON path pointing at the object of the given
// season, e.g. `$."1"`.
//
// The PostgreSQL implementation used the jsonb path operator `#>` with a path
// like `{1}`, which selects the value of the top level key "1"; MySQL's
// JSON_EXTRACT expects a JSON path expression instead.
func seasonPath(season int) string {
	return fmt.Sprintf(`$."%d"`, season)
}

func TorrentContentEpisodesCriteria(episodes model.Episodes) query.Criteria {
	return query.GenCriteria(func(query.DBContext) (query.Criteria, error) {
		and := make([]query.Criteria, 0, len(episodes))

		for _, s := range episodes.SeasonEntries() {
			if len(s.Episodes) == 0 {
				// PostgreSQL: torrent_contents.episodes #> '{1}' = '{}'::jsonb
				// MySQL:     JSON_EXTRACT(torrent_contents.episodes, '$."1"')
				//            = JSON_OBJECT()
				and = append(and, query.DBCriteria{
					SQL:  "JSON_EXTRACT(torrent_contents.episodes, ?) = JSON_OBJECT()",
					Args: []interface{}{seasonPath(s.Season)},
				})
			} else {
				keyParts := make([]string, 0, len(s.Episodes))
				for _, e := range s.Episodes {
					keyParts = append(keyParts, fmt.Sprintf("\"%d\":{}", e))
				}

				// PostgreSQL: torrent_contents.episodes #> '{1}' @> '{"2":{},"3":{}}'::jsonb
				// MySQL:     JSON_CONTAINS(
				//            JSON_EXTRACT(torrent_contents.episodes, '$."1"'), '{"2":{},"3":{}}')
				and = append(and, query.DBCriteria{
					SQL:  "JSON_CONTAINS(JSON_EXTRACT(torrent_contents.episodes, ?), ?)",
					Args: []interface{}{seasonPath(s.Season), "{" + strings.Join(keyParts, ",") + "}"},
				})
			}
		}

		return query.AndCriteria{
			Criteria: and,
		}, nil
	})
}
