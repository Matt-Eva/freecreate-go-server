package pg_content_queries

import (
	"context"
	"fmt"
	"freecreate/internal/config"
	pg_content_types "freecreate/internal/db/pg_content/types"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func UpdateChapterContent(ctx context.Context, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries, params pg_content_types.UpdateJsonChapterContentParams) (map[string]any, *api_error.Error) {
	var jsonContent map[string]any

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

	fmt.Println(args)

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

	fmt.Println(jsonContent)

	return jsonContent, nil
}
