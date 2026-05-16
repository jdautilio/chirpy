package main

import (
	auth "chirpy/internal"
	"database/sql"
	"errors"
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) polkaWebhookHandler(w http.ResponseWriter, r *http.Request) {
	type paramType struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil || apiKey != cfg.polkaKey {
		w.WriteHeader(401)
		return
	}

	var param paramType
	decodeBody(r, &param)

	if param.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}

	user, err := cfg.dbQueries.GetUserByID(r.Context(), param.Data.UserID)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(404)
		return
	}

	cfg.dbQueries.UpgradeToRedByID(r.Context(), user.ID)
	w.WriteHeader(204)
}
