package pg_content_queries

import (
	"errors"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func selectContentDb(dbNumber int, pgContentPools config.PgContentPools) (*pgxpool.Pool, *api_error.Error) {
	var contentDb *pgxpool.Pool

	switch dbNumber {
	case 1:
		contentDb = pgContentPools.PgContentOne
	default:
		err := errors.New("that is not a valid database number")
		logger.Log(err)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   err,
		}

		return contentDb, apiErr
	}

	return contentDb, nil
}
