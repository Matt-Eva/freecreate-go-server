package web_api_handlers

import (
	"encoding/json"
	"freecreate/internal/config"
	pg_core_types "freecreate/internal/db/pg_core/types"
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

func UpdateChapterInfoHandler(sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		if userId == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		chapterUuidParam := chi.URLParam(r, "uuid")

		chapterUuid, uuidParseErr := uuid.Parse(chapterUuidParam)
		if uuidParseErr != nil {
			logger.Log(uuidParseErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		type Body struct {
			ChapterTitle  string `json:"chapterTitle"`
			ChapterNumber string `json:"chapterNumber"`
		}

		var body Body

		jsonErr := json.NewDecoder(r.Body).Decode(&body)
		if jsonErr != nil {
			logger.Log(jsonErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		chapterNumber, numErr := strconv.Atoi(body.ChapterNumber)
		if numErr != nil {
			logger.Log(numErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		updateChapterParams := pg_core_types.UpdateChapterInfoParams{
			UserId:        userId,
			UUID:          chapterUuid,
			ChapterNumber: chapterNumber,
			ChapterTitle:  body.ChapterTitle,
		}

		updatedChapterInfo, updateChapterErr := query_handlers.HandleUpdateChapterInfo(ctx, updateChapterParams, pgCore, pgCoreQueries)
		if updateChapterErr != nil {
			http.Error(w, updateChapterErr.Message, updateChapterErr.Code)
			return
		}

		type Response struct {
			ChapterTitle  string `json:"chapterTitle"`
			ChapterNumber int    `json:"chapterNumber"`
		}

		response := Response{
			ChapterTitle:  updatedChapterInfo.Title,
			ChapterNumber: updatedChapterInfo.ChapterNumber,
		}

		jsonRes, marshalErr := json.Marshal(response)
		if marshalErr != nil {
			logger.Log(marshalErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, writeErr := w.Write(jsonRes)
		if writeErr != nil {
			logger.Log(writeErr)
		}
	}
}
