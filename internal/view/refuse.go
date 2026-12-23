package view

import (
	"encoding/json"
	"net/http"
)

// refuse answers an error of the API: the status, and {"error": <sentence>}
// (seam 1 of the design). The message goes out as it is, so that a caller
// can show it to a person.
func refuse(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(map[string]string{"error": message}) //nolint:errcheck // the caller has gone away
}

// noCall answers a path under /api/ that names no call.
func noCall(w http.ResponseWriter, r *http.Request) {
	refuse(w, "there is no call "+r.Method+" "+r.URL.Path, http.StatusNotFound)
}
