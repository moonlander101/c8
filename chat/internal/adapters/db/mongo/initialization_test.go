package mongo

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/moonlander101/c8-chat/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestInitializeWorkspaceMongo(t *testing.T) {
	uri := os.Getenv("C8_CHAT_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set C8_CHAT_TEST_MONGO_URI to run against a MongoDB replica set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(client)
	repo.database = client.Database("c8-chat-test-" + bson.NewObjectID().Hex())
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := repo.database.Drop(cleanupCtx); err != nil {
			t.Errorf("drop test database: %v", err)
		}
		if err := client.Disconnect(cleanupCtx); err != nil {
			t.Errorf("disconnect test client: %v", err)
		}
	})
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}

	t.Run("concurrent and repeated initialization returns one role and owner profile", func(t *testing.T) {
		owner := domain.User{ID: "owner", WorkspaceID: "concurrent", Username: "mira"}
		type initialization struct {
			profile domain.User
			created bool
			err     error
		}
		const callers = 8
		start := make(chan struct{})
		results := make(chan initialization, callers)
		for range callers {
			go func() {
				<-start
				profile, created, err := repo.InitializeWorkspace(ctx, owner)
				results <- initialization{profile, created, err}
			}()
		}
		close(start)
		var roleID string
		createdCount := 0
		for range callers {
			result := <-results
			if result.err != nil || result.profile.ID != owner.ID || result.profile.WorkspaceID != owner.WorkspaceID || result.profile.Username != owner.Username {
				t.Errorf("concurrent initialization = %+v, %v", result.profile, result.err)
				continue
			}
			if roleID == "" {
				roleID = result.profile.RoleID
			}
			if result.profile.RoleID != roleID {
				t.Errorf("concurrent initialization returned role %q, want %q", result.profile.RoleID, roleID)
			}
			if result.created {
				createdCount++
			}
		}
		if createdCount != 1 || roleID == "" {
			t.Fatalf("created %d owner profiles with role %q", createdCount, roleID)
		}
		var role roleDTO
		if err := repo.database.Collection("roles").FindOne(ctx, bson.D{{Key: "_id", Value: roleID}}).Decode(&role); err != nil {
			t.Fatal(err)
		}
		if role.WorkspaceID != owner.WorkspaceID || role.Key != domain.DefaultRoleKey || role.Name != domain.DefaultRoleName || len(role.Permissions) != 0 {
			t.Fatalf("unexpected default role %+v", role)
		}
		owner.Username = "changed-in-auth"
		profile, created, err := repo.InitializeWorkspace(ctx, owner)
		if err != nil || created || profile.RoleID != roleID || profile.Username != "mira" {
			t.Fatalf("repeated initialization = %+v, created %t, %v", profile, created, err)
		}
	})

	for _, tt := range []struct {
		name   string
		roleID string
	}{
		{"fills missing role", ""},
		{"keeps assigned role", "assigned-role"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			owner := domain.User{ID: "owner", WorkspaceID: bson.NewObjectID().Hex(), Username: "edited", RoleID: tt.roleID}
			if _, _, err := repo.EnsureUser(ctx, owner); err != nil {
				t.Fatal(err)
			}
			profile, created, err := repo.InitializeWorkspace(ctx, domain.User{ID: owner.ID, WorkspaceID: owner.WorkspaceID, Username: "mira"})
			if err != nil || created || profile.Username != owner.Username || profile.RoleID == "" {
				t.Fatalf("initializing existing owner = %+v, created %t, %v", profile, created, err)
			}
			var role roleDTO
			if err := repo.database.Collection("roles").FindOne(ctx, bson.D{{Key: "workspace_id", Value: owner.WorkspaceID}}).Decode(&role); err != nil {
				t.Fatal(err)
			}
			wantRole := tt.roleID
			if wantRole == "" {
				wantRole = role.ID
			}
			stored, err := repo.GetChatUserByID(ctx, owner.WorkspaceID, owner.ID)
			if err != nil || stored != profile || stored.RoleID != wantRole {
				t.Fatalf("stored owner = %+v, %v, want role %q", stored, err, wantRole)
			}
		})
	}

	t.Run("failed owner insert rolls back role creation", func(t *testing.T) {
		member := domain.User{ID: "member", WorkspaceID: "rollback", Username: "mira"}
		if _, _, err := repo.EnsureUser(ctx, member); err != nil {
			t.Fatal(err)
		}
		owner := domain.User{ID: "owner", WorkspaceID: member.WorkspaceID, Username: member.Username}
		if _, _, err := repo.InitializeWorkspace(ctx, owner); !errors.Is(err, domain.ErrUsernameTaken) {
			t.Fatalf("initialization with taken username = %v", err)
		}
		count, err := repo.database.Collection("roles").CountDocuments(ctx, bson.D{{Key: "workspace_id", Value: owner.WorkspaceID}})
		if err != nil || count != 0 {
			t.Fatalf("role count after aborted transaction = %d, %v", count, err)
		}
		owner.Username = "mira_retry"
		if profile, created, err := repo.InitializeWorkspace(ctx, owner); err != nil || !created || profile.RoleID == "" {
			t.Fatalf("initialization with available username = %+v, created %t, %v", profile, created, err)
		}
	})
}
