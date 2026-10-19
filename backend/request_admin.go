package main

import "net/http"

var validStatuses = map[string]bool{
	"new":         true,
	"in_progress": true,
	"done":        true,
}

func (s *RequestStore) UpdateStatus(id int, status string) (Request, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.requests[id]
	if !ok {
		return Request{}, false
	}
	r.Status = status
	s.requests[id] = r
	return r, true
}

type statusInput struct {
	Status string `json:"status"`
}

func (a *API) getRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	req, found := a.requests.Get(id)
	if !found {
		writeError(w, http.StatusNotFound, "request not found")
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func (a *API) updateRequestStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in statusInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if !validStatuses[in.Status] {
		writeError(w, http.StatusBadRequest, "status must be one of: new, in_progress, done")
		return
	}
	updated, found := a.requests.UpdateStatus(id, in.Status)
	if !found {
		writeError(w, http.StatusNotFound, "request not found")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) deleteRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if !a.requests.Delete(id) {
		writeError(w, http.StatusNotFound, "request not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
