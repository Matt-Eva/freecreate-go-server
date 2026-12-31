package pg_core_queries

import (
	"context"
	"fmt"
	"freecreate/internal/config"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetBrowseResults(ctx context.Context, params pg_core_types.GetBrowseParams, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) ([]pg_core_types.BrowseCardContent, *api_error.Error) {
	var browseCardContent []pg_core_types.BrowseCardContent

	rankQuery := pgCoreQueries.GetBrowseResultsByRank()

	fmt.Println(params.WritingType)

	rankQueryArgs := pgx.NamedArgs{
		"writing_type":  params.WritingType,
		// "writing_topics": params.WritingTopics,
	}

	var rankResults []pg_core_types.BrowseCardContent

	rankQueryResults, rankQueryErr := pgCore.Query(ctx, rankQuery, rankQueryArgs)
	if rankQueryErr != nil {
		logger.Log(rankQueryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   rankQueryErr,
		}

		return browseCardContent, apiErr
	}

	for rankQueryResults.Next() {
		var queryResult pg_core_types.BrowseCardContent

		scanErr := rankQueryResults.Scan(&queryResult)
		if scanErr != nil {
			logger.Log(scanErr)

			apiErr := &api_error.Error{
				Code:    http.StatusInternalServerError,
				Message: api_error.InteralServerErrorMessage,
				Error:   scanErr,
			}

			return browseCardContent, apiErr
		}

		rankResults = append(rankResults, queryResult)
	}

	browseCardContent = append(browseCardContent, rankResults...)

	fmt.Println(browseCardContent)

	return browseCardContent, nil
}
