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

func UpdateChapterContentHandler(sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries, pgContentPools config.PgContentPools, pgContentQueries config.PgContentQueries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("hit update chapter content handler")
		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		if userId == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		chapterUuidParam := chi.URLParam(r, "chapter_uuid")

		chapterUuid, parseErr := uuid.Parse(chapterUuidParam)
		if parseErr != nil {
			logger.Log(parseErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		contentDbParam := chi.URLParam(r, "chapter_content_db")

		contentDb, convErr := strconv.Atoi(contentDbParam)
		if convErr != nil {
			logger.Log(convErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		type Body struct {
			JsonContent map[string]any `json:"jsonContent"`
		}

		var body Body

		decodeErr := json.NewDecoder(r.Body).Decode(&body)
		if decodeErr != nil {
			logger.Log(decodeErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		fmt.Println(body)

		jsonChapterContent, updateChapterContentErr := query_handlers.HandleUpdateChapterContent(ctx, userId, chapterUuid, contentDb, body.JsonContent, pgCore, pgCoreQueries, pgContentPools, pgContentQueries)

		if updateChapterContentErr != nil {
			http.Error(w, updateChapterContentErr.Message, updateChapterContentErr.Code)
			return
		}

		type Response struct {
			JsonContent map[string]any `json:"jsonContent"`
		}

		response := Response {
			JsonContent: jsonChapterContent,
		}

		jsonRes, marshalErr := json.Marshal(response)
		if marshalErr != nil {
			logger.Log(marshalErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, err := w.Write(jsonRes)
		if err != nil {
			logger.Log(err)
		}

	}
}
