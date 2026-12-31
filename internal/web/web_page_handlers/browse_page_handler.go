package web_page_handlers

import (
	"fmt"
	"freecreate/internal/lib/logger"
	"freecreate/internal/query_handlers"
	"freecreate/internal/web/web_auth"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/csrf"
	"github.com/gorilla/sessions"
	"github.com/valkey-io/valkey-go"
)

func BrowsePageHandler(template *template.Template, sessionStore *sessions.CookieStore, valkeyClient valkey.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		loggedIn := false
		loggedInClass := "logged_out"
		if userId != 0 {
			loggedIn = true
			loggedInClass = "logged_in"
		}

		writingType := chi.URLParam(r, "writing_type")
		fmt.Println("writingType:", writingType)

		browseResults, browseQueryErr := query_handlers.HandleBrowse(writingType)
		if browseQueryErr != nil {
			http.Error(w, browseQueryErr.Message, browseQueryErr.Code)
			return
		}

		type PageData struct {
			UniversalPageData
			BrowseResults query_handlers.BrowseResults
		}
	
		pageData := PageData{
			UniversalPageData: UniversalPageData{
				LoggedIn: loggedIn,
				LoggedInClass: loggedInClass,
				IsAdult: true,
				CsrfToken: csrf.TemplateField(r),
			},
			BrowseResults: browseResults,
		}

		err := template.ExecuteTemplate(w, "browse_page", pageData)
		if err != nil {
			logger.Log(err)
		}
	}
}
