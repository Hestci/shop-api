package store

import (
	"errors"
	"sync"
	"time"
)

var ErrNotFound = errors.New("product not found")

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
}

type MemoryStore struct {
	mu        sync.RWMutex
	products  map[string]Product
	readyAt   time.Time
	startupDelay time.Duration
}

func New(startupDelay time.Duration) *MemoryStore {
	s := &MemoryStore{
		products:     make(map[string]Product),
		startupDelay: startupDelay,
		readyAt:      time.Now().Add(startupDelay),
	}
	s.seed()
	return s
}

func (s *MemoryStore) seed() {
	for _, p := range []Product{
		{ID: "1", Name: "Kubernetes Mug", Description: "Ceramic mug for cluster admins", Price: 19.99, Currency: "USD"},
		{ID: "2", Name: "etcd Backup Sticker", Description: "Reminder to backup your state store", Price: 4.50, Currency: "USD"},
		{ID: "3", Name: "kubectl Cheat Sheet", Description: "Laminated reference card", Price: 9.00, Currency: "USD"},
		{ID: "4", Name: "Calico Network Tee", Description: "CNI-themed t-shirt", Price: 24.00, Currency: "USD"},
		{ID: "5", Name: "HA Cluster Poster", Description: "3 control + 2 worker diagram", Price: 12.00, Currency: "USD"},
	} {
		s.products[p.ID] = p
	}
}

func (s *MemoryStore) Ready() bool {
	return time.Now().After(s.readyAt) || time.Now().Equal(s.readyAt)
}

func (s *MemoryStore) List() []Product {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Product, 0, len(s.products))
	for _, p := range s.products {
		out = append(out, p)
	}
	return out
}

func (s *MemoryStore) Get(id string) (Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.products[id]
	if !ok {
		return Product{}, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) Create(p Product) (Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p.ID == "" {
		return Product{}, errors.New("id is required")
	}
	if _, exists := s.products[p.ID]; exists {
		return Product{}, errors.New("product already exists")
	}
	if p.Currency == "" {
		p.Currency = "USD"
	}
	s.products[p.ID] = p
	return p, nil
}
