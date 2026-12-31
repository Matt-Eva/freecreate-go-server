package query_handlers

import "github.com/google/uuid"

type ResultsType struct {
	Type string
	Results []BrowseCardContent
}

type BrowseResults struct {
	Categories []string
	Results []ResultsType
}

type BrowseCardContent struct {
	Title string
	Subtitle string
	Description string
	WritingType string
	Topics []string
	WritingUuid uuid.UUID
	AuthorName string
	AuthorUuid uuid.UUID
}