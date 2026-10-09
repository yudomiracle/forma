package main

import (
	"sort"
	"sync"
	"time"
)

type Request struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type RequestStore struct {
	mu       sync.RWMutex
	nextID   int
	requests map[int]Request
}

func NewRequestStore() *RequestStore {
	return &RequestStore{
		nextID:   1,
		requests: make(map[int]Request),
	}
}

func (s *RequestStore) List() []Request {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]Request, 0, len(s.requests))
	for _, r := range s.requests {
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func (s *RequestStore) Get(id int) (Request, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.requests[id]
	return r, ok
}

func (s *RequestStore) Create(r Request) Request {
	s.mu.Lock()
	defer s.mu.Unlock()

	r.ID = s.nextID
	r.Status = "new"
	r.CreatedAt = time.Now()
	s.requests[r.ID] = r
	s.nextID++
	return r
}

func (s *RequestStore) Update(id int, r Request) (Request, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	old, ok := s.requests[id]
	if !ok {
		return Request{}, false
	}
	r.ID = id
	r.CreatedAt = old.CreatedAt
	s.requests[id] = r
	return r, true
}

func (s *RequestStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.requests[id]; !ok {
		return false
	}
	delete(s.requests, id)
	return true
}
