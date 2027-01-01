package query_handlers

import (
	"context"
	"freecreate/internal/config"
	pg_content_queries "freecreate/internal/db/pg_content/queries"
	pg_content_types "freecreate/internal/db/pg_content/types"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HandleGetChapter(ctx context.Context, chapterUuid uuid.UUID, writingUuid uuid.UUID, pgCore *pgxpool.Pool, pgContentPools config.PgContentPools, pgCoreQueries config.PgCoreQueries, pgContentQueries config.PgContentQueries)(pg_core_types.Writing, pg_core_types.Chapter, map[string]any, *api_error.Error){
	var writing pg_core_types.Writing
	var chapter pg_core_types.Chapter
	var jsonChapterContent map[string]any

	writing, getWritingErr := pg_core_queries.GetWriting(ctx, writingUuid, pgCore, pgCoreQueries)
	if getWritingErr != nil {
		return writing, chapter, jsonChapterContent, getWritingErr
	}

	chapter, getChapterErr := pg_core_queries.GetChapter(ctx, chapterUuid, pgCore, pgCoreQueries)
	if getChapterErr != nil {
		return writing, chapter, jsonChapterContent, getChapterErr
	}


	getJsonChapterContentParams :=  pg_content_types.GetJsonChapterContentParams{
		ChapterUuid: chapterUuid,
		ContentDB: chapter.ContentDb,
	}

	jsonChapterContent, getJsonChapterContentErr := pg_content_queries.GetJsonChapterContent(ctx, pgContentPools, pgContentQueries, getJsonChapterContentParams)

	return writing, chapter, jsonChapterContent, getJsonChapterContentErr
}