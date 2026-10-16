package main

import "net/http"

type API struct {
	furniture *FurnitureStore
	requests  *RequestStore
	admins    *AdminStore
	jwtSecret []byte
}

type furnitureInput struct {
	Name      string `json:"name"`
	Category  string `json:"category"`
	Price     int    `json:"price"`
	Remainder int    `json:"remainder"`
	Status    string `json:"status"`
}

func (in furnitureInput) valid() string {
	if in.Name == "" {
		return "Name is required"
	}
	if in.Price < 0 {
		return "price must not be negative"
	}
	if in.Remainder < 0 {
		return "remainder must not be negative"
	}
	return ""
}

func (in furnitureInput) toFurniture() Furniture {
	return Furniture{
		Name:      in.Name,
		Category:  in.Category,
		Price:     in.Price,
		Remainder: in.Remainder,
		Status:    in.Status,
	}
}

// GET furniture
func (a *API) listFurniture(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.furniture.List())
}

// GET furniture/id
func (a *API) getFurniture(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	f, found := a.furniture.Get(id)
	if !found {
		writeError(w, http.StatusNotFound, "furniture not found")
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// POST furniture/id
func (a *API) createFurniture(w http.ResponseWriter, r *http.Request) {
	var in furnitureInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if msg := in.valid(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	created := a.furniture.Create(in.toFurniture())
	writeJSON(w, http.StatusCreated, created)
}

// PUT furniture/id
func (a *API) updateFurniture(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in furnitureInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if msg := in.valid(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	updated, found := a.furniture.Update(id, in.toFurniture())
	if !found {
		writeError(w, http.StatusNotFound, "furniture not found")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// DELETE furniture/id
func (a *API) deleteFurniture(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if !a.furniture.Delete(id) {
		writeError(w, http.StatusNotFound, "furniture not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
