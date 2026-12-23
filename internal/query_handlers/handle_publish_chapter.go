package query_handlers

import (
	"context"
	"fmt"
	"freecreate/internal/config"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HandlePublishChapter(ctx context.Context, userId int64, chapterUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries)(bool, *api_error.Error){

	published, publishedBefore, publishErr := pg_core_queries.PublishChapter(ctx, userId, chapterUuid, pgCore, pgCoreQueries)
	if publishErr != nil {
		return published, publishErr
	}

	if publishedBefore == false {
		_, writing_id, updated_at, err := pg_core_queries.UpdateChapterPublishedBefore(ctx, userId, chapterUuid, pgCore, pgCoreQueries)
		if err != nil {
			return published, err
		}

		lastPublished, lastPublishedErr := pg_core_queries.UpdateWritingLastPublished(ctx, userId, writing_id, updated_at, pgCore, pgCoreQueries)
		if lastPublishedErr != nil {
			return published, lastPublishedErr
		}

		fmt.Println(lastPublished)
	} 

	return published, nil
}