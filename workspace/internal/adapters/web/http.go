package web

import (
	"encoding/json"
	"net/http"

	"github.com/moonlander101/c8-workspace/internal/ports"
)

type HTTPHandler struct {
	workspaceService ports.WorkspaceService
}

func NewHTTPHandler(workspaceService ports.WorkspaceService) *HTTPHandler {
	return &HTTPHandler{workspaceService: workspaceService}
}

func (h *HTTPHandler) HandleWorkspaces(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createWorkspace(w, r)
	case http.MethodGet:
		h.getWorkspace(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *HTTPHandler) createWorkspace(w http.ResponseWriter, r *http.Request) {
	var cmd ports.CreateWorkspaceCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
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

func (h *HTTPHandler) getWorkspace(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id query parameter", http.StatusBadRequest)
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
