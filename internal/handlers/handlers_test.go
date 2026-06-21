package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/live-lab/shop-api/internal/config"
	"github.com/live-lab/shop-api/internal/store"
)

func newTestServer(t *testing.T, delay time.Duration) *Server {
	t.Helper()
	cfg := config.Config{Port: "8080", AppVersion: "v1", Hostname: "test-pod"}
	return New(cfg, store.New(delay))
}

func TestHealth(t *testing.T) {
	s := newTestServer(t, 0)
	mux := http.NewServeMux()
	s.Register(mux)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestReadyWithDelay(t *testing.T) {
	s := newTestServer(t, time.Hour)
	mux := http.NewServeMux()
	s.Register(mux)

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}

func TestListProducts(t *testing.T) {
	s := newTestServer(t, 0)
	mux := http.NewServeMux()
	s.Register(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if count, ok := body["count"].(float64); !ok || count < 1 {
		t.Fatalf("expected products in list, got %#v", body)
	}
}

func TestGetProductNotFound(t *testing.T) {
	s := newTestServer(t, 0)
	mux := http.NewServeMux()
	s.Register(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
