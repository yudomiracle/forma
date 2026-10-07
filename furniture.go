package main

import (
	"sort"
	"sync"
)

type Furniture struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Price     int    `json:"price"`
	Remainder int    `json:"remainder"`
	Status    string `json:"status"`
}

type FurnitureStore struct {
	mu        sync.RWMutex
	nextID    int
	furniture map[int]Furniture
}

func NewFurnitureStore() *FurnitureStore {
	return &FurnitureStore{
		nextID:    1,
		furniture: make(map[int]Furniture),
	}
}

func (s *FurnitureStore) List() []Furniture {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]Furniture, 0, len(s.furniture))
	for _, f := range s.furniture {
		list = append(list, f)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func (s *FurnitureStore) Get(id int) (Furniture, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.furniture[id]
	return f, ok
}

func (s *FurnitureStore) Create(f Furniture) Furniture {
	s.mu.Lock()
	defer s.mu.Unlock()

	f.ID = s.nextID
	s.furniture[f.ID] = f
	s.nextID++
	return f
}

func (s *FurnitureStore) Update(id int, f Furniture) (Furniture, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.furniture[id]; !ok {
		return Furniture{}, false
	}
	f.ID = id
	s.furniture[id] = f
	return f, true
}

func (s *FurnitureStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.furniture[id]; !ok {
		return false
	}
	delete(s.furniture, id)
	return true
}
