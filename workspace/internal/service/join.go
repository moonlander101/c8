package service

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

func (s *WorkspaceService) JoinWorkspace(ctx context.Context, user ports.User, workspaceID string) error {
	if user.ID == "" || workspaceID == "" {
		return domain.ErrInvalidInput
	}
	if user.Type == ports.UserTypeServiceAccount {
		return domain.ErrForbidden
	}

	workspace, err := s.repo.FindByID(ctx, workspaceID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return domain.ErrWorkspaceNotFound
	}
	isMember, err := s.repo.IsMember(ctx, workspaceID, user.ID)
	if err != nil || isMember {
		return err
	}
	if workspace.Access != domain.AccessPublic {
		return domain.ErrWorkspaceNotPublic
	}

	username, err := s.usernames.GetUsername(ctx, user.ID)
	if err != nil {
		return err
	}
	if err := s.chat.EnsureWorkspaceProfile(ctx, workspaceID, user.ID, username); err != nil {
		return err
	}

	err = s.repo.ActivateJoin(ctx, domain.Member{
		WorkspaceID: workspaceID,
		UserID:      user.ID,
		Role:        domain.RoleMember,
	})
	if errors.Is(err, domain.ErrRepositoryTransient) {
		return errors.Join(domain.ErrJoinUnconfirmed, err)
	}
	return err
}
