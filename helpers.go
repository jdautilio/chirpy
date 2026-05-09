package main

import (
	"encoding/json"
	"net/http"
)

func decodeBody(r *http.Request, receiver any) error {
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(receiver)
}

func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}
