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

func MyChapterPageHandler(template *template.Template, sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		if userId == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		writingUuidParam := chi.URLParam(r, "writing_uuid")

		chapterUuidParam := chi.URLParam(r, "chapter_uuid")

		chapterUuid, parseChapterUuidErr := uuid.Parse(chapterUuidParam)
		if parseChapterUuidErr != nil {
			logger.Log(parseChapterUuidErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		writingUuid, parseWritingUuidErr := uuid.Parse(writingUuidParam)
		if parseWritingUuidErr != nil {
			logger.Log(parseWritingUuidErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		myWriting, myChapter, getChapterErr := query_handlers.HandleGetEditChapter(ctx, pgCore, pgCoreQueries, pgContentPools, pgContentQueries, userId, writingUuid, chapterUuid)
		if getChapterErr != nil {
			http.Error(w, getChapterErr.Message, getChapterErr.Code)
			return
		}

		jsonContent, jsonContentErr := query_handlers.HandleGetMyJsonChapterContent(ctx, userId, chapterUuid, myChapter.ContentDb, pgCore, pgCoreQueries, pgContentPools, pgContentQueries)
		if jsonContentErr != nil {
			http.Error(w, jsonContentErr.Message, jsonContentErr.Code)
			return
		}

		type PageData struct {
			UniversalPageData
			MyChapter   pg_core_types.Chapter
			MyWriting   pg_core_types.MyWriting
			JsonContent map[string]any
		}

		pageData := PageData{
			UniversalPageData: UniversalPageData{
				LoggedIn:      true,
				LoggedInClass: "logged_in",
				CsrfToken:     csrf.TemplateField(r),
			},
			MyChapter:   myChapter,
			MyWriting:   myWriting,
			JsonContent: jsonContent,
		}

		err := template.ExecuteTemplate(w, "my_chapter_page", pageData)
		if err != nil {
			logger.Log(err)
		}

		duration := time.Since(startTime)

		fmt.Println(duration)
	}
}
