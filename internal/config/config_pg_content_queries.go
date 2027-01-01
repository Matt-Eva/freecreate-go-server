package config

import (
	"freecreate/internal/lib/logger"
	"os"
	"path/filepath"
)

type PgContentQueries struct {
	createChapterContent  string
	getJsonChapterContent string
	getMyJsonChapterContent string
	updateChapterContent  string
}

func (q PgContentQueries) CreateChapterContent() string {
	return q.createChapterContent
}

func (q PgContentQueries) GetJsonChapterContent() string {
	return q.getJsonChapterContent
}

func (q PgContentQueries) GetMyJsonChapterContent() string {
	return q.getMyJsonChapterContent
}

func (q PgContentQueries) UpdateChapterContent() string {
	return q.updateChapterContent
}

func ConfigPgContentQueries() (PgContentQueries, error) {
	q := PgContentQueries{}

	createChapterContent, createChapterContentError := os.ReadFile(filepath.Join("./internal/db/pg_content/query_files", "create_chapter_content.sql"))
	if createChapterContentError != nil {
		logger.Log(createChapterContentError)
		return q, createChapterContentError
	}
	q.createChapterContent = string(createChapterContent)

	getJsonChapterContent, getJsonChapterContentError := os.ReadFile(filepath.Join("./internal/db/pg_content/query_files", "get_json_chapter_content.sql"))
	if getJsonChapterContentError != nil {
		logger.Log(getJsonChapterContentError)
		return q, getJsonChapterContentError
	}
	q.getJsonChapterContent = string(getJsonChapterContent)

	getMyJsonChapterContent, getMyJsonChapterContentError := os.ReadFile(filepath.Join("./internal/db/pg_content/query_files", "get_json_chapter_content.sql"))
	if getMyJsonChapterContentError != nil {
		logger.Log(getMyJsonChapterContentError)
		return q, getMyJsonChapterContentError
	}
	q.getMyJsonChapterContent = string(getMyJsonChapterContent)

	updateChapterContent, updateChapterContentError := os.ReadFile(filepath.Join("./internal/db/pg_content/query_files", "update_chapter_content.sql"))
	if updateChapterContentError != nil {
		logger.Log(updateChapterContentError)
		return q, updateChapterContentError
	}
	q.updateChapterContent = string(updateChapterContent)

	return q, nil
}
