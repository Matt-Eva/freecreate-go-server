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

func PublishWriting(ctx context.Context, userId int64, writingUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) (bool, bool, time.Time, int64, *api_error.Error) {
	var published bool
	var published_before bool
	var updated_at time.Time
	var id int64

	query := pgCoreQueries.PublishWriting()

	args := pgx.NamedArgs{
		"user_id": userId,
		"uuid":    writingUuid,
	}

	queryErr := pgCore.QueryRow(ctx, query, args).Scan(&published, &published_before, &updated_at, &id)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   queryErr,
		}

		return published, published_before, updated_at, id, apiErr
	}

	return published, published_before, updated_at, id, nil
}
