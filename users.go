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
	Id          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool	    `json:"is_chirpy_red"`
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
		Email            string `json:"email"`
		Password         string `json:"password"`
	}

	type responseType struct {
		userSchema
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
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

	accessToken, err := auth.MakeJWT(user.ID, cfg.secret, 1 * time.Hour)
	if err != nil {
		log.Println("Failed to generate token:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	refreshToken, err := createRefreshToken(w, r, cfg, user.ID)
	if err != nil {
		return
	}

	respond(w, http.StatusOK, responseType{
		userSchema: userAsSchema(user),
		Token: accessToken,
		RefreshToken: refreshToken,
	})
}

func (cfg *apiConfig) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	type responseType struct {
		Token string `json:"token"`
	}

	refreshToken, ok := findRefreshToken(w, r, cfg)
	if !ok {
		return
	}

	expired := refreshToken.ExpiresAt.Before(time.Now())
	if expired {
		http.Error(w, "Refresh token expired", http.StatusUnauthorized)
		return
	}

	revoked := refreshToken.RevokedAt.Valid
	if revoked {
		http.Error(w, "Refresh token revoked", http.StatusUnauthorized)
		return
	}

	userID := refreshToken.UserID

	accessToken, err := auth.MakeJWT(userID, cfg.secret, 1 * time.Hour)
	if err != nil {
		log.Println("Failed to make JWT:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	respond(w, http.StatusOK, responseType{ accessToken })
}

func findRefreshToken(w http.ResponseWriter, r *http.Request, cfg *apiConfig) (database.RefreshToken, bool) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return database.RefreshToken{}, false
	}

	refreshToken, err := cfg.dbQueries.FindRefreshTokenByToken(r.Context(), token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Refresh token not found", http.StatusUnauthorized)
		} else {
			log.Println("Failed to find refresh token:", err)
			w.WriteHeader(http.StatusInternalServerError)
		}

		return database.RefreshToken{}, false
	}

	return refreshToken, true
}

func (cfg *apiConfig) RevokeHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, ok := findRefreshToken(w, r, cfg)
	if !ok {
		return
	}

	token := auth.MakeRefreshToken()

	err := cfg.dbQueries.UpdateRefreshToken(r.Context(), database.UpdateRefreshTokenParams{
		Token: refreshToken.Token,
		Token_2: token,
	})

	if err != nil {
		log.Println("Failed to update refresh token:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	type paramsType struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	userID, err := validateToken(w, r, cfg.secret)
	if err != nil {
		return
	}

	user, _ := cfg.dbQueries.GetUserByID(r.Context(), userID)

	var params paramsType
	if err := decodeBody(r, &params); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if params.Email != "" {
		user, _ = cfg.dbQueries.UpdateUserEmailByID(r.Context(), database.UpdateUserEmailByIDParams{
			ID: userID, Email: params.Email,
		})
	}

	if params.Password != "" {
		hashedPassword, _ := auth.HashPassword(params.Password)
		user, _ = cfg.dbQueries.UpdateUserPasswordByID(r.Context(), database.UpdateUserPasswordByIDParams{
			ID: userID, HashedPassword: sql.NullString{ String: hashedPassword, Valid: true },
		})
	}

	respond(w, 200, userAsSchema(user))
}

func createRefreshToken(w http.ResponseWriter, r *http.Request, cfg *apiConfig, userID uuid.UUID) (string, error) {
	token        := auth.MakeRefreshToken()
	expiresAt := time.Now().Add(60 * 24 * time.Hour)

	_, err := cfg.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token: token,
		UserID: userID,
		ExpiresAt: expiresAt,
	})

	if err != nil {
		log.Println("Failed to create refresh token:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return "", err
	}

	return token, nil
}

func userAsSchema(user database.User) userSchema {
	return userSchema{
		Id:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
}
