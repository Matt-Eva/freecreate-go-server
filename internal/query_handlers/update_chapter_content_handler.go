package query_handlers

import (
	"context"
	"fmt"
	"freecreate/internal/config"
	pg_content_queries "freecreate/internal/db/pg_content/queries"
	pg_content_types "freecreate/internal/db/pg_content/types"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HandleUpdateChapterContent(ctx context.Context, userId int64, chapterUuid uuid.UUID, contentDb int, jsonContent map[string]any, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries) (map[string]any, *api_error.Error) {
	var jsonChapterContent map[string]any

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

	fmt.Println(params)

	jsonChapterContent, updateChapterErr := pg_content_queries.UpdateChapterContent(ctx, pgContentPools, pgContentQueries, params)
	if updateChapterErr != nil {
		return jsonChapterContent, updateChapterErr
	}

	return jsonChapterContent, nil
}
