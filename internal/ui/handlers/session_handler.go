package handlers

import (
	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
	"encoding/json"
	"net/http"
)

type SessionHandler struct {
	sessionRepo ports.SessionRepository
}

func NewSessionHandler(repo ports.SessionRepository) *SessionHandler {
	return &SessionHandler{sessionRepo: repo}
}

func (h *SessionHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	var session entities.Session
	if err := json.NewDecoder(r.Body).Decode(&session); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := h.sessionRepo.Create(r.Context(), &session); err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(session)
}

func (h *SessionHandler) GetSessionByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing session ID", http.StatusBadRequest)
		return
	}
	session, err := h.sessionRepo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

func (h *SessionHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing session ID", http.StatusBadRequest)
		return
	}
	if err := h.sessionRepo.Delete(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete session", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
