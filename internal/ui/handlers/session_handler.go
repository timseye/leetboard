package handlers

import (
	"encoding/json"
	"net/http"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/services"
)

type SessionHandler struct {
	sessionService *services.SessionService
}

func NewSessionHandler(service *services.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: service}
}

func (h *SessionHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	var session entities.Session
	if err := json.NewDecoder(r.Body).Decode(&session); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := h.sessionService.CreateSession(r.Context(), &session); err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(session)
}

func (h *SessionHandler) GetSessionByID(w http.ResponseWriter, r *http.Request, id string) {
	session, err := h.sessionService.GetSessionByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

func (h *SessionHandler) DeleteSession(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.sessionService.DeleteSession(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete session", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
