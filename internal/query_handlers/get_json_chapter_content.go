package query_handlers

import (
	"context"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"

	"github.com/google/uuid"
)

func HandleGetJsonChapterContent(ctx context.Context, userId int64, chapterUuid uuid.UUID, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries)*api_error.Error{
	return nil
}