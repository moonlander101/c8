package service

import (
	"context"
	"errors"
	"testing"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type joinRepositoryStub struct {
	ports.WorkspaceRepository
	member   *domain.Member
	activate func(domain.Member) error
}

func (*joinRepositoryStub) FindByID(context.Context, string) (*domain.Workspace, error) {
	return &domain.Workspace{ID: "workspace-1", Access: domain.AccessPublic}, nil
}

func (r *joinRepositoryStub) IsMember(context.Context, string, string) (bool, error) {
	return r.member.IsActive(), nil
}

func (r *joinRepositoryStub) ActivateJoin(_ context.Context, member domain.Member) error {
	return r.activate(member)
}

type joinUsernameStub func(context.Context, string) (string, error)

func (f joinUsernameStub) GetUsername(ctx context.Context, userID string) (string, error) {
	return f(ctx, userID)
}

type joinChatStub func(context.Context, string, string, string) error

func (f joinChatStub) EnsureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error {
	return f(ctx, workspaceID, userID, username)
}

func TestJoinWorkspaceActivatesOnlyAfterChatConfirms(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		chatErr error
	}{
		{"profile confirmed", nil},
		{"Chat unavailable", domain.ErrChatUnavailable},
		{"Chat rejects provisioning", domain.ErrChatProvisioning},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &joinRepositoryStub{}
			chatCalls := 0
			activations := 0
			repo.activate = func(member domain.Member) error {
				if chatCalls != 1 || tt.chatErr != nil {
					t.Fatal("activation ran without Chat confirmation")
				}
				activations++
				if member.UserID != "user-1" || member.WorkspaceID != "workspace-1" || member.Role != domain.RoleMember {
					t.Fatalf("unexpected membership %+v", member)
				}
				member.Status = domain.StatusActive
				repo.member = &member
				return nil
			}
			auth := joinUsernameStub(func(_ context.Context, userID string) (string, error) {
				if userID != "user-1" {
					t.Fatalf("Auth lookup used ID %q", userID)
				}
				return "mira", nil
			})
			chat := joinChatStub(func(_ context.Context, workspaceID, userID, username string) error {
				if workspaceID != "workspace-1" || userID != "user-1" || username != "mira" {
					t.Fatalf("unexpected Chat request %q %q %q", workspaceID, userID, username)
				}
				chatCalls++
				return tt.chatErr
			})
			service := NewWorkspaceService(repo, nil, nil, auth, chat)
			user := ports.User{ID: "user-1", Type: ports.UserTypeUser}
			err := service.JoinWorkspace(context.Background(), user, "workspace-1")
			if !errors.Is(err, tt.chatErr) || chatCalls != 1 || repo.member.IsActive() != (tt.chatErr == nil) {
				t.Fatalf("JoinWorkspace() = %v, Chat calls = %d, membership = %+v", err, chatCalls, repo.member)
			}
			if tt.chatErr == nil {
				if err := service.JoinWorkspace(context.Background(), user, "workspace-1"); err != nil || chatCalls != 1 || activations != 1 {
					t.Fatalf("repeat JoinWorkspace() = %v, Chat calls = %d, activations = %d", err, chatCalls, activations)
				}
			}
		})
	}
}

func TestJoinWorkspaceRetriesAfterUnconfirmedActivation(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name           string
		writeCommitted bool
		wantCalls      int
	}{
		{"activation did not commit", false, 2},
		{"activation committed before timeout", true, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &joinRepositoryStub{}
			activations := 0
			repo.activate = func(member domain.Member) error {
				activations++
				if activations == 1 && !tt.writeCommitted {
					return errors.Join(domain.ErrRepositoryTransient, context.DeadlineExceeded)
				}
				member.Status = domain.StatusActive
				repo.member = &member
				if activations == 1 {
					return errors.Join(domain.ErrRepositoryTransient, context.DeadlineExceeded)
				}
				return nil
			}
			chatCalls := 0
			auth := joinUsernameStub(func(context.Context, string) (string, error) { return "mira", nil })
			chat := joinChatStub(func(_ context.Context, workspaceID, userID, _ string) error {
				chatCalls++
				if workspaceID != "workspace-1" || userID != "user-1" {
					t.Fatalf("unexpected profile key %q %q", workspaceID, userID)
				}
				return nil
			})
			user := ports.User{ID: "user-1"}
			service := NewWorkspaceService(repo, nil, nil, auth, chat)
			err := service.JoinWorkspace(context.Background(), user, "workspace-1")
			if !errors.Is(err, domain.ErrJoinUnconfirmed) || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("JoinWorkspace() = %v, want an unconfirmed join", err)
			}

			restarted := NewWorkspaceService(repo, nil, nil, auth, chat)
			err = restarted.JoinWorkspace(context.Background(), user, "workspace-1")
			if err != nil || !repo.member.IsActive() || chatCalls != tt.wantCalls || activations != tt.wantCalls {
				t.Fatalf("retry = %v, membership = %+v, Chat calls = %d, activations = %d", err, repo.member, chatCalls, activations)
			}
		})
	}
}
