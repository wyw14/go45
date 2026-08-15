package warehouse

import (
	"sync"
	"example.com/go45/stock"
)

type Store struct {
	mu sync.RWMutex
	items map[string]stock.StockHold
}

func New() *Store { return &Store{items: make(map[string]stock.StockHold)} }

func (s *Store) Save(e stock.StockHold) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (stock.StockHold, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
