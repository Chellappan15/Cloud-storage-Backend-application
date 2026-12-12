package main

import (
	"cloud-storage/api/routes"
	"cloud-storage/api/users"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDownloadValidatesRequestBeforeLookingUpFile(t *testing.T) {
	t.Setenv("JWT_SIGNING_STRING", "test-signing-key")
	token, err := users.UserTokenGenerator("owner@example.test")
	if err != nil {
		t.Fatal(err)
	}
	router := http.NewServeMux()
	routes.RegisterRoutes(router)

	tests := []struct {
		name, id, token string
		want            int
	}{
		{"missing token", "12", "", http.StatusUnauthorized},
		{"invalid token", "12", "invalid-token", http.StatusUnauthorized},
		{"invalid ID", "not-a-number", token, http.StatusBadRequest},
		{"nonpositive ID", "0", token, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/user/files/"+tc.id+"/download", nil)
			req.Header.Set("auth-token", tc.token)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("got %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestWebOriginPreflight(t *testing.T) {
	const allowed = "http://localhost:8081"
	handler := withWebOrigin(http.NotFoundHandler(), allowed)

	for _, origin := range []string{allowed, "https://another.example"} {
		t.Run(origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "/user/files/12/download", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodGet)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if origin == allowed {
				if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != allowed ||
					rec.Header().Get("Access-Control-Allow-Headers") != "Content-Type, Auth-Token" {
					t.Fatalf("unexpected preflight response: %d %v", rec.Code, rec.Header())
				}
			} else if rec.Code != http.StatusNotFound || rec.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatalf("unexpected response for another origin: %d %v", rec.Code, rec.Header())
			}
		})
	}
}
