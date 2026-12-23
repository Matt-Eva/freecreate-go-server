package pg_core_queries

import (
	"context"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func PublishChapter(ctx context.Context, userId int64, chapterUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) (bool, bool, *api_error.Error) {
	var published bool
	var published_before bool

	query := pgCoreQueries.PublishChapter()

	args := pgx.NamedArgs{
		"uuid":    chapterUuid,
		"user_id": userId,
	}

	queryErr := pgCore.QueryRow(ctx, query, args).Scan(&published, &published_before)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   queryErr,
		}

		return published, published_before, apiErr
	}

	return published, published_before, nil
}
