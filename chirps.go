package main

import (
	"chirpy/internal/database"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (cfg *apiConfig) createChirpHandler(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Body   string    `json:"body"`
		UserId uuid.UUID `json:"user_id"`
	}


	type retVal struct {
		Id        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserId    uuid.UUID `json:"user_id"`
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

	respond(w, 201, retVal{
		Id:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	})
}
