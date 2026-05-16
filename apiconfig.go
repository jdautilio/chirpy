package main

import (
	"chirpy/internal/database"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *database.Queries
	platform       string
	secret         string
	polkaKey       string
}

func (cfg *apiConfig) reset() {
	cfg.fileserverHits.Store(0)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)

		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, _ *http.Request) {
	serverHits := cfg.fileserverHits.Load()

	w.Header().Set("Content-Type", "text/html")

	fmt.Fprintf(w, `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>` , serverHits)
}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		log.Println("Tried to reset db out of dev platform")
		w.WriteHeader(403)
		return
	}

	if err := cfg.dbQueries.DeleteRefreshTokens(r.Context()); err != nil {
		log.Println("Failed to delete refresh_tokens: ", err)
		w.WriteHeader(500)
		return
	}

	if err := cfg.dbQueries.DeleteChirps(r.Context()); err != nil {
		log.Println("Failed to delete chirps: ", err)
		w.WriteHeader(500)
		return
	}

	_, err := cfg.dbQueries.DeleteUsers(r.Context())
	if err != nil {
		log.Println("Failed to delete users: ", err)
		w.WriteHeader(500)
		return
	}

	cfg.reset()
}
