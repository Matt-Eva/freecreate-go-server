package pg_core_queries

import (
	"context"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func UpdateWritingLastPublished(ctx context.Context, userId int64, writingId int64, lastPublished time.Time, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) (time.Time, *api_error.Error) {
	var last_published time.Time

	query := pgCoreQueries.UpdateWritingLastPublished()

	args := pgx.NamedArgs{
		"last_published": lastPublished,
		"user_id":        userId,
		"writing_id":     writingId,
	}

	queryErr := pgCore.QueryRow(ctx, query, args).Scan(&last_published)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   queryErr,
		}

		return last_published, apiErr
	}

	return last_published, nil
}
