package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type provisioningRepositoryStub struct {
	ports.WorkspaceRepository
	claim       ports.ProvisioningClaim
	finishError error
	status      domain.Status
	retryAt     time.Time
}

func (r *provisioningRepositoryStub) ClaimProvisioning(context.Context, time.Time, time.Time) (*ports.ProvisioningClaim, error) {
	return &r.claim, nil
}

func (r *provisioningRepositoryStub) FinishProvisioning(_ context.Context, claim ports.ProvisioningClaim, status domain.Status, nextAttempt time.Time) error {
	if claim != r.claim {
		return errors.New("claim changed")
	}
	r.status, r.retryAt = status, nextAttempt
	return r.finishError
}

func TestProvisionNextWorkspace(t *testing.T) {
	for _, tt := range []struct {
		name       string
		chatErr    error
		finishErr  error
		wantStatus domain.Status
	}{
		{"confirmed", nil, nil, domain.StatusActive},
		{"Chat timed out", context.DeadlineExceeded, nil, domain.StatusPending},
		{"Chat rejected data", domain.ErrChatInitializationRejected, nil, domain.StatusFailed},
		{"activation was unconfirmed", nil, domain.ErrRepositoryTransient, domain.StatusActive},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &provisioningRepositoryStub{
				claim: ports.ProvisioningClaim{
					WorkspaceID: "space", OwnerID: "owner", OwnerUsername: "mira", Token: "claim-1",
				},
				finishError: tt.finishErr,
			}
			chat := chatClientStub{initializeWorkspace: func(ctx context.Context, workspaceID, ownerID, username string) error {
				if workspaceID != repo.claim.WorkspaceID || ownerID != repo.claim.OwnerID || username != repo.claim.OwnerUsername {
					t.Fatalf("wrong Chat inputs: %s %s %s", workspaceID, ownerID, username)
				}
				if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > provisioningChatTimeout {
					t.Fatal("Chat attempt is missing its timeout")
				}
				return tt.chatErr
			}}
			service := NewWorkspaceService(repo, nil, nil, nil, chat)
			err := service.ProvisionNextWorkspace(t.Context())
			wantErr := tt.chatErr
			if tt.finishErr != nil {
				wantErr = tt.finishErr
			}
			retryScheduled := !repo.retryAt.IsZero()
			if !errors.Is(err, wantErr) || repo.status != tt.wantStatus || retryScheduled != (tt.wantStatus == domain.StatusPending) {
				t.Fatalf("provisioning result = %q, retry at %v, err %v", repo.status, repo.retryAt, err)
			}
		})
	}
}
