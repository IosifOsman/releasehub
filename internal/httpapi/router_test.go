package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iosifosman/releasehub/internal/version"
)

func TestVersionHandler(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		path        string
		wantStatus  int
		wantVersion version.Version
	}{
		{"valid version", http.MethodGet, "/versions/1.2.3", http.StatusOK, version.Version{Major: 1, Minor: 2, Patch: 3}},
		{"invalid version - extra field", http.MethodGet, "/versions/1.2.3.4", http.StatusBadRequest, version.Version{}},
		{"invalid version - wrong minor", http.MethodGet, "/versions/1.x.3", http.StatusBadRequest, version.Version{}},
		{"extra path segment", http.MethodGet, "/versions/1.2.3/thisshouldntbehere", http.StatusNotFound, version.Version{}},
		{"wrong method", http.MethodPost, "/versions/1.2.3", http.StatusMethodNotAllowed, version.Version{}},
		{"unknown path", http.MethodGet, "/nope", http.StatusNotFound, version.Version{}},
	}

	mux := NewRouter()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder() // a fake ResponseWriter

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK {
				if rec.Header().Get("Content-Type") != "application/json" {
					t.Fatalf("Content-Type = %s, want %s", rec.Header().Get("Content-Type"), "application/json")
				}
				var got version.Version
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatalf("failed to decode response body: %v", err)
				}
				if got != tt.wantVersion {
					t.Errorf("body = %v, want %v", got, tt.wantVersion)
				}
			}
		})
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder() // a fake ResponseWriter
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		var got map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if got["status"] != "ok" {
			t.Errorf("status = %v, want %v", got["status"], "ok")
		}
	}

}
