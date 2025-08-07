package auth

import (
	"sync"
)

type TokenStore struct {
	mu    sync.Mutex
	store map[int64]string
}

func NewTokenStore() *TokenStore {
	return &TokenStore{
		store: make(map[int64]string),
	}
}

func (s *TokenStore) Save(userID int64, token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[userID] = token
}

func (s *TokenStore) Get(userID int64) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tok, ok := s.store[userID]
	return tok, ok
}
