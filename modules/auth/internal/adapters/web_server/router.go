package web_server

import (
	"c8/modules/auth/ports"
	"encoding/json"
	"net/http"
)

type AuthRouteBuilder struct {
	authService ports.AuthService
}

func (ar AuthRouteBuilder) Build() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", ar.Login)
	mux.HandleFunc("POST /register", ar.Register)
	mux.HandleFunc("POST /verify", ar.Verify)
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
		Token: body.Token,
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

func NewRouteBuilder(authService ports.AuthService) AuthRouteBuilder {
	return AuthRouteBuilder{
		authService: authService,
	}
}
