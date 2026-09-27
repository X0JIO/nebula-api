package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSecurityRateLimit(t *testing.T) {
	security := NewSecurity(SecurityConfig{AuthLimit: 1, Window: time.Minute})
	handler := security.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for index, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		if resp.Code != want {
			t.Fatalf("request %d: got %d want %d", index+1, resp.Code, want)
		}
	}
}

func TestSecurityRejectsUnknownOrigin(t *testing.T) {
	security := NewSecurity(SecurityConfig{AllowedOrigins: []string{"https://admin.example.com"}})
	handler := security.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Origin", "https://evil.example")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("got %d want %d", resp.Code, http.StatusForbidden)
	}
}

func TestSecurityUsesForwardedIPOnlyFromTrustedProxy(t *testing.T) {
	security := NewSecurity(SecurityConfig{
		AuthLimit:      1,
		TrustedProxies: []string{"127.0.0.1/32"},
	})
	handler := security.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, forwarded := range []string{"192.0.2.10", "192.0.2.11"} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "127.0.0.1:8080"
		req.Header.Set("X-Forwarded-For", forwarded)
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			t.Fatalf("forwarded client %s was unexpectedly limited: %d", forwarded, resp.Code)
		}
	}
}
