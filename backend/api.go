package main

// API собирает все хранилища в одном месте.
// Обработчики это методы API, поэтому у каждого есть доступ к данным.
type API struct {
	products  *ProductStore
	requests  *RequestStore
	admins    *AdminStore
	jwtSecret []byte
}
