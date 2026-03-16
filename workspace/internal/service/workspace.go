package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type WorkspaceService struct {
	repo ports.WorkspaceRepository
}

func NewWorkspaceService(repo ports.WorkspaceRepository) ports.WorkspaceService {
	return &WorkspaceService{
		repo: repo,
	}
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, cmd ports.CreateWorkspaceCommand) (*ports.WorkspaceResult, error) {
	workspace := &domain.Workspace{
		ID:      uuid.New().String(),
		Name:    cmd.Name,
		OwnerID: cmd.OwnerID,
	}

	if err := s.repo.Create(ctx, workspace); err != nil {
		return nil, err
	}

	return &ports.WorkspaceResult{
		ID:      workspace.ID,
		Name:    workspace.Name,
		OwnerID: workspace.OwnerID,
	}, nil
}

func (s *WorkspaceService) GetWorkspace(ctx context.Context, id string) (*ports.WorkspaceResult, error) {
	workspace, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if workspace == nil {
		return nil, nil
	}

	return &ports.WorkspaceResult{
		ID:      workspace.ID,
		Name:    workspace.Name,
		OwnerID: workspace.OwnerID,
	}, nil
}
