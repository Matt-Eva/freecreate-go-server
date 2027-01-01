package pg_content_queries

import (
	"context"
	"freecreate/internal/config"
	pg_content_types "freecreate/internal/db/pg_content/types"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func GetMyJsonChapterContent(ctx context.Context, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries, params pg_content_types.GetMyJsonChapterContentParams) (map[string]any, *api_error.Error) {
	var jsonChapterContent map[string]any

	contentDb, contentDbErr := selectContentDb(params.ContentDB, pgContentPools)
	if contentDbErr != nil {
		return jsonChapterContent, contentDbErr
	}

	query := pgContentQueries.GetMyJsonChapterContent()

	args := pgx.NamedArgs{
		"chapter_uuid": params.ChapterUuid,
		"user_uuid":    params.UserUuid,
	}

	queryErr := contentDb.QueryRow(ctx, query, args).Scan(&jsonChapterContent)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   queryErr,
		}

		return jsonChapterContent, apiErr
	}

	return jsonChapterContent, nil
}
