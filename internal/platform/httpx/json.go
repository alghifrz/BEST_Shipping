package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const maxJSONBody = 1 << 20 // 1 MiB

// WriteJSON encodes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v)
}

// DecodeJSON reads a JSON body into dst. On failure it writes a 400 response and
// returns false. Unknown fields are rejected. Bodies larger than 1 MiB are rejected.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		switch {
		case errors.As(err, &maxBytesErr):
			WriteError(w, http.StatusRequestEntityTooLarge, "invalid_body", "Ukuran body terlalu besar")
		case errors.Is(err, io.EOF):
			WriteError(w, http.StatusBadRequest, "invalid_body", "Body permintaan tidak valid")
		default:
			WriteError(w, http.StatusBadRequest, "invalid_body", "Body permintaan tidak valid")
		}
		return false
	}
	// Reject trailing junk after the first JSON value.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		WriteError(w, http.StatusBadRequest, "invalid_body", "Body permintaan tidak valid")
		return false
	}
	return true
}
