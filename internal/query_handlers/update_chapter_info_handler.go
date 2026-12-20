package query_handlers

import (
	"context"
	"freecreate/internal/config"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"

	"github.com/jackc/pgx/v5/pgxpool"
)

func HandleUpdateChapterInfo(ctx context.Context, params pg_core_types.UpdateChapterInfoParams, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) (pg_core_types.UpdatedChapterInfo, *api_error.Error) {
	
	updatedChapterInfo, updateChapterinfoErr := pg_core_queries.UpdateChapterInfo(ctx, params, pgCore, pgCoreQueries)

	return updatedChapterInfo, updateChapterinfoErr
}
