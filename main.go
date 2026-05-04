package main

import (
  "net/http"
)

func healthHandler(w http.ResponseWriter, _ *http.Request) {
  w.Header().Set("Content-Type", "text/plain; charset=utf-8")
  w.WriteHeader(200)
  w.Write([]byte("OK"))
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
