package main

import (
	"encoding/json"
	"net/http"
)

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	respond(w, 200, "OK")
}

func validateChirpHandler(w http.ResponseWriter, r *http.Request) {
	type RequestBody struct {
		Body string `json:"body"`
	}

	type ErrorResponse struct {
		Error string `json:"error"`
	}

	type SuccessResponse struct {
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	var expectedBody RequestBody
	err := decoder.Decode(&expectedBody)
	if err != nil {
		respond(w, 400, ErrorResponse{ err.Error() })
		return
	}

	if len(expectedBody.Body) > 140 {
		respond(w, 400, ErrorResponse{ "Chirp is too long" })
		return
	}

	respond(w, 200, SuccessResponse{ clean(expectedBody.Body) })
}

func main() {
	cfg := apiConfig{}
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
