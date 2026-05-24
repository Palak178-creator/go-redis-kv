package storage

import "sync"

// KVStore handles thread-safe data operations
type KVStore struct {
	mu   sync.RWMutex
	data map[string]string
}

// NewKVStore initializes and returns a new storage instance
func NewKVStore() *KVStore {
	return &KVStore{
		data: make(map[string]string),
	}
}

// Set stores a key-value pair using a Write Lock
func (s *KVStore) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

// Get retrieves a value using a Read Lock (allows concurrent reads)
func (s *KVStore) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, exists := s.data[key]
	return val, exists
}
