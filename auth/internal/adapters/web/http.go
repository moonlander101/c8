package web

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
)

type HTTPHandler struct {
	service       ports.AuthService
	ticketService ports.TicketService
	tokenProvider ports.AuthTokenProvider
	logger        *slog.Logger
}

func NewHTTPHandler(service ports.AuthService, ticketService ports.TicketService, tokenProvider ports.AuthTokenProvider, logger *slog.Logger) *HTTPHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &HTTPHandler{
		service:       service,
		ticketService: ticketService,
		tokenProvider: tokenProvider,
		logger:        logger.With(slog.String("component", "http_handler")),
	}
}

func (h *HTTPHandler) Register(w http.ResponseWriter, r *http.Request) {
	var cmd ports.RegisterCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	err := h.service.Register(r.Context(), cmd)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
}

func (h *HTTPHandler) Login(w http.ResponseWriter, r *http.Request) {
	var cmd ports.LoginCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	result, err := h.service.Login(r.Context(), cmd)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *HTTPHandler) IssueTicket(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		writeError(w, r.Context(), domain.ErrMissingAuthorization, h.logger)
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		writeError(w, r.Context(), domain.ErrInvalidToken, h.logger)
		return
	}

	ticket, err := h.ticketService.IssueTicket(r.Context(), tokenString)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"ticket": ticket.ID})
}

func (h *HTTPHandler) ClaimTicket(w http.ResponseWriter, r *http.Request) {
	var req ports.ClaimTicketCommand

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	ticket, err := h.ticketService.ClaimTicket(r.Context(), req)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ticket)
}

func (h *HTTPHandler) VerifyToken(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		writeError(w, r.Context(), domain.ErrMissingAuthorization, h.logger)
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		writeError(w, r.Context(), domain.ErrInvalidToken, h.logger)
		return
	}

	authToken, err := h.tokenProvider.ValidateToken(tokenString)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(authToken)
}

func (h *HTTPHandler) LoginServiceAccount(w http.ResponseWriter, r *http.Request) {
	var cmd ports.LoginServiceAccountCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	res, err := h.service.LoginServiceAccount(r.Context(), cmd)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (h *HTTPHandler) GetUsername(w http.ResponseWriter, r *http.Request) {
	authorization := r.Header.Get("Authorization")
	if authorization == "" {
		writeError(w, r.Context(), domain.ErrMissingAuthorization, h.logger)
		return
	}
	token, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok || token == "" {
		writeError(w, r.Context(), domain.ErrInvalidToken, h.logger)
		return
	}
	principal, err := h.tokenProvider.ValidateServiceAccountToken(token)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}
	if principal.Subject == "" {
		writeError(w, r.Context(), domain.ErrInvalidClaims, h.logger)
		return
	}
	username, err := h.service.GetUsername(r.Context(), r.PathValue("user_id"))
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"username": username})
}
