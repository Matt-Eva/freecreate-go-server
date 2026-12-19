package web_api_handlers

import (
	"encoding/json"
	"fmt"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"freecreate/internal/query_handlers"
	"freecreate/internal/web/web_auth"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/valkey-io/valkey-go"
)

func GetJsonChapterContent(sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		if userId == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		chapterUuidParam := chi.URLParam(r, "chapter_uuid")

		chapterUuid, uuidParseErr := uuid.Parse(chapterUuidParam)
		if uuidParseErr != nil {
			logger.Log(uuidParseErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		chapterContentDbParam := chi.URLParam(r, "chapter_content_db")

		chapterContentDb, convErr := strconv.Atoi(chapterContentDbParam)
		if convErr != nil {
			logger.Log(convErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		jsonChapterContent, getJsonChapterContentErr := query_handlers.HandleGetJsonChapterContent(ctx, userId, chapterUuid, chapterContentDb, pgCore, pgCoreQueries, pgContentPools, pgContentQueries)
		if getJsonChapterContentErr != nil {
			http.Error(w, getJsonChapterContentErr.Message, getJsonChapterContentErr.Code)
			return
		}

		type Response struct {
			JsonContent map[string]any `json:"jsonContent"`
		}

		fmt.Println("json chapter content", jsonChapterContent)

		response := Response{
			JsonContent: jsonChapterContent,
		}

		fmt.Println(response)

		jsonRes, marshalErr := json.Marshal(response)
		if marshalErr != nil {
			logger.Log(marshalErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write(jsonRes)
		if err != nil {
			logger.Log(err)
		}
	}
}
