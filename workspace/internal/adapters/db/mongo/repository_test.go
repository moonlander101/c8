package mongo

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func newMongoTestRepository(t *testing.T) (context.Context, *Repository) {
	t.Helper()
	uri := os.Getenv("C8_WORKSPACE_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set C8_WORKSPACE_TEST_MONGO_URI to run against a MongoDB replica set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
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
	return ctx, &Repository{
		client:            client,
		collection:        db.Collection(collectionName, committedCollectionOptions()),
		membersCollection: db.Collection(membersCollectionName, committedCollectionOptions()),
		mediaCollection:   db.Collection(mediaCollectionName),
	}
}

func TestActivateJoinWaitsForVisibilityWriteMongo(t *testing.T) {
	ctx, repo := newMongoTestRepository(t)
	workspace := workspaceDTO{ID: "team", OwnerID: "owner", Access: domain.AccessPublic}
	if _, err := repo.collection.InsertOne(ctx, workspace); err != nil {
		t.Fatal(err)
	}

	earlierJoin := domain.Member{WorkspaceID: workspace.ID, UserID: "early", Role: domain.RoleMember}
	if err := repo.ActivateJoin(ctx, earlierJoin); err != nil {
		t.Fatalf("join while public: %v", err)
	}

	ownerSession, err := repo.client.StartSession()
	if err != nil {
		t.Fatal(err)
	}
	defer ownerSession.EndSession(ctx)
	if err := ownerSession.StartTransaction(); err != nil {
		t.Fatal(err)
	}
	ownerCtx := mongo.NewSessionContext(ctx, ownerSession)
	if _, err := repo.collection.UpdateOne(ownerCtx, bson.D{{Key: "_id", Value: workspace.ID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "access", Value: domain.AccessPrivate}}}},
	); err != nil {
		t.Fatal(err)
	}

	overlappingJoin := domain.Member{WorkspaceID: workspace.ID, UserID: "late", Role: domain.RoleMember}
	joinResult := make(chan error, 1)
	go func() { joinResult <- repo.ActivateJoin(ctx, overlappingJoin) }()
	select {
	case err := <-joinResult:
		t.Fatalf("join finished before the visibility write committed: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	if err := ownerSession.CommitTransaction(ownerCtx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-joinResult:
		if !errors.Is(err, domain.ErrWorkspaceNotPublic) {
			t.Fatalf("join after visibility write = %v, want %v", err, domain.ErrWorkspaceNotPublic)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if active, err := repo.IsMember(ctx, workspace.ID, overlappingJoin.UserID); err != nil || active {
		t.Fatalf("overlapping membership = %v, %v", active, err)
	}
	if err := repo.ActivateJoin(ctx, earlierJoin); err != nil {
		t.Fatalf("retry for an active member after the visibility write: %v", err)
	}
}
