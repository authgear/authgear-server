package handler

import (
	"encoding/json"
	"net/http"
)

type parResultCreated struct {
	RequestURI string `json:"request_uri"`
	ExpiresIn  int    `json:"expires_in"`
}

func (p parResultCreated) WriteResponse(rw http.ResponseWriter, r *http.Request) {
	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(http.StatusCreated)

	err := json.NewEncoder(rw).Encode(p)
	if err != nil {
		http.Error(rw, err.Error(), 500)
	}
}

func (p parResultCreated) IsInternalError() bool {
	return false
}
