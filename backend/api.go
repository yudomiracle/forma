package main

import "github.com/jackc/pgx/v5/pgxpool"

// API собирает все хранилища в одном месте.
// Обработчики это методы API, поэтому у каждого есть доступ к данным.
type API struct {
	products   *ProductStore
	categories *CategoryStore
	orders     *OrderStore
	admins     *AdminStore
	notifier   *Notifier
	partners   *PartnerStore
	content    *ContentStore
	jwtSecret  []byte

	uploadsDir string // папка с загруженными картинками
	uploadsDB  *pgxpool.Pool // постоянное хранилище для облачного запуска
}
