package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"

	"github.com/moonlander101/c8-chat/internal/ports"
	"github.com/moonlander101/c8-common/upload"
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

func (h *HTTPHandler) ListReactionUsers(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}

	messageID := r.PathValue("message_id")
	reactionID := r.PathValue("reaction_id")
	if messageID == "" || reactionID == "" {
		writeJSON(w, "message_id and reaction_id are required", http.StatusBadRequest)
		return
	}

	limit := 20
	if limitValue := r.URL.Query().Get("limit"); limitValue != "" {
		parsed, parseErr := strconv.Atoi(limitValue)
		if parseErr != nil || parsed < 1 || parsed > 50 {
			writeJSON(w, "limit must be between 1 and 50", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	result, err := h.service.ListReactionUsers(r.Context(), ports.ListReactionUsersCommand{
		MessageID:  messageID,
		ReactionID: reactionID,
		Limit:      limit,
		Cursor:     r.URL.Query().Get("cursor"),
		AuthDetails: ports.AuthDetails{
			UserID: user.ID,
		},
	})
	if err != nil {
		writeError(w, err)
		return
	}

	var response ListReactionUsersResponse
	response.FromServiceResponse(result)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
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

func (h *HTTPHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	principal, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}
	if principal.Type != ports.AuthPrincipalTypeServiceAccount {
		writeJSON(w, "service account required", http.StatusForbidden)
		return
	}

	var req CreateUserRequest
	decoder := json.NewDecoder(r.Body)
	if decoder.Decode(&req) != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeJSON(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateUser(r.Context(), ports.CreateUserCommand{
		WorkspaceID: req.WorkspaceID,
		AuthUserID:  req.AuthUserID,
		Username:    req.Username,
		AuthDetails: ports.AuthDetails{UserID: principal.ID},
	})
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if result.Created {
		w.WriteHeader(http.StatusCreated)
	}
	json.NewEncoder(w).Encode(CreateUserResponse{
		WorkspaceID: result.WorkspaceID,
		ID:          result.ID,
		Username:    result.Username,
		RoleID:      result.RoleID,
	})
}

func (h *HTTPHandler) InitializeWorkspace(w http.ResponseWriter, r *http.Request) {
	principal, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}
	canInitialize := slices.Contains(principal.Scopes, "chat:workspaces:initialize") || slices.Contains(principal.Scopes, "chat:*")
	if principal.Type != ports.AuthPrincipalTypeServiceAccount || !canInitialize {
		writeJSON(w, "workspace initialization scope required", http.StatusForbidden)
		return
	}

	var req InitializeWorkspaceRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	if decoder.Decode(&req) != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeJSON(w, "invalid request body", http.StatusBadRequest)
		return
	}
	owner, err := h.service.InitializeWorkspace(r.Context(), ports.InitializeWorkspaceCommand{
		WorkspaceID:   r.PathValue("id"),
		OwnerUserID:   req.OwnerUserID,
		OwnerUsername: req.OwnerUsername,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CreateUserResponse{
		WorkspaceID: owner.WorkspaceID,
		ID:          owner.ID,
		Username:    owner.Username,
		RoleID:      owner.RoleID,
	})
}

func (h *HTTPHandler) CreateChannel(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}

	var req CreateChannelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateChannel(r.Context(), req.ToCommand(user.ID))
	if err != nil {
		writeError(w, err)
		return
	}

	responseDTO := ToChannelResponse(result.Channel)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(responseDTO)
}

func (h *HTTPHandler) UploadMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, upload.MaxImageUploadBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, err)
		return
	}

	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}

	file, err := upload.ReadFile(r, "file")
	if err != nil {
		writeJSON(w, "missing file", http.StatusBadRequest)
		return
	}

	serverID := r.FormValue("server_id")
	channelID := r.FormValue("channel_id")
	if serverID == "" || channelID == "" {
		writeJSON(w, "server_id and channel_id are required", http.StatusBadRequest)
		return
	}

	result, err := h.service.UploadMedia(r.Context(), ports.UploadMediaCommand{
		ServerID:  serverID,
		ChannelID: channelID,
		File: ports.MediaInput{
			Name: file.Name,
			Data: file.Data,
		},
		AuthDetails: ports.AuthDetails{
			UserID: user.ID,
		},
	})
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(UploadMediaResponse{MediaID: result.MediaID})
}

func (h *HTTPHandler) GetMedia(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.AuthorizeRequest(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, err)
		return
	}

	mediaID := r.PathValue("id")
	if mediaID == "" {
		writeJSON(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	url, err := h.service.GetMediaURL(r.Context(), ports.GetMediaCommand{
		MediaID: mediaID,
		AuthDetails: ports.AuthDetails{
			UserID: user.ID,
		},
	})
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": url})
}
