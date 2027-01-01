package query_handlers

import (
	"context"
	"freecreate/internal/config"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HandlePublishWriting(ctx context.Context, userId int64, writingUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) (bool, *api_error.Error) {

	published, _, _, _, publishErr := pg_core_queries.PublishWriting(ctx, userId, writingUuid, pgCore, pgCoreQueries)
	if publishErr != nil {
		return published, publishErr
	}

	// if publishedBefore == false {
	// 	pg_core_queries.UpdateWritingLastPublished(ctx, userId, writingId, updatedAt, pgCore, pgCoreQueries)
	// }

	return published, nil
}
