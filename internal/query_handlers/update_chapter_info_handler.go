package query_handlers

import (
	"context"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HandleUpdateChapterInfo(ctx context.Context, userId int64, chapterUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) *api_error.Error {
	return nil
}
