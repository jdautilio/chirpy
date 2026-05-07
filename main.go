package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"chirpy/internal/database"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	respond(w, 200, "OK")
}

func main() {
	cfg := apiConfig{}

	if err := setupDatabase(&cfg); err != nil {
		log.Fatal("failed to setup database: ", err)
		return
	}

	serveMux := http.NewServeMux()

	serveMux.HandleFunc("GET  /api/healthz",        healthHandler)
	serveMux.HandleFunc("POST /api/validate_chirp", validateChirpHandler)

	serveMux.HandleFunc("GET  /admin/metrics", cfg.metricsHandler)
	serveMux.HandleFunc("POST /admin/reset",   cfg.resetHandler)

	fileServer :=
		cfg.middlewareMetricsInc(
			http.StripPrefix("/app/",
				http.FileServer(http.Dir(".")),
			),
		)

	serveMux.Handle("/app/", fileServer)

	server := http.Server{
		Addr:    ":8080",
		Handler: serveMux,
	}

	server.ListenAndServe()
}

func setupDatabase(cfg *apiConfig) error {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)

	if err != nil {
		log.Fatal("failed to connect to database: ", err)
		return err
	}

	cfg.dbQueries = database.New(db)

	return nil
}
