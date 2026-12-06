package web

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/moonlander101/c8-common/upload"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type HTTPHandler struct {
	workspaceService ports.WorkspaceService
	authProvider     ports.AuthProvider
	logger           *slog.Logger
}

func NewHTTPHandler(workspaceService ports.WorkspaceService, authProvider ports.AuthProvider, logger *slog.Logger) *HTTPHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &HTTPHandler{
		workspaceService: workspaceService,
		authProvider:     authProvider,
		logger:           logger.With(slog.String("component", "http_handler")),
	}
}

func (h *HTTPHandler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, upload.MaxImageUploadBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	banner, err := readWorkspaceImage(r, "banner")
	if err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	icon, err := readWorkspaceIcon(r, r.Form)
	if err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	cmd := ports.CreateWorkspaceCommand{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		Access:      r.FormValue("access"),
		Categories:  r.Form["categories"],
		Banner:      banner,
		Icon:        icon,
	}

	result, err := h.workspaceService.CreateWorkspace(r.Context(), user, cmd)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	statusURL := "/workspaces/" + url.PathEscape(result.ID) + "/provisioning"
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", statusURL)
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(WorkspaceProvisioningResponse{
		ID: result.ID, ProvisioningStatus: result.ProvisioningStatus, StatusURL: statusURL,
	})
}

func (h *HTTPHandler) GetProvisioningStatus(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{TokenHeader: r.Header.Get("Authorization")})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}
	id := r.PathValue("id")
	status, err := h.workspaceService.GetProvisioningStatus(r.Context(), user, id)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(WorkspaceProvisioningResponse{ID: id, ProvisioningStatus: status})
}

func (h *HTTPHandler) UpdateWorkspaceSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, err := h.authProvider.VerifyToken(ctx, ports.VerifyTokenCmd{TokenHeader: r.Header.Get("Authorization")})
	if err != nil {
		writeError(w, ctx, err, h.logger)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, upload.MaxImageUploadBytes)
	if err := r.ParseMultipartForm(upload.MaxImageUploadBytes); err != nil {
		writeError(w, ctx, fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	banner, err := readWorkspaceImage(r, "banner")
	if err != nil {
		writeError(w, ctx, fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}
	icon, err := readWorkspaceIcon(r, r.PostForm)
	if err != nil {
		writeError(w, ctx, fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	cmd := ports.UpdateWorkspaceSettingsCommand{
		Banner: banner,
		Icon:   icon,
	}
	if values := r.PostForm["description"]; len(values) > 0 {
		cmd.Description = &values[0]
	}
	if values := r.PostForm["access"]; len(values) > 0 {
		cmd.Access = &values[0]
	}
	if values := r.PostForm["remove_banner"]; len(values) > 0 {
		cmd.RemoveBanner, err = strconv.ParseBool(values[0])
		if err != nil {
			writeError(w, ctx, domain.ErrInvalidInput, h.logger)
			return
		}
	}
	workspace, err := h.workspaceService.UpdateWorkspaceSettings(ctx, user, r.PathValue("id"), cmd)
	if err != nil {
		writeError(w, ctx, err, h.logger)
		return
	}

	iconURLs := h.resolveIconURLs(ctx, user, []*domain.Workspace{workspace})
	var bannerRef string
	if workspace.Metadata.BannerID != "" {
		bannerRef, err = h.workspaceService.GetMediaURL(ctx, user, workspace.Metadata.BannerID)
		if err != nil {
			h.logger.WarnContext(ctx, "failed to resolve workspace banner URL", slog.Any("err", err), slog.String("workspace_id", workspace.ID))
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(WorkspaceSettingsResponse{
		Workspace: ToGetWorkspaceResponse(workspace, iconURLs),
		BannerRef: bannerRef,
	})
}

func readWorkspaceImage(r *http.Request, field string) (*ports.WorkspaceFile, error) {
	file, err := upload.ReadOptionalFile(r, field)
	if err != nil || file == nil {
		return nil, err
	}
	return &ports.WorkspaceFile{Name: file.Name, Data: file.Data}, nil
}

func readWorkspaceIcon(r *http.Request, values url.Values) (*ports.WorkspaceIconInput, error) {
	file, err := readWorkspaceImage(r, "icon")
	if err != nil {
		return nil, err
	}
	colors := values["icon_background_color"]
	if file == nil && !values.Has("icon_urn") && len(colors) == 0 {
		return nil, nil
	}
	icon := &ports.WorkspaceIconInput{Upload: file, PresetURN: values.Get("icon_urn")}
	if len(colors) > 0 {
		icon.BackgroundColor = &colors[0]
	}
	return icon, nil
}

func (h *HTTPHandler) GetWorkspaceByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, r.Context(), fmt.Errorf("%w: missing id path parameter", domain.ErrInvalidInput), h.logger)
		return
	}

	result, err := h.workspaceService.GetWorkspace(r.Context(), id)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ToGetWorkspaceResponse(result, nil))
}

func (h *HTTPHandler) GetWorkspaceDetails(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	workspaceID := r.PathValue("id")
	if workspaceID == "" {
		writeError(w, r.Context(), fmt.Errorf("%w: missing id path parameter", domain.ErrInvalidInput), h.logger)
		return
	}

	result, err := h.workspaceService.GetWorkspaceDetails(r.Context(), user, workspaceID)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(WorkspaceDetailsResponse{
		ID:        result.ID,
		BannerRef: result.BannerRef,
	})
}

func (h *HTTPHandler) GetAllPublicWorkspaces(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 0
	}
	pageSize, err := strconv.Atoi(r.URL.Query().Get("page_size"))
	if err != nil {
		pageSize = 0
	}

	query := ports.PaginatedQuery{Page: int64(page), PageSize: int64(pageSize)}
	workspaces, err := h.workspaceService.GetAllPublicWorkspaces(r.Context(), user, query)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}
	res := ToGetAllPublicWorkspacesResponse(workspaces, h.resolveIconURLs(r.Context(), user, workspaces))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *HTTPHandler) GetUserWorkspaces(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, r.Context(), fmt.Errorf("%w: missing user_id query parameter", domain.ErrInvalidInput), h.logger)
		return
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 0
	}
	pageSize, err := strconv.Atoi(r.URL.Query().Get("page_size"))
	if err != nil {
		pageSize = 0
	}

	query := ports.PaginatedQuery{Page: int64(page), PageSize: int64(pageSize)}
	workspaces, err := h.workspaceService.GetWorkspacesByUserID(r.Context(), user, userID, query)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}
	res := ToGetAllPublicWorkspacesResponse(workspaces, h.resolveIconURLs(r.Context(), user, workspaces))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *HTTPHandler) GetMedia(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		writeError(w, r.Context(), fmt.Errorf("%w: missing id path parameter", domain.ErrInvalidInput), h.logger)
		return
	}

	url, err := h.workspaceService.GetMediaURL(r.Context(), user, id)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func (h *HTTPHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r.Context(), fmt.Errorf("%w: %w", domain.ErrInvalidInput, err), h.logger)
		return
	}

	role := ""
	if req.Role != nil {
		role = *req.Role
	}

	err = h.workspaceService.AddMember(r.Context(), user, ports.AddMemberCommand{
		WorkspaceID: req.WorkspaceID,
		UserID:      req.UserID,
		Role:        role,
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	writeJSON(w, "member added successfully", http.StatusOK)
}

func (h *HTTPHandler) JoinWorkspace(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	user, err := h.authProvider.VerifyToken(ctx, ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	workspaceID := r.PathValue("id")
	if workspaceID == "" {
		writeError(w, r.Context(), fmt.Errorf("%w: missing id path parameter", domain.ErrInvalidInput), h.logger)
		return
	}

	if err := h.workspaceService.JoinWorkspace(ctx, user, workspaceID); err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	writeJSON(w, "joined workspace successfully", http.StatusOK)
}

func (h *HTTPHandler) CheckMembership(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	workspaceID := r.PathValue("id")
	if workspaceID == "" {
		writeError(w, r.Context(), fmt.Errorf("%w: missing id path parameter", domain.ErrInvalidInput), h.logger)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, r.Context(), fmt.Errorf("%w: missing user_id query parameter", domain.ErrInvalidInput), h.logger)
		return
	}

	isMember, err := h.workspaceService.IsMember(r.Context(), user, workspaceID, userID)
	if err != nil {
		writeError(w, r.Context(), err, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MembershipResponse{IsMember: isMember})
}

func (h *HTTPHandler) resolveIconURLs(ctx context.Context, user ports.User, workspaces []*domain.Workspace) map[string]string {
	iconURLs := make(map[string]string)
	for _, ws := range workspaces {
		if ws.Metadata.IconType == domain.IconTypeUpload && ws.Metadata.IconRef != "" {
			url, err := h.workspaceService.GetMediaURL(ctx, user, ws.Metadata.IconRef)
			if err != nil {
				log.Printf("failed to resolve icon URL for media %s: %v", ws.Metadata.IconRef, err)
				continue
			}
			iconURLs[ws.Metadata.IconRef] = url
		}
	}
	return iconURLs
}
