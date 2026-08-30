package web

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/moonlander101/c8-common/upload"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type HTTPHandler struct {
	workspaceService ports.WorkspaceService
	authProvider     ports.AuthProvider
}

func NewHTTPHandler(workspaceService ports.WorkspaceService, authProvider ports.AuthProvider) *HTTPHandler {
	return &HTTPHandler{
		workspaceService: workspaceService,
		authProvider:     authProvider,
	}
}

func (h *HTTPHandler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, upload.MaxImageUploadBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeJSON(w, "invalid form data", http.StatusBadRequest)
		return
	}

	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	bannerFile, err := upload.ReadOptionalFile(r, "banner")
	if err != nil {
		log.Println("Error reading banner file: ", err)
		writeJSON(w, "invalid banner file", http.StatusBadRequest)
		return
	}

	var banner *ports.WorkspaceFile
	if bannerFile != nil {
		banner = &ports.WorkspaceFile{Name: bannerFile.Name, Data: bannerFile.Data}
	}

	iconFile, err := upload.ReadOptionalFile(r, "icon")
	if err != nil {
		log.Println("Error reading icon file: ", err)
		writeJSON(w, "invalid icon file", http.StatusBadRequest)
		return
	}

	var icon *ports.WorkspaceFile
	if iconFile != nil {
		icon = &ports.WorkspaceFile{Name: iconFile.Name, Data: iconFile.Data}
	}

	access := r.FormValue("access")
	iconURN := r.FormValue("icon_urn")

	cmd, err := ports.NewCreateWorkspaceCommand(
		r.FormValue("name"), user.ID, access,
		r.FormValue("description"), iconURN,
		r.FormValue("icon_background_color"),
		r.Form["categories"],
		banner, icon,
	)
	if err != nil {
		writeError(w, err)
		return
	}

	result, err := h.workspaceService.CreateWorkspace(r.Context(), user, *cmd)
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ToGetWorkspaceResponse(result, h.resolveIconURLs(r.Context(), user, []*domain.Workspace{result})))
}

func (h *HTTPHandler) GetWorkspaceByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	result, err := h.workspaceService.GetWorkspace(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	if result == nil {
		writeJSON(w, "workspace not found", http.StatusNotFound)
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
		writeError(w, err)
		return
	}

	workspaceID := r.PathValue("id")
	if workspaceID == "" {
		writeJSON(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	result, err := h.workspaceService.GetWorkspaceDetails(r.Context(), user, workspaceID)
	if err != nil {
		writeError(w, err)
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
		writeError(w, err)
		return
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 0
	}
	pageSize, err := strconv.Atoi(r.URL.Query().Get("page_size"))
	if err != nil {
		pageSize = 10
	}

	query := ports.NewPaginatedQuery(int64(page), int64(pageSize))
	workspaces, err := h.workspaceService.GetAllPublicWorkspaces(r.Context(), user, query)
	if err != nil {
		writeError(w, err)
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
		writeError(w, err)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeJSON(w, "missing user_id query parameter", http.StatusBadRequest)
		return
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 0
	}
	pageSize, err := strconv.Atoi(r.URL.Query().Get("page_size"))
	if err != nil {
		pageSize = 10
	}

	query := ports.NewPaginatedQuery(int64(page), int64(pageSize))
	workspaces, err := h.workspaceService.GetWorkspacesByUserID(r.Context(), user, userID, query)
	if err != nil {
		writeError(w, err)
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
		writeError(w, err)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	url, err := h.workspaceService.GetMediaURL(r.Context(), user, id)
	if err != nil {
		writeError(w, err)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func (h *HTTPHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, "invalid request body", http.StatusBadRequest)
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
		writeError(w, err)
		return
	}

	writeJSON(w, "member added successfully", http.StatusOK)
}

func (h *HTTPHandler) JoinWorkspace(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	workspaceID := r.PathValue("id")
	if workspaceID == "" {
		writeJSON(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	if err := h.workspaceService.JoinWorkspace(r.Context(), user, workspaceID); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, "joined workspace successfully", http.StatusOK)
}

func (h *HTTPHandler) CheckMembership(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(r.Context(), ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	workspaceID := r.PathValue("id")
	if workspaceID == "" {
		writeJSON(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeJSON(w, "missing user_id query parameter", http.StatusBadRequest)
		return
	}

	isMember, err := h.workspaceService.IsMember(r.Context(), user, workspaceID, userID)
	if err != nil {
		writeError(w, err)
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
