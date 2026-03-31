package service

import (
	"context"
	"errors"
	"log"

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

func (s *WorkspaceService) AddMember(ctx context.Context, cmd ports.AddMemberCommand) error {
	if cmd.UserID == "" || cmd.WorkspaceID == "" || cmd.OwnerID == "" {
		log.Println("Invalid input")
		return errors.New("Invalid input")
	}

	if cmd.Role == "" {
		cmd.Role = domain.RoleMember
	}

	workspace, err := s.repo.FindByID(ctx, cmd.WorkspaceID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return errors.New("Workspace not found")
	}

	if workspace.OwnerID != cmd.OwnerID {
		log.Printf("Unauthorized: user %s is not the owner of workspace %s", cmd.OwnerID, cmd.WorkspaceID)
		return errors.New("Unauthorized")
	}

	member := &domain.Member{
		UserID:      cmd.UserID,
		WorkspaceID: cmd.WorkspaceID,
		Role:        cmd.Role,
	}

	return s.repo.AddMember(ctx, member)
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
