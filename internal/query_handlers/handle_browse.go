package query_handlers

import (
	"context"
	"freecreate/internal/config"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"

	"github.com/jackc/pgx/v5/pgxpool"
)

func HandleBrowse(ctx context.Context, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries, writingType string) ([]BrowseResults, *api_error.Error) {

	var browseResults []BrowseResults

	switch writingType {
	case "fiction":

	case "essays-blogs":

	case "poetry":

	case "memoir":
	case "short-stories":
	case "novelettes":
	case "novellas":
	case "novels":
	default:
		writingTypes := []string{"Fiction", "Essay", "Blog", "Poetry", "Memoir", "Short Story", "Novelette", "Novella", "Novel"}

		for i := 0; i < len(writingTypes); i++ {
			params := pg_core_types.GetBrowseParams{
				WritingTopics: []string{},
				WritingType:   writingTypes[i],
			}
			queryResults, queryErr := pg_core_queries.GetBrowseResults(ctx, params, pgCore, pgCoreQueries)
			if queryErr != nil {
				return browseResults, queryErr
			}

			results := BrowseResults{
				Type: writingTypes[i],
				Results: queryResults,
			}

			browseResults = append(browseResults, results)
		}
	}

	return browseResults, nil
}
