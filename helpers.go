package main

import (
	"encoding/json"
	"net/http"
)

func decodeBody(r *http.Request, receiver any) error {
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(receiver)
}

