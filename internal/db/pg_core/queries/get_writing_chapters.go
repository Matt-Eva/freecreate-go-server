package pg_core_queries

import (
	"context"
	"freecreate/internal/config"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetWritingChapters(ctx context.Context, writingId int64, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries)([]pg_core_types.Chapter, *api_error.Error){
	var chapters []pg_core_types.Chapter

	query := pgCoreQueries.GetWritingChapters()

	args := pgx.NamedArgs{
		"writing_id": writingId,
	}

	queryResults, queryErr := pgCore.Query(ctx, query, args)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code: http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error: queryErr,
		}

		return chapters, apiErr
	}

	for queryResults.Next(){
		var chapter pg_core_types.Chapter

		scanErr := queryResults.Scan(&chapter)
		if scanErr != nil {
			logger.Log(scanErr)

			apiErr := &api_error.Error{
				Code: http.StatusInternalServerError,
				Message: api_error.InteralServerErrorMessage,
				Error: scanErr,
			}

			return chapters, apiErr
		}

		chapters = append(chapters, chapter)
	}
 
	return chapters, nil
}