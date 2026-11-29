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

func HandleGetJsonChapterContent(ctx context.Context, userId int64, chapterUuid uuid.UUID, contentDb int, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries) (pg_content_types.JsonChapterContent, *api_error.Error) {
	var jsonChapterContent pg_content_types.JsonChapterContent

	userUuid, userUuidErr := pg_core_queries.GetUserUuid(ctx, pgCore, pgCoreQueries, userId)
	if userUuidErr != nil {
		return jsonChapterContent, userUuidErr
	}

	jsonChapterContentParams := pg_content_types.GetJsonChapterContentParams{
		ChapterUuid: chapterUuid,
		UserUuid:    userUuid,
		ContentDB:   contentDb,
	}

	jsonChapterContent, jsonChapterContentErr := pg_content_queries.GetJsonChapterContent(ctx, pgContentPools, pgContentQueries, jsonChapterContentParams)
	if jsonChapterContentErr != nil {
		return jsonChapterContent, jsonChapterContentErr
	}

	fmt.Println(jsonChapterContent.JsonContent)

	return jsonChapterContent, nil
}
