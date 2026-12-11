package search

import (
	"github.com/0xHO/dhtcrawler/internal/database/query"
	"github.com/0xHO/dhtcrawler/internal/model"
)

func TorrentFileTypeCriteria(fileTypes ...model.FileType) query.Criteria {
	var extensions []string
	for _, fileType := range fileTypes {
		extensions = append(extensions, fileType.Extensions()...)
	}

	return TorrentFileExtensionCriteria(extensions...)
}
