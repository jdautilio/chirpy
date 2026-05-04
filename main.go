package main

import (
  "fmt"
  "net/http"
  "sync/atomic"
)

type apiConfig struct {
  fileserverHits atomic.Int32
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
  w.Header().Set("Content-Type", "text/plain; charset=utf-8")
  w.WriteHeader(200)
  w.Write([]byte("OK"))
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    cfg.fileserverHits.Add(1)

    next.ServeHTTP(w, r)
  })
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, _ *http.Request) {
  serverHits := cfg.fileserverHits.Load()

  fmt.Fprintf(w, "Hits: %d", serverHits)
}

func (cfg *apiConfig) reset() {
  cfg.fileserverHits.Store(0)
}

func (cfg *apiConfig) resetHandler(_ http.ResponseWriter, _ *http.Request) {
  cfg.reset()
}

func main() {
  cfg      := apiConfig{}
  serveMux := http.NewServeMux()

  serveMux.HandleFunc("GET  /api/healthz", healthHandler)
  serveMux.HandleFunc("GET  /api/metrics", cfg.metricsHandler)
  serveMux.HandleFunc("POST /api/reset",   cfg.resetHandler)

  fileServer :=
    cfg.middlewareMetricsInc(
      http.StripPrefix("/app/",
        http.FileServer(http.Dir(".")),
      ),
    )

  serveMux.Handle("/app/", fileServer)

  server := http.Server {
    Addr:    ":8080",
    Handler: serveMux,
  }

  server.ListenAndServe()
}
