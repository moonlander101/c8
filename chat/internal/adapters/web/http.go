package web

import (
	"encoding/json"
	"net/http"

	"github.com/moonlander101/c8-chat/internal/ports"
)

type HTTPHandler struct {
	service      ports.ChatServicePort
	authProvider ports.AuthProvider
}

func NewHTTPHandler(service ports.ChatServicePort, authProvider ports.AuthProvider) *HTTPHandler {
	return &HTTPHandler{
		service:      service,
		authProvider: authProvider,
	}
}

func (h *HTTPHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	serverID := r.URL.Query().Get("server_id")
	if serverID == "" {
		writeJSON(w, "missing server_id query parameter", http.StatusBadRequest)
		return
	}

	req := ListCategoriesRequest{ServerID: serverID}
	if err := req.Validate(); err != nil {
		writeJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	categories, err := h.service.ListCategories(r.Context(), req.ToQuery(user.ID))
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ToCategoryResponses(categories))
}

func (h *HTTPHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	var req CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateMessage(r.Context(), req.ToCommand(user.ID))
	if err != nil {
		writeError(w, err)
		return
	}

	var responseDTO CreateMessageResponse
	responseDTO.FromResponse(result)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(responseDTO)
}
