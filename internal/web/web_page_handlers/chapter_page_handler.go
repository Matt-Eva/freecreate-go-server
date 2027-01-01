package web_page_handlers

import (
	"fmt"
	"freecreate/internal/config"
	pg_core_types "freecreate/internal/db/pg_core/types"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"freecreate/internal/query_handlers"
	"freecreate/internal/web/web_auth"
	"html/template"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/csrf"
	"github.com/gorilla/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/valkey-io/valkey-go"
)

func ChapterPageHandler(templates *template.Template, sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgContentPools config.PgContentPools, pgCoreQueries config.PgCoreQueries, pgContentQueries config.PgContentQueries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()

		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		loggedIn := false
		loggedInClass := "logged_out"
		if userId != 0 {
			loggedIn = true
			loggedInClass = "logged_in"
		}

		writingUuidParam := chi.URLParam(r, "writing_uuid")
		chapterUuidParam := chi.URLParam(r, "chapter_uuid")

		writingUuid, writingUuidParseErr := uuid.Parse(writingUuidParam)
		if writingUuidParseErr != nil {
			logger.Log(writingUuidParseErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		chapterUuid, chapterUuidParseErr := uuid.Parse(chapterUuidParam)
		if chapterUuidParseErr != nil {
			logger.Log(chapterUuidParseErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		writing, chapter, jsonChapterContent, getChapterErr := query_handlers.HandleGetChapter(ctx, chapterUuid, writingUuid, pgCore, pgContentPools, pgCoreQueries, pgContentQueries)
		if getChapterErr != nil {
			http.Error(w, getChapterErr.Message, getChapterErr.Code)
			return
		}

		type PageData struct {
			UniversalPageData
			Writing pg_core_types.Writing
			Chapter pg_core_types.Chapter
			JsonContent map[string]any
		}

		pageData := PageData{
			UniversalPageData: UniversalPageData{
				LoggedIn:      loggedIn,
				LoggedInClass: loggedInClass,
				CsrfToken:     csrf.TemplateField(r),
			},
			Writing: writing,
			Chapter: chapter,
			JsonContent: jsonChapterContent,
		}

		err := templates.ExecuteTemplate(w, "chapter_page", pageData)
		if err != nil {
			logger.Log(err)
		}


		duration := time.Since(startTime)

		fmt.Println(duration)
	}
}
