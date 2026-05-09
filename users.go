package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (cfg *apiConfig) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Email string `json:"email"`
	}

	type successResponse struct {
		Id        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	decoder  := json.NewDecoder(r.Body)
	var reqBody params
	decoder.Decode(&reqBody)

	user, err := cfg.dbQueries.CreateUser(r.Context(), reqBody.Email)
	if err != nil {
		log.Println("Failed to create user: ", err)
		w.WriteHeader(500)
		return
	}

	respond(w, 201, successResponse{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
}
