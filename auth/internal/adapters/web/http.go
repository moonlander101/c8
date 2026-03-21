package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/moonlander101/c8-auth/internal/ports"
)

type HTTPHandler struct {
	service       ports.AuthService
	ticketService ports.TicketService
	tokenProvider ports.AuthTokenProvider
}

func NewHTTPHandler(service ports.AuthService, ticketService ports.TicketService, tokenProvider ports.AuthTokenProvider) *HTTPHandler {
	return &HTTPHandler{
		service:       service,
		ticketService: ticketService,
		tokenProvider: tokenProvider,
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

func (h *HTTPHandler) IssueTicket(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing authorization header", http.StatusUnauthorized)
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
		return
	}

	ticket, err := h.ticketService.IssueTicket(r.Context(), tokenString)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"ticket": ticket.ID})
}

func (h *HTTPHandler) ClaimTicket(w http.ResponseWriter, r *http.Request) {
	var req ports.ClaimTicketCommand

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ticket, err := h.ticketService.ClaimTicket(r.Context(), req)
	if err != nil {
		if err.Error() == "ticket not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else if err.Error() == "ticket expired" {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else if err.Error() == "ticket already claimed" {
			http.Error(w, err.Error(), http.StatusConflict)
		} else if err.Error() == "invalid token" {
			http.Error(w, err.Error(), http.StatusUnauthorized)
		} else if err.Error() == "ticket does not belong to user" {
			http.Error(w, err.Error(), http.StatusForbidden)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ticket)
}

func (h *HTTPHandler) VerifyToken(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing authorization header", http.StatusUnauthorized)
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
		return
	}

	authToken, err := h.tokenProvider.ValidateToken(tokenString)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(authToken)
}
