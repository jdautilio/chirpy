package main

import (
	auth "chirpy/internal"
	"chirpy/internal/database"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"sort"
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
		Body string `json:"body"`
	}

	type errorStruct struct {
		Error string `json:"error"`
	}

	userID, err := validateToken(w, r, cfg.secret)
	if err != nil {
		return
	}

	var p params
	if err := decodeBody(r, &p); err != nil {
		respond(w, 400, errorStruct{err.Error()})
		return
	}

	if len(p.Body) > 140 {
		respond(w, 400, errorStruct{"Chirp is too long"})
		return
	}

	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   p.Body,
		UserID: userID,
	})

	if err != nil {
		log.Println("failed to create chirp: ", err)
		w.WriteHeader(500)
		return
	}

	respond(w, 201, asChirpSchema(chirp))
}

func validateToken(w http.ResponseWriter, r *http.Request, secret string) (uuid.UUID, error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return uuid.Nil, err
	}

	userID, err := auth.ValidateJWT(token, secret)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return uuid.Nil, err
	}

	return userID, nil
}

func (cfg *apiConfig) listChirpsHandler(w http.ResponseWriter, r *http.Request) {
	authorIDStr := r.URL.Query().Get("author_id")
	s := r.URL.Query().Get("sort")

	var chirps []database.Chirp
	var err error

	if authorIDStr != "" {
		authorID := uuid.MustParse(authorIDStr)
		chirps, err = cfg.dbQueries.ListChirpsByUserIDOrderedByCreatedAtAsc(r.Context(), authorID)
	} else {
		chirps, err = cfg.dbQueries.ListChirpsByCreatedAtAsc(r.Context())
	}
	if err != nil {
		log.Println("Failed to list chirps:", err)
		w.WriteHeader(500)
		return
	}

	if s == "desc" {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[j].CreatedAt.Before(chirps[i].CreatedAt)
		})
	}

	chirpSchemas := Map(chirps, asChirpSchema)

	respond(w, 200, chirpSchemas)
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {
	chirpIDStr := r.PathValue("chirpID")
	if chirpIDStr == "" {
		respond(w, 400, struct {
			Error string `json:"error"`
		}{"Param missing: chirpID"})
		return
	}

	chirpID, err := uuid.Parse(chirpIDStr)
	if err != nil {
		respond(w, 400, struct {
			Error string `json:"error"`
		}{"Bad ID format: " + chirpIDStr})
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

func (cfg *apiConfig) deleteChirpHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := validateToken(w, r, cfg.secret)
	if err != nil {
		return
	}

	chirpID := uuid.MustParse(r.PathValue("chirpID"))
	chirp, err := cfg.dbQueries.GetChirp(r.Context(), chirpID)

	if err != nil && errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(404)
		return
	}

	if chirp.UserID != userID {
		w.WriteHeader(403)
		return
	}

	cfg.dbQueries.DeleteChirpByID(r.Context(), chirpID)
	w.WriteHeader(204)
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
