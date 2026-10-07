package main

import "sync"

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
