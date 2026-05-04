package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func respond(w http.ResponseWriter, status int, body any) {
	if v, ok := body.(string); ok {
		w.WriteHeader(status)
		fmt.Fprint(w, v)
		return
	}

	data, err := json.Marshal(body)

	if err != nil {
		log.Printf("Failed to marshal JSON: %s", err)
		w.WriteHeader(500)
	}

	w.WriteHeader(status)
	w.Write(data)
}
