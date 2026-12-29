package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestListProviders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/providers", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestEmailEndpointsRequireConfiguration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter()
	for _, path := range []string{"/api/v1/auth/email/register", "/api/v1/auth/email/login"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected status %d for %s, got %d", http.StatusServiceUnavailable, path, w.Code)
		}
	}
}

func TestInvalidDiscordWebhookDoesNotBlockRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("DISCORD_WEBHOOK_URL", "://invalid-webhook-url")
	r := NewRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("invalid Discord webhook changed API response: got %d", w.Code)
	}
}
