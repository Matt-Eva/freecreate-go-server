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

func UpdateChapterContent(ctx context.Context, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries, params pg_content_types.UpdateJsonChapterContentParams) (pg_content_types.JsonChapterContent, *api_error.Error) {
	var jsonContent pg_content_types.JsonChapterContent

	contentDb, contentDbErr := selectContentDb(params.ContentDb, pgContentPools)
	if contentDbErr != nil {
		return jsonContent, contentDbErr
	}

	query := pgContentQueries.UpdateChapterContent()

	args := pgx.NamedArgs{
		"user_uuid":    params.UserUuid,
		"chapter_uuid": params.ChapterUuid,
		"json_content": params.JsonContent,
	}

	queryErr := contentDb.QueryRow(ctx, query, args).Scan(&jsonContent)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   queryErr,
		}

		return jsonContent, apiErr
	}

	return jsonContent, nil
}
