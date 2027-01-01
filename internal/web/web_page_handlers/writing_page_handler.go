package web_page_handlers

import (
	"freecreate/internal/config"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"freecreate/internal/query_handlers"
	"freecreate/internal/web/web_auth"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/csrf"
	"github.com/gorilla/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/valkey-io/valkey-go"
)

func WritingPageHandler(templates *template.Template, sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		loggedIn := false
		loggedInClass := "logged_out"
		if userId != 0 {
			loggedIn = true
			loggedInClass = "logged_in"
		}

		writingUuidParam := chi.URLParam(r,"writing_uuid")

		writingUuid, uuidParseErr := uuid.Parse(writingUuidParam)
		if uuidParseErr != nil {
			logger.Log(uuidParseErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		writing, chapters, getWritingError := query_handlers.HandleGetWriting(ctx, writingUuid, pgCore, pgCoreQueries)
		if getWritingError != nil {
			http.Error(w, getWritingError.Message, getWritingError.Code)
			return
		}

		type PageData struct {
			UniversalPageData
			Writing pg_core_types.Writing
			Chapters []pg_core_types.Chapter
		}

		pageData := PageData{
			UniversalPageData: UniversalPageData{
				LoggedIn:      loggedIn,
				LoggedInClass: loggedInClass,
				CsrfToken:     csrf.TemplateField(r),
			},
			Writing: writing,
			Chapters: chapters,
		}

		err := templates.ExecuteTemplate(w, "writing_page", pageData)
		if err != nil {
			logger.Log(err)
		}
	}
}
