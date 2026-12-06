package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

const (
	provisioningLease        = 30 * time.Second
	provisioningChatTimeout  = 10 * time.Second
	provisioningRetryDelay   = 10 * time.Second
	provisioningStoreTimeout = 3 * time.Second
)

func (s *WorkspaceService) ProvisionNextWorkspace(ctx context.Context) error {
	now := time.Now().UTC()
	claimCtx, cancel := context.WithTimeout(ctx, provisioningStoreTimeout)
	claim, err := s.repo.ClaimProvisioning(claimCtx, now, now.Add(provisioningLease))
	cancel()
	if err != nil || claim == nil {
		return err
	}

	chatCtx, cancel := context.WithTimeout(ctx, provisioningChatTimeout)
	chatErr := s.chat.InitializeWorkspace(chatCtx, claim.WorkspaceID, claim.OwnerID, claim.OwnerUsername)
	cancel()

	status := domain.StatusActive
	var nextAttempt time.Time
	switch {
	case errors.Is(chatErr, domain.ErrChatInitializationRejected):
		status = domain.StatusFailed
	case chatErr != nil:
		status = domain.StatusPending
		nextAttempt = time.Now().UTC().Add(provisioningRetryDelay)
	}

	finishCtx, cancel := context.WithTimeout(ctx, provisioningStoreTimeout)
	defer cancel()
	finishErr := s.repo.FinishProvisioning(finishCtx, *claim, status, nextAttempt)
	if err := errors.Join(chatErr, finishErr); err != nil {
		return fmt.Errorf("provision workspace %s: %w", claim.WorkspaceID, err)
	}
	return nil
}
