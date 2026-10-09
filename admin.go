package main

import (
	"sort"
	"sync"
)

type Admin struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Surname      string `json:"surname"`
	PhoneNumber  string `json:"phone"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}

type AdminStore struct {
	mu     sync.RWMutex
	nextID int
	admins map[int]Admin
}

func NewAdminStore() *AdminStore {
	return &AdminStore{
		nextID: 1,
		admins: make(map[int]Admin),
	}
}

func (s *AdminStore) List() []Admin {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]Admin, 0, len(s.admins))
	for _, a := range s.admins {
		list = append(list, a)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func (s *AdminStore) Get(id int) (Admin, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.admins[id]
	return a, ok
}

func (s *AdminStore) Create(a Admin) Admin {
	s.mu.Lock()
	defer s.mu.Unlock()

	a.ID = s.nextID
	s.admins[a.ID] = a
	s.nextID++
	return a
}

func (s *AdminStore) Update(id int, a Admin) (Admin, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.admins[id]; !ok {
		return Admin{}, false
	}
	a.ID = id
	s.admins[id] = a
	return a, true
}

func (s *AdminStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.admins[id]; !ok {
		return false
	}
	delete(s.admins, id)
	return true
}
