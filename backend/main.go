package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	secret, err := loadJWTSecret()
	if err != nil {
		log.Fatal(err)
	}

	api := &API{
		furniture: NewFurnitureStore(),
		requests:  NewRequestStore(),
		admins:    NewAdminStore(),
		jwtSecret: secret,
	}

	if err := api.seedAdmin(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /furniture", api.listFurniture)
	mux.HandleFunc("POST /furniture", api.createFurniture)
	mux.HandleFunc("GET /furniture/{id}", api.getFurniture)
	mux.HandleFunc("PUT /furniture/{id}", api.updateFurniture)
	mux.HandleFunc("DELETE /furniture/{id}", api.deleteFurniture)
	mux.HandleFunc("POST /requests", api.createRequest)
	mux.HandleFunc("GET /admin/requests", api.listRequests)
	mux.HandleFunc("POST /admin/login", api.login)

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
