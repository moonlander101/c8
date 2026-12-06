package mongo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

func (r *Repository) CreatePending(ctx context.Context, workspace *domain.Workspace, ownerUsername string, media []ports.MediaFile) error {
	session, err := r.client.StartSession()
	if err != nil {
		return classifyInfraErr(err)
	}
	defer session.EndSession(ctx)

	record := toDTO(workspace)
	record.ProvisioningStatus = domain.StatusPending
	record.ProvisioningOwnerUsername = ownerUsername
	record.ProvisioningNextAttemptAt = time.Now().UTC()
	owner := memberToDTO(&domain.Member{
		UserID:      workspace.OwnerID,
		WorkspaceID: workspace.ID,
		Role:        domain.RoleOwner,
		Status:      domain.StatusActive,
	})

	_, err = session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
		if _, err := r.collection.InsertOne(txCtx, record); err != nil {
			return nil, err
		}
		if _, err := r.membersCollection.InsertOne(txCtx, owner); err != nil {
			return nil, err
		}
		for i := range media {
			if _, err := r.mediaCollection.InsertOne(txCtx, mediaFileToDTO(&media[i])); err != nil {
				return nil, err
			}
		}
		return nil, nil
	}, options.Transaction().SetWriteConcern(writeconcern.Majority()))
	return classifyInfraErr(err)
}

func (r *Repository) FindProvisioningStatus(ctx context.Context, workspaceID, ownerID string) (domain.Status, error) {
	var workspace workspaceDTO
	err := r.collection.FindOne(ctx, bson.D{{Key: "_id", Value: workspaceID}, {Key: "owner_id", Value: ownerID}},
		options.FindOne().SetProjection(bson.D{{Key: "provisioning_status", Value: 1}}),
	).Decode(&workspace)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return "", domain.ErrWorkspaceNotFound
	}
	if err != nil {
		return "", classifyInfraErr(err)
	}
	if workspace.ProvisioningStatus.IsActive() {
		return domain.StatusActive, nil
	}
	return workspace.ProvisioningStatus, nil
}

func (r *Repository) ClaimProvisioning(ctx context.Context, now, leaseUntil time.Time) (*ports.ProvisioningClaim, error) {
	token := uuid.NewString()
	var workspace workspaceDTO
	// A claimed workspace becomes due again when the lease expires unless the worker records an outcome.
	err := r.collection.FindOneAndUpdate(ctx, bson.D{
		{Key: "provisioning_status", Value: domain.StatusPending},
		{Key: "provisioning_next_attempt_at", Value: bson.D{{Key: "$lte", Value: now}}},
	}, bson.D{{Key: "$set", Value: bson.D{
		{Key: "provisioning_next_attempt_at", Value: leaseUntil},
		{Key: "provisioning_claim_token", Value: token},
	}}}, options.FindOneAndUpdate().
		SetSort(bson.D{{Key: "provisioning_next_attempt_at", Value: 1}}).
		SetProjection(bson.D{{Key: "owner_id", Value: 1}, {Key: "provisioning_owner_username", Value: 1}}),
	).Decode(&workspace)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	return &ports.ProvisioningClaim{
		WorkspaceID: workspace.ID, OwnerID: workspace.OwnerID, OwnerUsername: workspace.ProvisioningOwnerUsername, Token: token,
	}, nil
}

func (r *Repository) FinishProvisioning(ctx context.Context, claim ports.ProvisioningClaim, status domain.Status, nextAttempt time.Time) error {
	set := bson.D{{Key: "provisioning_status", Value: status}}
	unset := bson.D{{Key: "provisioning_claim_token", Value: ""}}
	if status == domain.StatusPending {
		set = append(set, bson.E{Key: "provisioning_next_attempt_at", Value: nextAttempt})
	} else {
		unset = append(unset,
			bson.E{Key: "provisioning_next_attempt_at", Value: ""},
			bson.E{Key: "provisioning_owner_username", Value: ""},
		)
	}
	_, err := r.collection.UpdateOne(ctx, bson.D{
		{Key: "_id", Value: claim.WorkspaceID},
		{Key: "provisioning_status", Value: domain.StatusPending},
		{Key: "provisioning_claim_token", Value: claim.Token},
	}, bson.D{{Key: "$set", Value: set}, {Key: "$unset", Value: unset}})
	return classifyInfraErr(err)
}
