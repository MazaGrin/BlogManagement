package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetupRouterRoutes(t *testing.T) {
	router := setupRouter(nil, nil, nil)
	if router == nil {
		t.Fatal("expected router not nil")
	}

	tests := []struct {
		name         string
		method       string
		path         string
		expectedCode int
	}{
		// Register endpoint - valid and invalid methods
		{"Register POST", http.MethodPost, "/api/register", 400},
		{"Register GET", http.MethodGet, "/api/register", 405},
		{"Register PUT", http.MethodPut, "/api/register", 405},
		{"Register DELETE", http.MethodDelete, "/api/register", 405},
		{"Register PATCH", http.MethodPatch, "/api/register", 405},
		{"Register HEAD", http.MethodHead, "/api/register", 405},
		{"Register OPTIONS", "OPTIONS", "/api/register", 405},

		// Login endpoint - valid and invalid methods
		{"Login POST", http.MethodPost, "/api/login", 400},
		{"Login GET", http.MethodGet, "/api/login", 405},
		{"Login PUT", http.MethodPut, "/api/login", 405},
		{"Login DELETE", http.MethodDelete, "/api/login", 405},
		{"Login PATCH", http.MethodPatch, "/api/login", 405},

		// Profile endpoint - valid and invalid methods
		{"Profile GET", http.MethodGet, "/api/profile", 401},
		{"Profile POST", http.MethodPost, "/api/profile", 405},
		{"Profile PUT", http.MethodPut, "/api/profile", 405},
		{"Profile DELETE", http.MethodDelete, "/api/profile", 405},
		{"Profile PATCH", http.MethodPatch, "/api/profile", 405},

		// Posts endpoint - all methods
		{"Posts POST", http.MethodPost, "/api/posts", 401},
		{"Posts GET", http.MethodGet, "/api/posts", 401},
		{"Posts PUT", http.MethodPut, "/api/posts", 405},
		{"Posts DELETE", http.MethodDelete, "/api/posts", 405},
		{"Posts PATCH", http.MethodPatch, "/api/posts", 405},

		// Posts by ID endpoint - all methods
		{"Posts by ID GET", http.MethodGet, "/api/posts/123", 401},
		{"Posts by ID DELETE", http.MethodDelete, "/api/posts/123", 401},
		{"Posts by ID PUT", http.MethodPut, "/api/posts/123", 401},
		{"Posts by ID POST", http.MethodPost, "/api/posts/123", 405},
		{"Posts by ID PATCH", http.MethodPatch, "/api/posts/123", 405},

		// Comments endpoint - all methods
		{"Comments GET", http.MethodGet, "/api/posts/123/comments", 401},
		{"Comments POST", http.MethodPost, "/api/posts/123/comments", 401},
		{"Comments PUT", http.MethodPut, "/api/posts/123/comments", 405},
		{"Comments DELETE", http.MethodDelete, "/api/posts/123/comments", 405},
		{"Comments PATCH", http.MethodPatch, "/api/posts/123/comments", 405},

		// Invalid paths
		{"Unknown path", http.MethodGet, "/api/unknown", 404},
		{"Root path", http.MethodGet, "/", 404},
		{"Posts without ID", http.MethodGet, "/api/posts//", 301},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf("expected status %d, got %d", tt.expectedCode, rec.Code)
			}
		})
	}
}
