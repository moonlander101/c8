package mongo

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestWorkspaceProvisioningMongo(t *testing.T) {
	uri := os.Getenv("C8_WORKSPACE_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set C8_WORKSPACE_TEST_MONGO_URI to run against a MongoDB replica set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	db := client.Database("c8-workspace-test-" + bson.NewObjectID().Hex())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := db.Drop(ctx); err != nil {
			t.Error(err)
		}
		if err := client.Disconnect(ctx); err != nil {
			t.Error(err)
		}
	})
	repo := &Repository{
		client: client, collection: db.Collection(collectionName, committedCollectionOptions()),
		membersCollection: db.Collection(membersCollectionName, committedCollectionOptions()),
		mediaCollection:   db.Collection(mediaCollectionName),
	}
	legacy := workspaceDTO{ID: "legacy", Access: domain.AccessPublic, OwnerID: "owner"}
	if _, err := repo.collection.InsertOne(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	if status, err := repo.FindProvisioningStatus(ctx, legacy.ID, legacy.OwnerID); err != nil || status != domain.StatusActive {
		t.Fatalf("legacy status = %q, %v", status, err)
	}

	workspace := &domain.Workspace{ID: "new", OwnerID: "owner", Access: domain.AccessPublic, ProvisioningStatus: domain.StatusPending}
	media := ports.MediaFile{ID: "metadata", WorkspaceID: workspace.ID}
	if err := repo.CreatePending(ctx, workspace, "mira", []ports.MediaFile{media}); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.FindByID(ctx, workspace.ID); err != nil || got != nil {
		t.Fatalf("pending lookup = %+v, %v", got, err)
	}
	if _, err := repo.FindProvisioningStatus(ctx, workspace.ID, "other"); !errors.Is(err, domain.ErrWorkspaceNotFound) {
		t.Fatalf("non-owner status error = %v", err)
	}
	if got, err := repo.FindByUserID(ctx, workspace.OwnerID, 10, 0); err != nil || len(got) != 0 {
		t.Fatalf("pending user list = %+v, %v", got, err)
	}
	if got, err := repo.GetAllPublic(ctx, 1, 0); err != nil || len(got) != 1 || got[0].ID != legacy.ID {
		t.Fatalf("public list = %+v, %v", got, err)
	}

	now := time.Now().Add(time.Second)
	leaseExpiry := now.Add(30 * time.Second)
	type claimResult struct {
		claim *ports.ProvisioningClaim
		err   error
	}
	start := make(chan struct{})
	results := make(chan claimResult, 2)
	for range 2 {
		go func() {
			<-start
			claim, err := repo.ClaimProvisioning(ctx, now, leaseExpiry)
			results <- claimResult{claim, err}
		}()
	}
	close(start)
	var first *ports.ProvisioningClaim
	for range 2 {
		result := <-results
		if result.err != nil {
			t.Fatal(result.err)
		}
		if result.claim == nil {
			continue
		}
		if first != nil {
			t.Fatal("competing workers both claimed the workspace")
		}
		first = result.claim
	}
	if first == nil || first.WorkspaceID != workspace.ID || first.OwnerUsername != "mira" {
		t.Fatalf("first claim = %+v", first)
	}
	replacement, err := repo.ClaimProvisioning(ctx, leaseExpiry.Add(time.Second), leaseExpiry.Add(31*time.Second))
	if err != nil || replacement == nil || replacement.WorkspaceID != first.WorkspaceID || replacement.Token == first.Token {
		t.Fatalf("replacement claim = %+v, %v", replacement, err)
	}
	if err := repo.FinishProvisioning(ctx, *first, domain.StatusFailed, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if status, err := repo.FindProvisioningStatus(ctx, workspace.ID, workspace.OwnerID); err != nil || status != domain.StatusPending {
		t.Fatalf("status after stale claim = %q, %v", status, err)
	}
	if err := repo.FinishProvisioning(ctx, *replacement, domain.StatusActive, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.FindByUserID(ctx, workspace.OwnerID, 10, 0); err != nil || len(got) != 1 || got[0].ID != workspace.ID {
		t.Fatalf("active user list = %+v, %v", got, err)
	}

	rollback := &domain.Workspace{ID: "rollback", OwnerID: "owner"}
	otherMedia := ports.MediaFile{ID: "fresh-metadata", WorkspaceID: rollback.ID}
	if err := repo.CreatePending(ctx, rollback, "mira", []ports.MediaFile{otherMedia, media}); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("creation with duplicate media ID = %v", err)
	}
	for _, collection := range []*mongo.Collection{repo.collection, repo.membersCollection, repo.mediaCollection} {
		filter := bson.D{{Key: "workspace_id", Value: rollback.ID}}
		if collection == repo.collection {
			filter = bson.D{{Key: "_id", Value: rollback.ID}}
		}
		if count, err := collection.CountDocuments(ctx, filter); err != nil || count != 0 {
			t.Fatalf("rollback left %d documents in %s, %v", count, collection.Name(), err)
		}
	}
}
