package file

import (
	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	filesvc "stacktpl/server/internal/service/file"
)

func toFileItem(row filesvc.Row) (v1.FileItem, error) {
	return convert.MapStruct[v1.FileItem](row)
}

func toFileItems(rows []filesvc.Row) ([]v1.FileItem, error) {
	return convert.MapStructs[v1.FileItem](rows)
}

func toFileStats(stats filesvc.Stats) (v1.FileStats, error) {
	return convert.MapStruct[v1.FileStats](stats)
}

func toFilePresign(result *filesvc.PresignResult) (*v1.FilePresignResult, error) {
	return convert.MapStructPtr[v1.FilePresignResult](result)
}

func toFileURL(result *filesvc.URLResult) (*v1.FileURLResult, error) {
	return convert.MapStructPtr[v1.FileURLResult](result)
}

func toFileItemPtr(row *filesvc.Row) (*v1.FileItem, error) {
	return convert.MapStructPtr[v1.FileItem](row)
}
