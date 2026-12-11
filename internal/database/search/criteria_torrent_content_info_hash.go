package search

import (
	"github.com/0xHO/dhtcrawler/internal/database/query"
	"github.com/0xHO/dhtcrawler/internal/model"
	"github.com/0xHO/dhtcrawler/internal/protocol"
)

func TorrentContentInfoHashCriteria(infoHashes ...protocol.ID) query.Criteria {
	return infoHashCriteria(model.TableNameTorrentContent, infoHashes...)
}
