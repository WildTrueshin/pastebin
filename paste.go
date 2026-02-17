package main

import (
	"sync"
	"time"
)

type Paste struct {
	ID        string
	data      string
	CreatedAt time.Time
	TTL       time.Duration
}

type Storage struct {
	data map[string]Paste
	mu   *sync.RWMutex
}

func (s *App) Get(ID string) (Paste, bool) {
	s.storage.mu.RLock()
	defer s.storage.mu.RUnlock()

	val, ok := s.storage.data[ID]
	return val, ok
}

func (s *App) Set(p Paste) {
	s.storage.mu.Lock()
	defer s.storage.mu.Unlock()

	s.storage.data[p.ID] = p
}

func (s *App) Delete(ID string) {
	s.storage.mu.Lock()
	defer s.storage.mu.Unlock()

	delete(s.storage.data, ID)
}
