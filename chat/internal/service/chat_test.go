package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type channelRepositoryStub struct {
	categoryServerID  string
	categoryServerErr error
	createChannelErr  error
	createdChannel    domain.Channel
}

func (r *channelRepositoryStub) GetAllCategoriesByServerID(context.Context, string) ([]domain.CategoryWithChannels, error) {
	return nil, nil
}

func (r *channelRepositoryStub) GetMessagesByChannelID(context.Context, string, int, int) ([]domain.MessageWithUser, int, error) {
	return nil, 0, nil
}

func (r *channelRepositoryStub) CreateMessage(_ context.Context, message domain.Message) (domain.Message, error) {
	return message, nil
}

func (r *channelRepositoryStub) CreateCategory(context.Context, domain.Category) error {
	return nil
}

func (r *channelRepositoryStub) CreateChannel(_ context.Context, channel domain.Channel) error {
	r.createdChannel = channel
	return r.createChannelErr
}

func (r *channelRepositoryStub) GetChatUserByID(context.Context, string) (domain.User, error) {
	return domain.User{}, nil
}

func (r *channelRepositoryStub) GetCategoryServerID(context.Context, string) (string, error) {
	return r.categoryServerID, r.categoryServerErr
}

func (r *channelRepositoryStub) GetChannelServerID(context.Context, string) (string, error) {
	return "", nil
}

type workspaceProviderStub struct {
	isMember bool
	err      error
}

func (w workspaceProviderStub) IsUserInServer(context.Context, string, string) (bool, error) {
	return w.isMember, w.err
}

func TestCreateChannel(t *testing.T) {
	t.Parallel()

	repositoryFailure := errors.New("create channel failed")
	categoryLookupFailure := errors.New("category lookup failed")
	workspaceFailure := errors.New("workspace lookup failed")

	tests := []struct {
		name             string
		isMember         bool
		workspaceErr     error
		categoryServerID string
		categoryErr      error
		createErr        error
		wantErr          error
	}{
		{
			name:             "creates channel",
			isMember:         true,
			categoryServerID: "server-1",
		},
		{
			name:         "returns workspace error",
			workspaceErr: workspaceFailure,
			wantErr:      workspaceFailure,
		},
		{
			name:     "rejects non-member",
			wantErr:  domain.ErrNotMember,
			isMember: false,
		},
		{
			name:     "rejects missing category",
			isMember: true,
			wantErr:  domain.ErrCategoryNotFound,
		},
		{
			name:        "returns category lookup error",
			isMember:    true,
			categoryErr: categoryLookupFailure,
			wantErr:     categoryLookupFailure,
		},
		{
			name:             "rejects category from another server",
			isMember:         true,
			categoryServerID: "server-2",
			wantErr:          domain.ErrCategoryNotInServer,
		},
		{
			name:             "returns repository error",
			isMember:         true,
			categoryServerID: "server-1",
			createErr:        repositoryFailure,
			wantErr:          repositoryFailure,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &channelRepositoryStub{
				categoryServerID:  tt.categoryServerID,
				categoryServerErr: tt.categoryErr,
				createChannelErr:  tt.createErr,
			}
			workspace := workspaceProviderStub{
				isMember: tt.isMember,
				err:      tt.workspaceErr,
			}
			service := NewChatService(repo, nil, nil, nil, workspace, nil, nil)

			result, err := service.CreateChannel(context.Background(), ports.CreateChannelCmd{
				ServerID:   "server-1",
				CategoryID: "category-1",
				Name:       "general",
				Type:       domain.ChannelTypeText,
				AuthDetails: ports.AuthDetails{
					UserID: "user-1",
				},
			})

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreateChannel() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}

			if result.ID == "" {
				t.Fatal("CreateChannel() returned an empty channel ID")
			}
			if result.CategoryID != "category-1" || result.Name != "general" || result.Type != domain.ChannelTypeText {
				t.Fatalf("CreateChannel() returned unexpected channel: %+v", result.Channel)
			}
			if repo.createdChannel.ID != result.ID {
				t.Fatalf("repository received channel ID %q, want %q", repo.createdChannel.ID, result.ID)
			}
		})
	}
}

func TestCreateChannelValidatesInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		channelName string
		channelType string
	}{
		{
			name:        "rejects an empty name",
			channelType: domain.ChannelTypeText,
		},
		{
			name:        "rejects a whitespace-only name",
			channelName: "   ",
			channelType: domain.ChannelTypeText,
		},
		{
			name:        "rejects a name longer than 32 characters",
			channelName: strings.Repeat("a", 33),
			channelType: domain.ChannelTypeText,
		},
		{
			name:        "rejects an unsupported type",
			channelName: "general",
			channelType: "forum",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &channelRepositoryStub{categoryServerID: "server-1"}
			service := NewChatService(repo, nil, nil, nil, workspaceProviderStub{isMember: true}, nil, nil)

			_, err := service.CreateChannel(context.Background(), ports.CreateChannelCmd{
				ServerID:   "server-1",
				CategoryID: "category-1",
				Name:       tt.channelName,
				Type:       tt.channelType,
				AuthDetails: ports.AuthDetails{
					UserID: "user-1",
				},
			})

			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("CreateChannel() error = %v, want %v", err, domain.ErrInvalidInput)
			}
			if repo.createdChannel.ID != "" {
				t.Fatalf("CreateChannel() created a channel for invalid input: %+v", repo.createdChannel)
			}
		})
	}
}

func TestCreateChannelTrimsName(t *testing.T) {
	t.Parallel()

	repo := &channelRepositoryStub{categoryServerID: "server-1"}
	service := NewChatService(repo, nil, nil, nil, workspaceProviderStub{isMember: true}, nil, nil)

	result, err := service.CreateChannel(context.Background(), ports.CreateChannelCmd{
		ServerID:   "server-1",
		CategoryID: "category-1",
		Name:       "  General Chat  ",
		Type:       domain.ChannelTypeText,
		AuthDetails: ports.AuthDetails{
			UserID: "user-1",
		},
	})
	if err != nil {
		t.Fatalf("CreateChannel() error = %v", err)
	}
	if result.Name != "General Chat" {
		t.Fatalf("CreateChannel() name = %q, want %q", result.Name, "General Chat")
	}
	if repo.createdChannel.Name != "General Chat" {
		t.Fatalf("repository received name %q, want %q", repo.createdChannel.Name, "General Chat")
	}
}
