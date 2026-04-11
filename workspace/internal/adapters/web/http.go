package web

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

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

	bannerData, bannerFilename, err := readUploadedFile(r, "banner")
	if err != nil {
		log.Println("Error reading banner file: ", err)
		res := GenericResponsePayload("invalid banner file", http.StatusBadRequest)
		http.Error(w, string(res.Response), res.Code)
		return
	}

	iconData, iconFilename, err := readUploadedFile(r, "icon")
	if err != nil {
		log.Println("Error reading icon file: ", err)
		res := GenericResponsePayload("invalid icon file", http.StatusBadRequest)
		http.Error(w, string(res.Response), res.Code)
		return
	}

	access := r.FormValue("access")
	if access == "" {
		access = "private"
	}

	cmd := ports.CreateWorkspaceCommand{
		Name:    r.FormValue("name"),
		OwnerID: user.ID,
		Access:  access,
		Metadata: ports.WorkspaceMetadata{
			Description: r.FormValue("description"),
			Banner: ports.WorkspaceFile{
				Name: bannerFilename,
				Data: bannerData,
			},
			Icon: ports.WorkspaceFile{
				Name: iconFilename,
				Data: iconData,
			},
			IconBackgroundColor: r.FormValue("icon_background_color"),
		},
	}

	if cmd.Name == "" || cmd.OwnerID == "" {
		log.Println("Invalid command : ", cmd.Metadata.Description, cmd.Name)
		http.Error(w, "name and owner_id are required", http.StatusBadRequest)
		return
	}

	result, err := h.workspaceService.CreateWorkspace(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(result)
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
	json.NewEncoder(w).Encode(result)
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
	res := ToGetAllPublicWorkspacesResponse(workspaces)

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
