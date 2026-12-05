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
	createdUser       domain.User
	existingProfile   *domain.User
	usernameConflicts int
	profileAttempts   []domain.User
	message           domain.Message
	messageErr        error
	channelServerID   string
	change            domain.ReactionChange
	changeErr         error
	receivedReaction  domain.MessageReaction
	receivedOperation string
}

func (r *channelRepositoryStub) GetAllCategoriesByServerID(context.Context, string) ([]domain.CategoryWithChannels, error) {
	return nil, nil
}

func (r *channelRepositoryStub) GetMessagesByChannelID(context.Context, string, string, string, int, int) ([]domain.MessageWithUser, int, error) {
	return nil, 0, nil
}

func (r *channelRepositoryStub) CreateMessage(_ context.Context, message domain.Message) (domain.Message, error) {
	return message, nil
}

func (r *channelRepositoryStub) GetMessageByID(context.Context, string) (domain.Message, error) {
	return r.message, r.messageErr
}

func (r *channelRepositoryStub) ChangeReaction(_ context.Context, reaction domain.MessageReaction, operation string) (domain.ReactionChange, error) {
	r.receivedReaction = reaction
	r.receivedOperation = operation
	return r.change, r.changeErr
}

func (r *channelRepositoryStub) GetReactionUsers(context.Context, string, string, string, int, *domain.ReactionCursor) ([]domain.ReactionUser, int, *domain.ReactionCursor, error) {
	return nil, 0, nil, nil
}

func (r *channelRepositoryStub) CreateCategory(context.Context, domain.Category) error {
	return nil
}

func (r *channelRepositoryStub) EnsureUser(_ context.Context, user domain.User) (domain.User, bool, error) {
	r.profileAttempts = append(r.profileAttempts, user)
	if r.existingProfile != nil {
		return *r.existingProfile, false, nil
	}
	if len(r.profileAttempts) <= r.usernameConflicts {
		return domain.User{}, false, domain.ErrUsernameTaken
	}
	r.createdUser = user
	return user, true, nil
}

func (r *channelRepositoryStub) InitializeWorkspace(ctx context.Context, owner domain.User) (domain.User, bool, error) {
	return r.EnsureUser(ctx, owner)
}

func (r *channelRepositoryStub) CreateChannel(_ context.Context, channel domain.Channel) error {
	r.createdChannel = channel
	return r.createChannelErr
}

func (r *channelRepositoryStub) GetChatUserByID(context.Context, string, string) (domain.User, error) {
	return domain.User{}, nil
}

func (r *channelRepositoryStub) GetCategoryServerID(context.Context, string) (string, error) {
	return r.categoryServerID, r.categoryServerErr
}

func (r *channelRepositoryStub) GetChannelServerID(context.Context, string) (string, error) {
	return r.channelServerID, nil
}

type eventPublisherStub struct {
	reactionEvents            []ports.ReactionChangedEvent
	reactionReplacementEvents []ports.ReactionReplacedEvent
	err                       error
}

func (p *eventPublisherStub) PublishMessagePosted(context.Context, ports.MessageCreatedEvent) error {
	return p.err
}

func (p *eventPublisherStub) PublishTyping(context.Context, ports.TypingEvent) error {
	return p.err
}

func (p *eventPublisherStub) PublishReactionChanged(_ context.Context, event ports.ReactionChangedEvent) error {
	p.reactionEvents = append(p.reactionEvents, event)
	return p.err
}

func (p *eventPublisherStub) PublishReactionReplaced(_ context.Context, event ports.ReactionReplacedEvent) error {
	p.reactionReplacementEvents = append(p.reactionReplacementEvents, event)
	return p.err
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

func TestCreateUserUsesWorkspaceAndAuthUserID(t *testing.T) {
	t.Parallel()

	repo := &channelRepositoryStub{}
	service := NewChatService(repo, nil, nil, nil, nil, nil, nil)
	result, err := service.CreateUser(context.Background(), ports.CreateUserCommand{
		WorkspaceID: "workspace-1",
		AuthUserID:  "auth-user-1",
		Username:    "mira",
		AuthDetails: ports.AuthDetails{UserID: "auth-service"},
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	want := domain.User{ID: "auth-user-1", WorkspaceID: "workspace-1", Username: "mira"}
	if !result.Created || result.User != want || repo.createdUser != want {
		t.Fatalf("CreateUser() returned %+v and stored %+v, want %+v", result.User, repo.createdUser, want)
	}
}

func TestCreateUserRequiresWorkspaceAndAuthUserID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cmd  ports.CreateUserCommand
	}{
		{"missing auth user ID", ports.CreateUserCommand{WorkspaceID: "workspace-1", Username: "mira"}},
		{"missing workspace ID", ports.CreateUserCommand{AuthUserID: "auth-user-1", Username: "mira"}},
		{"blank workspace ID", ports.CreateUserCommand{WorkspaceID: "  ", AuthUserID: "auth-user-1", Username: "mira"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &channelRepositoryStub{}
			service := NewChatService(repo, nil, nil, nil, nil, nil, nil)
			_, err := service.CreateUser(context.Background(), tt.cmd)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("CreateUser() error = %v, want %v", err, domain.ErrInvalidInput)
			}
			if repo.createdUser != (domain.User{}) {
				t.Fatalf("CreateUser() stored a user for invalid input: %+v", repo.createdUser)
			}
		})
	}
}

func TestCreateUserReusesWorkspaceProfileAndRetriesNameConflicts(t *testing.T) {
	t.Parallel()
	cmd := ports.CreateUserCommand{WorkspaceID: "workspace-1", AuthUserID: "auth-user-1", Username: "mira"}

	t.Run("existing profile preserves edited name", func(t *testing.T) {
		want := domain.User{ID: cmd.AuthUserID, WorkspaceID: cmd.WorkspaceID, Username: "edited-name"}
		repo := &channelRepositoryStub{existingProfile: &want}
		service := NewChatService(repo, nil, nil, nil, nil, nil, nil)
		result, err := service.CreateUser(context.Background(), cmd)
		if err != nil || result.Created || result.User != want || len(repo.profileAttempts) != 1 {
			t.Fatalf("CreateUser() = %+v, %v, attempts = %v", result, err, repo.profileAttempts)
		}
	})

	for _, tt := range []struct {
		name      string
		conflicts int
		wantCalls int
		wantErr   error
	}{
		{"falls back to a suffixed name", 1, 2, nil},
		{"stops after three suffixes", 4, 4, domain.ErrUsernameTaken},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &channelRepositoryStub{usernameConflicts: tt.conflicts}
			service := NewChatService(repo, nil, nil, nil, nil, nil, nil)
			result, err := service.CreateUser(context.Background(), cmd)
			if !errors.Is(err, tt.wantErr) || len(repo.profileAttempts) != tt.wantCalls {
				t.Fatalf("CreateUser() = %+v, %v, attempts = %v", result, err, repo.profileAttempts)
			}
			if repo.profileAttempts[0].Username != cmd.Username {
				t.Fatal("did not try the original name first")
			}
			for _, profile := range repo.profileAttempts[1:] {
				if profile.ID != cmd.AuthUserID || profile.WorkspaceID != cmd.WorkspaceID ||
					!strings.HasPrefix(profile.Username, cmd.Username+"_") || len(profile.Username) <= len(cmd.Username)+1 {
					t.Fatalf("unexpected suffix attempt %+v", profile)
				}
			}
		})
	}
}

func TestInitializeWorkspaceValidatesOwnerAndRetriesUsernameConflict(t *testing.T) {
	t.Parallel()
	repo := &channelRepositoryStub{usernameConflicts: 1}
	service := NewChatService(repo, nil, nil, nil, nil, nil, nil)
	ctx := context.Background()
	cmd := ports.InitializeWorkspaceCommand{WorkspaceID: "workspace-1", OwnerUserID: "owner-1", OwnerUsername: "mira"}
	for _, invalid := range []ports.InitializeWorkspaceCommand{
		{WorkspaceID: " ", OwnerUserID: cmd.OwnerUserID, OwnerUsername: cmd.OwnerUsername},
		{WorkspaceID: cmd.WorkspaceID, OwnerUserID: " ", OwnerUsername: cmd.OwnerUsername},
		{WorkspaceID: cmd.WorkspaceID, OwnerUserID: cmd.OwnerUserID, OwnerUsername: " "},
	} {
		if _, err := service.InitializeWorkspace(ctx, invalid); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("invalid initialization returned %v", err)
		}
	}
	if len(repo.profileAttempts) != 0 {
		t.Fatalf("invalid initialization made %d writes", len(repo.profileAttempts))
	}

	profile, err := service.InitializeWorkspace(ctx, cmd)
	if err != nil || profile.ID != cmd.OwnerUserID || profile.WorkspaceID != cmd.WorkspaceID ||
		!strings.HasPrefix(profile.Username, cmd.OwnerUsername+"_") || len(repo.profileAttempts) != 2 {
		t.Fatalf("InitializeWorkspace() = %+v, %v, attempts = %+v", profile, err, repo.profileAttempts)
	}
}

func TestChangeReactionPublishesCountTransitions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                  string
		operation             string
		change                domain.ReactionChange
		wantReacted           bool
		wantEvents            []ports.ReactionChangedEvent
		wantReplacementEvents []ports.ReactionReplacedEvent
	}{
		{
			name:      "adds the first reaction",
			operation: domain.ReactionOperationAdd,
			change: domain.ReactionChange{
				Changed:           true,
				CurrentReactionID: domain.ReactionThumbsUp,
			},
			wantReacted: true,
			wantEvents: []ports.ReactionChangedEvent{{
				ReactionID: domain.ReactionThumbsUp,
				Operation:  domain.ReactionOperationAdd,
				Delta:      1,
			}},
		},
		{
			name:      "replaces the current reaction",
			operation: domain.ReactionOperationAdd,
			change: domain.ReactionChange{
				Changed:            true,
				PreviousReactionID: domain.ReactionHeart,
				CurrentReactionID:  domain.ReactionThumbsUp,
			},
			wantReacted: true,
			wantReplacementEvents: []ports.ReactionReplacedEvent{{
				PreviousReactionID: domain.ReactionHeart,
				CurrentReactionID:  domain.ReactionThumbsUp,
			}},
		},
		{
			name:      "does not publish for a duplicate add",
			operation: domain.ReactionOperationAdd,
			change: domain.ReactionChange{
				CurrentReactionID: domain.ReactionThumbsUp,
			},
			wantReacted: true,
		},
		{
			name:      "removes the current reaction",
			operation: domain.ReactionOperationRemove,
			change: domain.ReactionChange{
				Changed:            true,
				PreviousReactionID: domain.ReactionThumbsUp,
			},
			wantEvents: []ports.ReactionChangedEvent{{
				ReactionID: domain.ReactionThumbsUp,
				Operation:  domain.ReactionOperationRemove,
				Delta:      -1,
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &channelRepositoryStub{
				message: domain.Message{
					ID:        "message-1",
					ChannelID: "channel-1",
				},
				channelServerID: "server-1",
				change:          tt.change,
			}
			publisher := &eventPublisherStub{}
			chatService := NewChatService(
				repo,
				nil,
				publisher,
				nil,
				workspaceProviderStub{isMember: true},
				nil,
				nil,
			)

			result, err := chatService.ChangeReaction(context.Background(), ports.ChangeReactionCommand{
				ServerID:   "server-1",
				MessageID:  "message-1",
				ChannelID:  "channel-1",
				ReactionID: domain.ReactionThumbsUp,
				Operation:  tt.operation,
				AuthDetails: ports.AuthDetails{
					UserID: "user-1",
				},
			})
			if err != nil {
				t.Fatalf("ChangeReaction() error = %v", err)
			}
			if result.Changed != tt.change.Changed || result.Reacted != tt.wantReacted || result.CurrentReactionID != tt.change.CurrentReactionID {
				t.Fatalf("ChangeReaction() result = %+v", result)
			}
			if len(publisher.reactionEvents) != len(tt.wantEvents) {
				t.Fatalf("published %d events, want %d", len(publisher.reactionEvents), len(tt.wantEvents))
			}
			for i, want := range tt.wantEvents {
				got := publisher.reactionEvents[i]
				if got.MessageID != "message-1" || got.ChannelID != "channel-1" || got.UserID != "user-1" ||
					got.ReactionID != want.ReactionID || got.Operation != want.Operation || got.Delta != want.Delta {
					t.Fatalf("event %d = %+v, want transition %+v", i, got, want)
				}
			}
			if len(publisher.reactionReplacementEvents) != len(tt.wantReplacementEvents) {
				t.Fatalf("published %d replacement events, want %d", len(publisher.reactionReplacementEvents), len(tt.wantReplacementEvents))
			}
			for i, want := range tt.wantReplacementEvents {
				got := publisher.reactionReplacementEvents[i]
				if got.MessageID != "message-1" || got.ChannelID != "channel-1" || got.UserID != "user-1" ||
					got.PreviousReactionID != want.PreviousReactionID || got.CurrentReactionID != want.CurrentReactionID {
					t.Fatalf("replacement event %d = %+v, want transition %+v", i, got, want)
				}
			}
			if repo.receivedOperation != tt.operation || repo.receivedReaction.ReactionID != domain.ReactionThumbsUp {
				t.Fatalf("repository received operation %q and reaction %+v", repo.receivedOperation, repo.receivedReaction)
			}
		})
	}
}
