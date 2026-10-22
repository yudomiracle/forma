package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	secret, err := loadJWTSecret()
	if err != nil {
		log.Fatal(err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL must be set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := connectDB(ctx, dbURL)
	cancel()
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()
	log.Println("database connected")

	api := &API{
		furniture: NewFurnitureStore(),
		requests:  NewRequestStore(),
		admins:    NewAdminStore(pool),
		jwtSecret: secret,
	}

	if err := api.seedAdmin(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// ---- публичные ----
	mux.HandleFunc("GET /api/products", api.listFurniture)
	mux.HandleFunc("GET /api/products/{id}", api.getFurniture)
	mux.HandleFunc("POST /api/orders", api.createRequest)

	// ---- вход и выход админа ----
	mux.HandleFunc("POST /api/admin/auth/login", api.login)
	mux.HandleFunc("POST /api/admin/auth/logout", api.requireAuth(api.logout))

	// ---- админские: товары ----
	mux.HandleFunc("GET /api/admin/products", api.requireAuth(api.listFurniture))
	mux.HandleFunc("POST /api/admin/products", api.requireAuth(api.createFurniture))
	mux.HandleFunc("PUT /api/admin/products/{id}", api.requireAuth(api.updateFurniture))
	mux.HandleFunc("DELETE /api/admin/products/{id}", api.requireAuth(api.deleteFurniture))

	// ---- админские: заявки ----
	mux.HandleFunc("GET /api/admin/orders", api.requireAuth(api.listRequests))
	mux.HandleFunc("GET /api/admin/orders/{id}", api.requireAuth(api.getRequest))
	mux.HandleFunc("PATCH /api/admin/orders/{id}", api.requireAuth(api.updateRequestStatus))

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      logging(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("listening on :8080")
	log.Fatal(srv.ListenAndServe())
}
