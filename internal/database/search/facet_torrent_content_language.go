package search

import (
	"encoding/json"
	"errors"

	"github.com/bitmagnet-io/bitmagnet/internal/database/query"
	"github.com/bitmagnet-io/bitmagnet/internal/maps"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
)

const LanguageFacetKey = "language"

func TorrentContentLanguageFacet(options ...query.FacetOption) query.Facet {
	return torrentContentLanguageFacet{
		FacetConfig: query.NewFacetConfig(
			append([]query.FacetOption{
				query.FacetHasKey(LanguageFacetKey),
				query.FacetHasLabel("Language"),
				query.FacetUsesLogic(model.FacetLogicOr),
				query.FacetTriggersCte(),
			}, options...)...,
		),
	}
}

type torrentContentLanguageFacet struct {
	query.FacetConfig
}

func (torrentContentLanguageFacet) Values(query.FacetContext) (map[string]string, error) {
	languageValues := model.LanguageValues()
	values := make(map[string]string, len(languageValues))

	for _, l := range languageValues {
		values[l.ID()] = l.Name()
	}

	return values, nil
}

func (torrentContentLanguageFacet) Criteria(filter query.FacetFilter) []query.Criteria {
	return []query.Criteria{
		query.GenCriteria(func(query.DBContext) (query.Criteria, error) {
			langs := make([]model.Language, 0, len(filter))
			for _, v := range filter.Values() {
				lang := model.ParseLanguage(v)
				if !lang.Valid {
					return nil, errors.New("invalid language filter specified")
				}
				langs = append(langs, lang.Language)
			}
			if len(langs) == 0 {
				return query.AndCriteria{}, nil
			}
			ids := make([]string, 0, len(langs))
			for _, lang := range langs {
				ids = append(ids, lang.ID())
			}
			// The languages column is a JSON array of language codes.
			//
			// PostgreSQL: torrent_contents.languages ?| array['en','de']
			//              (the jsonb "?|" operator: true if any of the given
			//              strings is an element of the JSON array)
			// MySQL:     JSON_OVERLAPS(torrent_contents.languages, CAST(? AS JSON))
			//              (returns 1 if the two JSON arrays have at least one
			//              element in common)
			arrayJSON, marshalErr := json.Marshal(ids)
			if marshalErr != nil {
				return nil, marshalErr
			}
			return query.RawCriteria{
				Query: "JSON_OVERLAPS(torrent_contents.languages, CAST(? AS JSON))",
				Args:  []interface{}{string(arrayJSON)},
				Joins: maps.NewInsertMap(
					maps.MapEntry[string, struct{}]{Key: model.TableNameTorrentContent},
				),
			}, nil
		}),
	}
}
