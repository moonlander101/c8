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

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, cmd ports.CreateWorkspaceCommand) (*domain.Workspace, error) {
	workspace := &domain.Workspace{
		ID:       uuid.New().String(),
		Name:     cmd.Name,
		Metadata: cmd.Metadata,
		OwnerID:  cmd.OwnerID,
	}

	if err := s.repo.Create(ctx, workspace); err != nil {
		return nil, err
	}

	return workspace, nil
}

func (s *WorkspaceService) GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error) {
	workspace, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if workspace == nil {
		return nil, nil
	}

	return workspace, nil
}

func (s *WorkspaceService) GetAllWorkspaces(ctx context.Context) ([]*domain.Workspace, error) {
	workspaces, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return workspaces, nil
}
