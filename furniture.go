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
