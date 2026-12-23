package pg_core_queries

import (
	"context"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func UpdateChapterPublishedBefore(ctx context.Context, userId int64, chapterUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) (bool, int64, time.Time, *api_error.Error) {
	var published_before bool
	var writing_id int64
	var updated_at time.Time

	query := pgCoreQueries.UpdateChapterPublishedBefore()

	args := pgx.NamedArgs{
		"user_id": userId,
		"uuid":    chapterUuid,
	}

	queryErr := pgCore.QueryRow(ctx, query, args).Scan(&published_before, &writing_id, &updated_at)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   queryErr,
		}

		return published_before, writing_id, updated_at, apiErr
	}

	return published_before, writing_id, updated_at, nil
}
