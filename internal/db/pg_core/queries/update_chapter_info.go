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

func UpdateChapterInfo(ctx context.Context, params pg_core_types.UpdateChapterInfoParams, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) (pg_core_types.UpdatedChapterInfo, *api_error.Error) {
	var updatedChapterInfo pg_core_types.UpdatedChapterInfo

	query := pgCoreQueries.UpdateChapterInfo()

	args := pgx.NamedArgs{
		"uuid":           params.UUID,
		"user_id":        params.UserId,
		"title":          params.ChapterTitle,
		"chapter_number": params.ChapterNumber,
	}

	queryErr := pgCore.QueryRow(ctx, query, args).Scan(&updatedChapterInfo)
	if queryErr != nil {
		logger.Log(queryErr)

		apiErr := &api_error.Error{
			Code:    http.StatusInternalServerError,
			Message: api_error.InteralServerErrorMessage,
			Error:   queryErr,
		}

		return updatedChapterInfo, apiErr
	}

	return updatedChapterInfo, nil
}
