package web_server

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
	"encoding/json"
	"net/http"
	"strings"
)

type AuthRouteBuilder struct {
	authService ports.AuthService
}

func (ar AuthRouteBuilder) Build() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", ar.Login)
	mux.HandleFunc("POST /register", ar.Register)
	mux.HandleFunc("POST /verify", ar.Verify)
	mux.HandleFunc("POST /ticket/generate", ar.GenerateTicket)
	mux.HandleFunc("POST /ticket/claim", ar.ClaimTicket)
	return mux
}

func (ar AuthRouteBuilder) Login(w http.ResponseWriter, r *http.Request) {
	var body LoginRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := ar.authService.Login(r.Context(), ports.LoginRequest{
		Username: body.Username,
		Password: body.Password,
	})
	if err != nil {
		println(err.Error())
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(TokenResponse{
		Token: token.EncryptedToken,
	})
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Write(res)
}

func (ar AuthRouteBuilder) Register(w http.ResponseWriter, r *http.Request) {
	var body RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := ar.authService.Register(r.Context(), ports.RegisterRequest{
		Username: body.Username,
		Password: body.Password,
	})
	if err != nil {
		println(err.Error())
		http.Error(w, "Registration failed", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(TokenResponse{
		Token: token.EncryptedToken,
	})
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Write(res)
}

func (ar AuthRouteBuilder) Verify(w http.ResponseWriter, r *http.Request) {
	var body VerifyRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := ar.authService.Verify(r.Context(), ports.VerifyRequest{
		EncryptedTokenToken: body.Token,
	})
	if err != nil {
		println(err.Error())
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(TokenResponse{
		Token: token.EncryptedToken,
	})
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Write(res)
}

func (ar AuthRouteBuilder) GenerateTicket(w http.ResponseWriter, r *http.Request) {
	authToken := normalizeAuthorizationToken(r.Header.Get("Authorization"))
	if authToken == "" {
		http.Error(w, "Missing authorization token", http.StatusUnauthorized)
		return
	}

	token, err := ar.authService.Verify(r.Context(), ports.VerifyRequest{
		EncryptedTokenToken: authToken,
	})
	if err != nil {
		println(err.Error())
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	ticket, err := ar.authService.GenerateTicket(r.Context(), ports.GenerateTokenCommand{
		AuthenticatedCommand: ports.AuthenticatedCommand{
			Token: token,
		},
	})
	if err != nil {
		println(err.Error())
		http.Error(w, "Failed to generate ticket", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(TicketResponse{
		ID:           ticket.ID,
		SignedTicket: ticket.SignedTicket,
		UserID:       ticket.Claims.UserID,
		Claimed:      ticket.Claims.Claimed,
	})
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Write(res)
}

func (ar AuthRouteBuilder) ClaimTicket(w http.ResponseWriter, r *http.Request) {
	authToken := normalizeAuthorizationToken(r.Header.Get("Authorization"))
	if authToken == "" {
		http.Error(w, "Missing authorization token", http.StatusUnauthorized)
		return
	}

	var body ClaimTicketRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := ar.authService.Verify(r.Context(), ports.VerifyRequest{
		EncryptedTokenToken: authToken,
	})
	if err != nil {
		println(err.Error())
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	err = ar.authService.ClaimTicket(r.Context(), ports.ClaimTicketCommand{
		Ticket: ports.Ticket{
			Ticket: domain.Ticket{
				ID:           body.Ticket.ID,
				SignedTicket: body.Ticket.SignedTicket,
			},
		},
		AuthenticatedCommand: ports.AuthenticatedCommand{
			Token: token,
		},
	})
	if err != nil {
		println(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(SuccessResponse{
		Message: "Ticket claimed successfully",
	})
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	w.Write(res)
}

func normalizeAuthorizationToken(authorizationHeader string) string {
	authorizationHeader = strings.TrimSpace(authorizationHeader)
	if authorizationHeader == "" {
		return ""
	}

	parts := strings.Fields(authorizationHeader)
	if len(parts) >= 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.Trim(parts[1], "\"")
	}

	return strings.Trim(authorizationHeader, "\"")
}

func NewRouteBuilder(authService ports.AuthService) AuthRouteBuilder {
	return AuthRouteBuilder{
		authService: authService,
	}
}
