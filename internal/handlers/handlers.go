package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/live-lab/shop-api/internal/config"
	"github.com/live-lab/shop-api/internal/store"
)

type Server struct {
	cfg   config.Config
	store *store.MemoryStore
}

func New(cfg config.Config, st *store.MemoryStore) *Server {
	return &Server{cfg: cfg, store: st}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/ready", s.ready)
	mux.HandleFunc("/api/v1/info", s.info)
	mux.HandleFunc("/api/v1/products", s.products)
	mux.HandleFunc("/api/v1/products/", s.productByID)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	if !s.store.Ready() {
		s.writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "not_ready",
			"reason": "startup delay in progress",
		})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.methodNotAllowed(w)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{
		"version":   s.cfg.AppVersion,
		"hostname":  s.cfg.Hostname,
		"pod":       s.cfg.Hostname,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) products(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.writeJSON(w, http.StatusOK, map[string]any{
			"version":  s.cfg.AppVersion,
			"count":    len(s.store.List()),
			"products": s.store.List(),
		})
	case http.MethodPost:
		var p store.Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			s.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		created, err := s.store.Create(p)
		if err != nil {
			code := http.StatusBadRequest
			if err.Error() == "product already exists" {
				code = http.StatusConflict
			}
			s.writeJSON(w, code, map[string]string{"error": err.Error()})
			return
		}
		s.writeJSON(w, http.StatusCreated, created)
	default:
		s.methodNotAllowed(w)
	}
}

func (s *Server) productByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.methodNotAllowed(w)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/v1/products/")
	if id == "" || strings.Contains(id, "/") {
		s.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "product id required"})
		return
	}

	p, err := s.store.Get(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
			return
		}
		s.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.writeJSON(w, http.StatusOK, p)
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-App-Version", s.cfg.AppVersion)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (s *Server) methodNotAllowed(w http.ResponseWriter) {
	s.writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}
