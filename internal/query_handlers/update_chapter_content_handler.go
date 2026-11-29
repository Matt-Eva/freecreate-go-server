package query_handlers

import (
	"context"
	"freecreate/internal/config"
	pg_content_queries "freecreate/internal/db/pg_content/queries"
	pg_content_types "freecreate/internal/db/pg_content/types"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HandleUpdateChapterContent(ctx context.Context, userId int64, chapterUuid uuid.UUID, contentDb int, jsonContent map[string]any, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries) (pg_content_types.JsonChapterContent, *api_error.Error) {
	var jsonChapterContent pg_content_types.JsonChapterContent

	userUuid, userUuidErr := pg_core_queries.GetUserUuid(ctx, pgCore, pgCoreQueries, userId)
	if userUuidErr != nil {
		return jsonChapterContent, userUuidErr
	}

	params := pg_content_types.UpdateJsonChapterContentParams{
		UserUuid:    userUuid,
		ChapterUuid: chapterUuid,
		ContentDb:   contentDb,
		JsonContent: jsonContent,
	}

	jsonChapterContent, updateChapterErr := pg_content_queries.UpdateChapterContent(ctx, pgContentPools, pgContentQueries, params)
	if updateChapterErr != nil {
		return jsonChapterContent, updateChapterErr
	}

	return jsonChapterContent, nil
}
