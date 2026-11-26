package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/iosifosman/releasehub/internal/version"
)

// NewRouter returns the HTTP handler with all routes registered.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /versions/{v}", handleVersion)
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleVersion(w http.ResponseWriter, r *http.Request) {
	v, err := version.Parse(r.PathValue("v"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// writeJSON is a small helper so every response is consistent JSON.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json") // headers first...
	w.WriteHeader(status)                              // ...then status...
	json.NewEncoder(w).Encode(body)                    // ...then body
}
