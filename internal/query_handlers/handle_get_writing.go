package query_handlers

import (
	"context"
	"freecreate/internal/config"
	pg_core_queries "freecreate/internal/db/pg_core/queries"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func HandleGetWriting(ctx context.Context, writingUuid uuid.UUID, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries)(pg_core_types.Writing, []pg_core_types.Chapter, *api_error.Error){

	writing, getWritingErr := pg_core_queries.GetWriting(ctx, writingUuid, pgCore, pgCoreQueries)

	chapters, getChaptersErr := pg_core_queries.GetWritingChapters(ctx, writing.Id, pgCore, pgCoreQueries)
	if getChaptersErr != nil {
		return writing, chapters, getChaptersErr
	}

	return writing, chapters, getWritingErr
}