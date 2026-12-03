package service

import (
	"context"
	"errors"
	"testing"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type workspaceRepositoryStub struct {
	ports.WorkspaceRepository
	workspace *domain.Workspace
	err       error
}

func (r workspaceRepositoryStub) FindByID(context.Context, string) (*domain.Workspace, error) {
	return r.workspace, r.err
}

func TestGetWorkspaceErrorPropagation(t *testing.T) {
	repositoryFailure := errors.New("classified repository failure")
	for _, tt := range []struct {
		name string
		repo workspaceRepositoryStub
		want error
	}{
		{"missing", workspaceRepositoryStub{}, domain.ErrWorkspaceNotFound},
		{"repository", workspaceRepositoryStub{err: repositoryFailure}, repositoryFailure},
		{"found", workspaceRepositoryStub{workspace: &domain.Workspace{ID: "workspace-1"}}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			service := NewWorkspaceService(tt.repo, nil, nil, nil, nil)
			workspace, err := service.GetWorkspace(context.Background(), "workspace-1")
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if tt.want == nil && workspace.ID != "workspace-1" {
				t.Fatalf("result changed: %+v", workspace)
			}
		})
	}
}
