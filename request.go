package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func parseRequestBody[T any](r *http.Request, target *T) error {
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&target); err != nil {
		return fmt.Errorf("couldn't parse request body: %w", err)
	}

	return nil
}
