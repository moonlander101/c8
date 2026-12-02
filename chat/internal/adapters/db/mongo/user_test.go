package mongo

import (
	"testing"

	"github.com/moonlander101/c8-chat/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestUserDTOUsesAuthUserIDAcrossWorkspaceProfiles(t *testing.T) {
	t.Parallel()

	for _, workspaceID := range []string{"workspace-1", "workspace-2"} {
		want := domain.User{ID: "auth-user-1", WorkspaceID: workspaceID, Username: "mira"}
		stored := UserFromDomain(&want)
		stored.ID = bson.NewObjectID().Hex()
		data, err := bson.Marshal(stored)
		if err != nil {
			t.Fatalf("marshal profile: %v", err)
		}

		var profile UserDTO
		if err := bson.Unmarshal(data, &profile); err != nil {
			t.Fatalf("unmarshal profile: %v", err)
		}
		if got := *profile.ToDomain(); got != want {
			t.Fatalf("profile = %+v, want %+v", got, want)
		}
	}
}

func TestUserDTOKeepsLegacyUserID(t *testing.T) {
	t.Parallel()

	profile := UserDTO{ID: "legacy-user", Username: "mira"}
	if got := profile.ToDomain(); got.ID != profile.ID {
		t.Fatalf("legacy profile ID = %q, want %q", got.ID, profile.ID)
	}
}
