package web_api_handlers

import (
	"encoding/json"
	"freecreate/internal/config"
	"freecreate/internal/lib/api_error"
	"freecreate/internal/lib/logger"
	"freecreate/internal/query_handlers"
	"freecreate/internal/web/web_auth"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/valkey-io/valkey-go"
)

func PublishWritingHandler(sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgCoreQueries config.PgCoreQueries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userId, _ := web_auth.CheckAuthentication(ctx, sessionStore, valkeyClient, w, r)
		if userId == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		writingUuidParam := chi.URLParam(r, "writing_uuid")

		writingUuid, parseUuidErr := uuid.Parse(writingUuidParam)
		if parseUuidErr != nil {
			logger.Log(parseUuidErr)
			http.Error(w, api_error.InteralServerErrorMessage, http.StatusInternalServerError)
			return
		}

		published, publishErr := query_handlers.HandlePublishWriting(ctx, userId, writingUuid, pgCore, pgCoreQueries)
		if publishErr != nil {
			http.Error(w, publishErr.Message, publishErr.Code)
			return
		}

		type Response struct {
			Published bool `json:"published"`
		}

		response := Response{
			Published: published,
		}

		jsonRes, jsonMarshalErr := json.Marshal(response)
		if jsonMarshalErr != nil {
			logger.Log(jsonMarshalErr)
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
