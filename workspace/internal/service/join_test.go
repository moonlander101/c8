package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type joinRepositoryStub struct {
	ports.WorkspaceRepository
	mu                 sync.Mutex
	member             *domain.Member
	firstWriteErr      error
	commitDespiteError bool
	readBackErr        error
	statusWrites       int
}

func (*joinRepositoryStub) FindByID(context.Context, string) (*domain.Workspace, error) {
	return &domain.Workspace{ID: "workspace-1", Access: domain.AccessPublic}, nil
}

func (r *joinRepositoryStub) FindMember(context.Context, string, string) (*domain.Member, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.statusWrites > 0 && r.readBackErr != nil {
		return nil, r.readBackErr
	}
	if r.member == nil {
		return nil, nil
	}
	member := *r.member
	return &member, nil
}

func (r *joinRepositoryStub) ClaimJoin(_ context.Context, member domain.Member, now time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.member.IsActive() || (r.member != nil && r.member.Status == domain.StatusPending && now.Before(r.member.AttemptDeadline)) {
		return false, nil
	}
	r.member = &member
	return true, nil
}

func (r *joinRepositoryStub) SetJoinStatus(_ context.Context, member domain.Member, status domain.Status) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.statusWrites++
	if r.member.Status != domain.StatusPending || r.member.AttemptID != member.AttemptID {
		return false, nil
	}
	if r.statusWrites == 1 && r.firstWriteErr != nil {
		if r.commitDespiteError {
			r.member.Status = status
		}
		return false, r.firstWriteErr
	}
	r.member.Status = status
	return true, nil
}

type joinUsernameStub func(context.Context, string) (string, error)

func (f joinUsernameStub) GetUsername(ctx context.Context, userID string) (string, error) {
	return f(ctx, userID)
}

type joinChatStub func(context.Context, string, string, string) error

func (f joinChatStub) EnsureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error {
	return f(ctx, workspaceID, userID, username)
}

func TestJoinWorkspaceTransitionsAfterChatProvisioning(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name       string
		chatError  error
		wantStatus domain.Status
	}{
		{"activates after provisioning", nil, domain.StatusActive},
		{"fails when Chat remains unavailable", domain.ErrChatUnavailable, domain.StatusFailed},
		{"fails when Chat rejects provisioning", domain.ErrChatProvisioning, domain.StatusFailed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &joinRepositoryStub{}
			auth := joinUsernameStub(func(_ context.Context, userID string) (string, error) {
				if userID != "user-1" {
					t.Fatalf("Auth lookup used ID %q", userID)
				}
				return "mira", nil
			})
			calls := 0
			chat := joinChatStub(func(ctx context.Context, workspaceID, userID, username string) error {
				if workspaceID != "workspace-1" || userID != "user-1" || username != "mira" {
					t.Fatalf("unexpected Chat request %q %q %q", workspaceID, userID, username)
				}
				member, err := repo.FindMember(ctx, workspaceID, userID)
				if err != nil || member == nil || member.Status != domain.StatusPending || member.IsActive() {
					t.Fatalf("membership during Chat call = %+v, %v", member, err)
				}
				calls++
				return tt.chatError
			})
			service := NewWorkspaceService(repo, nil, nil, auth, chat)
			user := ports.User{ID: "user-1", Type: ports.UserTypeUser}
			err := service.JoinWorkspace(context.Background(), user, "workspace-1")
			if !errors.Is(err, tt.chatError) || calls != 1 || repo.member.Status != tt.wantStatus {
				t.Fatalf("JoinWorkspace() = %v, Chat calls = %d, membership = %+v", err, calls, repo.member)
			}
			if tt.chatError == nil {
				if err := service.JoinWorkspace(context.Background(), user, "workspace-1"); err != nil {
					t.Fatalf("repeat JoinWorkspace() = %v", err)
				}
			}
		})
	}
}

func TestJoinWorkspaceReadsBackAmbiguousActivation(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name      string
		committed bool
		readErr   error
		wantErr   error
		writes    int
	}{
		{"already committed", true, nil, nil, 1},
		{"still pending", false, nil, nil, 2},
		{"outcome unknown", false, context.DeadlineExceeded, domain.ErrJoinUnconfirmed, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &joinRepositoryStub{
				firstWriteErr: context.DeadlineExceeded, commitDespiteError: tt.committed, readBackErr: tt.readErr,
			}
			service := NewWorkspaceService(repo, nil, nil,
				joinUsernameStub(func(context.Context, string) (string, error) { return "mira", nil }),
				joinChatStub(func(context.Context, string, string, string) error { return nil }),
			)
			err := service.JoinWorkspace(context.Background(), ports.User{ID: "user-1"}, "workspace-1")
			if !errors.Is(err, tt.wantErr) || repo.statusWrites != tt.writes {
				t.Fatalf("JoinWorkspace() = %v, status writes = %d", err, repo.statusWrites)
			}
			if repo.member.IsActive() != (tt.wantErr == nil) {
				t.Fatalf("unexpected persisted membership %+v", repo.member)
			}
		})
	}
}

func TestJoinWorkspaceLetsOneRequestTakeOverExpiredAttempt(t *testing.T) {
	t.Parallel()
	repo := &joinRepositoryStub{member: &domain.Member{
		WorkspaceID: "workspace-1", UserID: "user-1", Status: domain.StatusPending,
		AttemptID: "abandoned", AttemptDeadline: time.Now().Add(-time.Minute),
	}}
	started := make(chan struct{})
	release := make(chan struct{})
	firstResult := make(chan error, 1)
	var announce sync.Once
	service := NewWorkspaceService(repo, nil, nil,
		joinUsernameStub(func(context.Context, string) (string, error) { return "mira", nil }),
		joinChatStub(func(ctx context.Context, _, _, _ string) error {
			announce.Do(func() { close(started) })
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return domain.ErrChatUnavailable
			}
		}),
	)
	user := ports.User{ID: "user-1", Type: ports.UserTypeUser}
	go func() {
		firstResult <- service.JoinWorkspace(context.Background(), user, "workspace-1")
	}()
	select {
	case <-started:
	case err := <-firstResult:
		t.Fatalf("JoinWorkspace() returned before calling Chat: %v", err)
	}
	parallelErr := service.JoinWorkspace(context.Background(), user, "workspace-1")
	close(release)
	if !errors.Is(parallelErr, domain.ErrJoinInProgress) {
		t.Fatalf("parallel JoinWorkspace() = %v", parallelErr)
	}
	if err := <-firstResult; err != nil || !repo.member.IsActive() || repo.member.AttemptID == "abandoned" {
		t.Fatalf("takeover result = %v, membership = %+v", err, repo.member)
	}
}
