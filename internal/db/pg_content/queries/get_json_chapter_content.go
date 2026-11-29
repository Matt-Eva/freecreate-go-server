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

func GetJsonChapterContent(ctx context.Context, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries, params pg_content_types.GetJsonChapterContentParams) (pg_content_types.JsonChapterContent, *api_error.Error) {
	var jsonChapterContent pg_content_types.JsonChapterContent

	contentDb, contentDbErr := selectContentDb(params.ContentDB, pgContentPools)
	if contentDbErr != nil {
		return jsonChapterContent, contentDbErr
	}

	query := pgContentQueries.GetJsonChapterContent()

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

	fmt.Println(jsonChapterContent.JsonContent)

	return jsonChapterContent, nil
}
