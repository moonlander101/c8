package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

const (
	provisioningFinalizationBudget = 700 * time.Millisecond
	provisioningStatusWriteTimeout = 350 * time.Millisecond
	provisioningReadBackTimeout    = 200 * time.Millisecond
)

func (s *WorkspaceService) JoinWorkspace(ctx context.Context, user ports.User, workspaceID string) error {
	if user.ID == "" || workspaceID == "" {
		return domain.ErrInvalidInput
	}
	if user.Type == ports.UserTypeServiceAccount {
		return domain.ErrForbidden
	}
	joinCtx, cancelJoin := context.WithTimeout(ctx, ports.JoinWorkspaceTimeout)
	defer cancelJoin()
	deadline, _ := joinCtx.Deadline()
	workCtx, cancelWork := context.WithDeadline(joinCtx, deadline.Add(-provisioningFinalizationBudget))
	defer cancelWork()

	workspace, err := s.repo.FindByID(workCtx, workspaceID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return domain.ErrWorkspaceNotFound
	}
	current, err := s.repo.FindMember(workCtx, workspaceID, user.ID)
	if err != nil {
		return err
	}
	if current.IsActive() {
		return nil
	}
	if workspace.Access != domain.AccessPublic {
		return domain.ErrWorkspaceNotPublic
	}
	if current != nil && current.Status == domain.StatusPending && time.Now().Before(current.AttemptDeadline) {
		return domain.ErrJoinInProgress
	}

	username, err := s.usernames.GetUsername(workCtx, user.ID)
	if err != nil {
		return err
	}
	attempt := domain.Member{
		UserID:          user.ID,
		WorkspaceID:     workspaceID,
		Role:            domain.RoleMember,
		Status:          domain.StatusPending,
		AttemptID:       uuid.NewString(),
		AttemptDeadline: deadline,
	}
	claimed, err := s.repo.ClaimJoin(workCtx, attempt, time.Now())
	if err != nil {
		return err
	}
	if !claimed {
		current, err = s.repo.FindMember(workCtx, workspaceID, user.ID)
		if err != nil || current.IsActive() {
			return err
		}
		return domain.ErrJoinInProgress
	}

	profileErr := s.chat.EnsureWorkspaceProfile(workCtx, attempt.WorkspaceID, attempt.UserID, username)
	cancelWork()
	// Finish the persisted attempt within the original deadline, even if the caller disconnected.
	finishCtx, cancelFinish := context.WithDeadline(context.WithoutCancel(joinCtx), deadline)
	defer cancelFinish()
	return s.finishJoin(finishCtx, attempt, profileErr)
}

func (s *WorkspaceService) finishJoin(ctx context.Context, attempt domain.Member, profileErr error) error {
	return finishProvisioning(ctx, attempt.AttemptID, profileErr, domain.ErrJoinUnconfirmed,
		func(ctx context.Context, status domain.Status) (bool, error) {
			return s.repo.SetJoinStatus(ctx, attempt, status)
		},
		func(ctx context.Context) (*provisioningState, error) {
			member, err := s.repo.FindMember(ctx, attempt.WorkspaceID, attempt.UserID)
			if err != nil || member == nil {
				return nil, err
			}
			return &provisioningState{status: member.Status, attemptID: member.AttemptID}, nil
		},
	)
}

type provisioningState struct {
	status    domain.Status
	attemptID string
}

func finishProvisioning(ctx context.Context, attemptID string, operationErr, unconfirmedErr error,
	setStatus func(context.Context, domain.Status) (bool, error),
	readStatus func(context.Context) (*provisioningState, error),
) error {
	status := domain.StatusActive
	if operationErr != nil {
		status = domain.StatusFailed
	}
	writeCtx, cancelWrite := context.WithTimeout(ctx, provisioningStatusWriteTimeout)
	updated, writeErr := setStatus(writeCtx, status)
	cancelWrite()
	if writeErr == nil && updated {
		return operationErr
	}

	readCtx, cancelRead := context.WithTimeout(ctx, provisioningReadBackTimeout)
	current, readErr := readStatus(readCtx)
	cancelRead()
	if readErr == nil && current != nil {
		if current.status.IsActive() {
			return nil
		}
		if current.attemptID == attemptID {
			if current.status == status {
				return operationErr
			}
			if current.status == domain.StatusPending {
				updated, retryErr := setStatus(ctx, status)
				if retryErr == nil && updated {
					return operationErr
				}
				writeErr = errors.Join(writeErr, retryErr)
			}
		}
	}
	return errors.Join(unconfirmedErr, operationErr, writeErr, readErr)
}
