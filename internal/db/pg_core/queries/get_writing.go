package pg_core_queries

import (
	"context"
	"freecreate/internal/config"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetWriting(ctx context.Context, writingUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries)(pg_core_types.Writing, *api_error.Error){

	var writing pg_core_types.Writing

	query := pgCoreQueries.GetWriting()

	args := pgx.NamedArgs{
		"uuid": writingUuid,
	}

	queryErr := pgCore.QueryRow(ctx, query, args).Scan(&writing)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code: http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error: queryErr,
		}

		return writing, apiErr
	}
	
	return writing, nil
}