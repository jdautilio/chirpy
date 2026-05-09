package main

import (
	"chirpy/internal/database"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type chirpSchema struct {
	Id        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserId    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) createChirpHandler(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Body   string    `json:"body"`
		UserId uuid.UUID `json:"user_id"`
	}

	type errorStruct struct {
		Error string `json:"error"`
	}

	var p params;
	err := decodeBody(r, &p)
	if err != nil {
		respond(w, 400, errorStruct{ err.Error() })
		return
	}

	if len(p.Body) > 140 {
		respond(w, 400, errorStruct{ "Chirp is too long" })
		return
	}

	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body: p.Body,
		UserID: p.UserId,
	})

	if err != nil {
		log.Println("failed to create chirp: ", err)
		w.WriteHeader(500)
		return
	}

	respond(w, 201, asChirpSchema(chirp))
}

func (cfg *apiConfig) listChirpsHandler(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.dbQueries.ListChirpsByCreatedAtAsc(r.Context())
	if (err != nil) {
		log.Println("Failed to list chirps:", err)
		w.WriteHeader(500)
		return
	}

	chirpSchemas := Map(chirps, asChirpSchema)

	respond(w, 200, chirpSchemas)
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {
	chirpIDStr := r.PathValue("chirpID")
	if chirpIDStr == "" {
		respond(w, 400, struct{ Error string `json:"error"` }{ "Param missing: chirpID" })
		return
	}

	chirpID, err := uuid.Parse(chirpIDStr)
	if err != nil {
		respond(w, 400, struct{ Error string `json:"error"` }{ "Bad ID format: " + chirpIDStr })
		return
	}

	chirp, err := cfg.dbQueries.GetChirp(r.Context(), chirpID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(404)
			return
		}

		log.Println("Failed to get chirp: ", err)
		http.Error(w, "Failed to get chirp", http.StatusInternalServerError)
		return
	}

	respond(w, 200, asChirpSchema(chirp))
}

func asChirpSchema(chirp database.Chirp) chirpSchema {
	return chirpSchema{
		Id:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	}
}
