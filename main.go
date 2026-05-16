package main

import (
	"chirpy/internal/database"
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	respond(w, 200, "OK")
}

func main() {
	cfg := apiConfig{}

	if err := cfg.initialize(); err != nil {
		log.Fatal("failed to initialize config: ", err)
	}

	serveMux := http.NewServeMux()

	serveMux.HandleFunc("GET  /admin/metrics", cfg.metricsHandler)
	serveMux.HandleFunc("POST /admin/reset",   cfg.resetHandler)

	serveMux.HandleFunc("GET  /api/healthz",   healthHandler)

	serveMux.HandleFunc("POST /api/users",     cfg.CreateUserHandler)
	serveMux.HandleFunc("PUT  /api/users",     cfg.UpdateUserHandler)

	serveMux.HandleFunc("POST /api/login",     cfg.LoginHandler)
	serveMux.HandleFunc("POST /api/refresh",   cfg.RefreshHandler)
	serveMux.HandleFunc("POST /api/revoke",    cfg.RevokeHandler)

	serveMux.HandleFunc("GET  /api/chirps",           cfg.listChirpsHandler)
	serveMux.HandleFunc("GET  /api/chirps/{chirpID}", cfg.getChirpHandler)
	serveMux.HandleFunc("POST /api/chirps",           cfg.createChirpHandler)
	serveMux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.deleteChirpHandler)

	serveMux.HandleFunc("POST /api/polka/webhooks", cfg.polkaWebhookHandler)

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

func (cfg *apiConfig) initialize() error {
	if err := setupDatabase(cfg); err != nil {
		log.Fatal("failed to setup db: ", err)
	}

	cfg.platform = os.Getenv("PLATFORM")
	cfg.secret   = os.Getenv("SECRET")
	cfg.polkaKey = os.Getenv("POLKA_KEY")

	return nil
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
