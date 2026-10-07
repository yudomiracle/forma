package main

import (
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
