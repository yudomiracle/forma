package main

import (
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

type RequestStorage struct {
	mu       sync.RWMutex
	nextID   int
	requests map[int]Request
}
