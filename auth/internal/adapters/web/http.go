package web

import (
	"encoding/json"
	"net/http"

	"github.com/moonlander101/c8-auth/internal/ports"
)

type HTTPHandler struct {
	service ports.AuthService
}

func NewHTTPHandler(service ports.AuthService) *HTTPHandler {
	return &HTTPHandler{
		service: service,
	}
}

func (h *HTTPHandler) Register(w http.ResponseWriter, r *http.Request) {
	var cmd ports.RegisterCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := h.service.Register(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
}

func (h *HTTPHandler) Login(w http.ResponseWriter, r *http.Request) {
	var cmd ports.LoginCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.service.Login(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("ContentType", "application/json")
	json.NewEncoder(w).Encode(result)
}
