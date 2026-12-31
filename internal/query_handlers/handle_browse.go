package query_handlers

import (
	"freecreate/internal/lib/api_error"
)

func HandleBrowse(writingType string)(BrowseResults, *api_error.Error){
	categories := []string{"Fiction", "Essays and Blogs", "Poetry", "Memoirs", "Short Stories", "Novelettes", "Novellas", "Novels"}
	var browseResults = BrowseResults{
		Results: make([]ResultsType, len(categories)),
	}

	for i := 0; i < len(categories); i++{
		category := categories[i]
		browseResults.Results[i].Type = category
		browseResults.Results[i].Results = append(browseResults.Results[i].Results, BrowseCardContent{Title: "hello",})
	}

	return browseResults, nil
}