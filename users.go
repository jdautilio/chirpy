package main

import (
	auth "chirpy/internal"
	"chirpy/internal/database"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type userSchema struct {
	Id        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	type params struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var reqBody params
	if err := decodeBody(r, &reqBody); err != nil {
		log.Println("Failed to decode body: ", err)
		w.WriteHeader(500)
		return
	}

	hashedPassword, err := auth.HashPassword(reqBody.Password)
	if err != nil {
		log.Println("Failed to hash password: ", err)
		w.WriteHeader(500)
		return
	}

	user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email: reqBody.Email,
		HashedPassword: sql.NullString{
			String: hashedPassword,
			Valid:  hashedPassword != "",
		},
	})

	if err != nil {
		log.Println("Failed to create user: ", err)
		w.WriteHeader(500)
		return
	}

	respond(w, 201, userSchema{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
}

func (cfg *apiConfig) LoginHandler(w http.ResponseWriter, r *http.Request) {
	type loginParamsType struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var params loginParamsType
	if err := decodeBody(r, &params); err != nil {
		log.Println("Failed to decode body: ", err)
		w.WriteHeader(500)
		return
	}

	user, err := cfg.dbQueries.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Incorrect email or password", 401)
			return
		}

		log.Println("Failed to get user: ", err)
		http.Error(w, "Failed to get user", http.StatusInternalServerError)
		return
	}

	valid, err := auth.CheckPasswordHash(params.Password, user.HashedPassword.String)
	if err != nil {
		log.Println("Failed to check password hash: ", err)
		w.WriteHeader(500)
		return
	}

	if !valid {
		http.Error(w, "Incorrect email or password", http.StatusUnauthorized)
		return
	}

	respond(w, http.StatusOK, userAsSchema(user))
}

func userAsSchema(user database.User) userSchema {
	return userSchema{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
}
