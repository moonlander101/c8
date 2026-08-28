package web

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/moonlander101/c8-chat/internal/ports"
)

type HTTPHandler struct {
	service ports.ChatServicePort
	logger  *slog.Logger
}

func NewHTTPHandler(service ports.ChatServicePort, logger *slog.Logger) *HTTPHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &HTTPHandler{
		service: service,
		logger:  logger.With(slog.String("component", "http_handler")),
	}
}

func (h *HTTPHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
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

func (h *HTTPHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}

	serverID := r.URL.Query().Get("server_id")
	if serverID == "" {
		writeJSON(w, "missing server_id query parameter", http.StatusBadRequest)
		return
	}

	categoryID := r.URL.Query().Get("category_id")
	if categoryID == "" {
		writeJSON(w, "missing category_id query parameter", http.StatusBadRequest)
		return
	}

	channelID := r.URL.Query().Get("channel_id")
	if channelID == "" {
		writeJSON(w, "missing channel_id query parameter", http.StatusBadRequest)
		return
	}

	page := 1
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	count := 50
	if countStr := r.URL.Query().Get("count"); countStr != "" {
		if c, err := strconv.Atoi(countStr); err == nil && c > 0 && c <= 100 {
			count = c
		}
	}

	req := ListMessagesRequest{
		ServerID:   serverID,
		CategoryID: categoryID,
		ChannelID:  channelID,
		Page:       page,
		Count:      count,
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.service.ListMessages(r.Context(), req.ToCommand(user.ID))
	if err != nil {
		writeError(w, err)
		return
	}

	var responseDTO ListMessagesResponse
	responseDTO.FromServiceResponse(result)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responseDTO)
}

func (h *HTTPHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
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
	responseDTO.FromServiceResponse(result)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(responseDTO)
}

func (h *HTTPHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}

	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateCategory(r.Context(), req.ToCommand(user.ID))
	if err != nil {
		writeError(w, err)
		return
	}

	responseDTO := FromServiceResponse(result)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(responseDTO)
}
