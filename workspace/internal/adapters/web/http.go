package web

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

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
	if err := r.ParseMultipartForm(1024 * 1024 * 1024 * 10); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	user, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	bannerFile, err := optionalUploadedFile(r, "banner")
	if err != nil {
		log.Println("Error reading banner file: ", err)
		res := GenericResponsePayload("invalid banner file", http.StatusBadRequest)
		http.Error(w, string(res.Response), res.Code)
		return
	}

	var banner *ports.WorkspaceFile
	if bannerFile != nil {
		banner = &ports.WorkspaceFile{Name: bannerFile.Name, Data: bannerFile.Data}
	}

	iconFile, err := optionalUploadedFile(r, "icon")
	if err != nil {
		log.Println("Error reading icon file: ", err)
		res := GenericResponsePayload("invalid icon file", http.StatusBadRequest)
		http.Error(w, string(res.Response), res.Code)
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
		banner, icon,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.workspaceService.CreateWorkspace(r.Context(), *cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ToGetWorkspaceResponse(result, h.resolveIconURLs(r.Context(), []*domain.Workspace{result})))
}

func (h *HTTPHandler) GetWorkspaceByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	result, err := h.workspaceService.GetWorkspace(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if result == nil {
		http.Error(w, "workspace not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ToGetWorkspaceResponse(result, h.resolveIconURLs(r.Context(), []*domain.Workspace{result})))
}

func (h *HTTPHandler) GetWorkspaceDetails(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	workspaceID := r.PathValue("id")
	if workspaceID == "" {
		http.Error(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	result, err := h.workspaceService.GetWorkspaceDetails(r.Context(), workspaceID, user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrAccessDenied) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(WorkspaceDetailsResponse{
		ID:        result.ID,
		BannerRef: result.BannerRef,
	})
}

func (h *HTTPHandler) GetAllPublicWorkspaces(w http.ResponseWriter, r *http.Request) {
	_, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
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
	workspaces, err := h.workspaceService.GetAllPublicWorkspaces(r.Context(), query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res := ToGetAllPublicWorkspacesResponse(workspaces, h.resolveIconURLs(r.Context(), workspaces))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *HTTPHandler) GetUserWorkspaces(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "missing user_id query parameter", http.StatusBadRequest)
		return
	}
	if user.ID != userID {
		http.Error(w, "forbidden", http.StatusForbidden)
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
	workspaces, err := h.workspaceService.GetWorkspacesByUserID(r.Context(), userID, query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res := ToGetAllPublicWorkspacesResponse(workspaces, h.resolveIconURLs(r.Context(), workspaces))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *HTTPHandler) GetMedia(w http.ResponseWriter, r *http.Request) {
	_, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing id path parameter", http.StatusBadRequest)
		return
	}

	url, err := h.workspaceService.GetMediaURL(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func (h *HTTPHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	user, err := h.authProvider.VerifyToken(ports.VerifyTokenCmd{
		TokenHeader: r.Header.Get("Authorization"),
	})
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		res := GenericResponsePayload("invalid request body", http.StatusBadRequest)
		http.Error(w, string(res.Response), res.Code)
		return
	}

	role := ""
	if req.Role != nil {
		role = *req.Role
	}

	err = h.workspaceService.AddMember(r.Context(), ports.AddMemberCommand{
		OwnerID:     user.ID,
		WorkspaceID: req.WorkspaceID,
		UserID:      req.UserID,
		Role:        role,
	})
	if err != nil {
		res := GenericResponsePayload(err.Error(), http.StatusInternalServerError)
		http.Error(w, string(res.Response), res.Code)
		return
	}

	createRes := GenericResponsePayload("member added successfully", http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(createRes.Response)
}

func (h *HTTPHandler) resolveIconURLs(ctx context.Context, workspaces []*domain.Workspace) map[string]string {
	iconURLs := make(map[string]string)
	for _, ws := range workspaces {
		if ws.Metadata.IconType == domain.IconTypeUpload && ws.Metadata.IconRef != "" {
			url, err := h.workspaceService.GetMediaURL(ctx, ws.Metadata.IconRef)
			if err != nil {
				log.Printf("failed to resolve icon URL for media %s: %v", ws.Metadata.IconRef, err)
				continue
			}
			iconURLs[ws.Metadata.IconRef] = url
		}
	}
	return iconURLs
}
