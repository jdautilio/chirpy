package main

import (
	"encoding/json"
	"net/http"
)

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
