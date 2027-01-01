package query_handlers

import (
	pg_core_types "freecreate/internal/db/pg_core/types"

	"github.com/google/uuid"
)

type BrowseResults struct {
	Type    string
	Results []pg_core_types.BrowseCardContent
}

type BrowseCardContent struct {
	Title       string
	Subtitle    string
	Description string
	WritingType string
	Topics      []string
	WritingUuid uuid.UUID
	AuthorName  string
	AuthorUuid  uuid.UUID
}
