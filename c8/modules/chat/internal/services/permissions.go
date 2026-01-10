package services

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/ports"
	"context"
	"errors"
)

type PermissionService struct {
	repo ports.ChatRepository
	auth ports.AuthProvider
}

func (service *PermissionService) GrantChannelPermission(ctx context.Context, req ports.GrantRevokePermissionCommand) error {
	principle, err := service.auth.Verify(ctx, req.AuthenticatedCommand.Token)
	if err != nil {
		return err
	}
	canGrant, err := service.CanManageCatagory(ctx, principle.ID, req.ObjectID)
	if err != nil {
		return err
	}
	if !canGrant {
		return errors.New("User does not have enough permission")
	}
	permission := domain.ChannelPermission{
		UserID:     req.SubjectID,
		ChannelID:  req.ObjectID,
		Permission: req.PermissionID,
	}
	return service.repo.GrantChannelPermission(ctx, permission)
}

func (service *PermissionService) GrantCategoryPermission(ctx context.Context, req ports.GrantRevokePermissionCommand) error {
	principle, err := service.auth.Verify(ctx, req.AuthenticatedCommand.Token)
	if err != nil {
		return err
	}
	canGrant, err := service.CanManageCatagory(ctx, principle.ID, req.ObjectID)
	if err != nil {
		return err
	}
	if !canGrant {
		return errors.New("User does not have enough permission")
	}
	permission := domain.CatagoryPermission{
		UserID:     req.SubjectID,
		CatagoryID: req.ObjectID,
		Permission: req.PermissionID,
	}
	return service.repo.GrantCategoryPermission(ctx, permission)
}

func (service *PermissionService) RevokeChannelPermission(ctx context.Context, req ports.GrantRevokePermissionCommand) error {
	principle, err := service.auth.Verify(ctx, req.AuthenticatedCommand.Token)
	if err != nil {
		return err
	}
	canManage, err := service.CanManageCatagory(ctx, principle.ID, req.ObjectID)
	if err != nil {
		return err
	}
	if !canManage {
		return errors.New("User does not have enough permission")
	}
	permission := domain.ChannelPermission{
		UserID:     req.SubjectID,
		ChannelID:  req.ObjectID,
		Permission: req.PermissionID,
	}
	return service.repo.RevokeChannelPermission(ctx, permission)
}

func (service *PermissionService) RevokeCategoryPermission(ctx context.Context, req ports.GrantRevokePermissionCommand) error {
	principle, err := service.auth.Verify(ctx, req.AuthenticatedCommand.Token)
	if err != nil {
		return err
	}
	canManage, err := service.CanManageCatagory(ctx, principle.ID, req.ObjectID)
	if err != nil {
		return err
	}
	if !canManage {
		return errors.New("User does not have enough permission")
	}
	permission := domain.CatagoryPermission{
		UserID:     req.SubjectID,
		CatagoryID: req.ObjectID,
		Permission: req.PermissionID,
	}
	return service.repo.RevokeCategoryPermission(ctx, permission)
}

func (service *PermissionService) CanManageChannel(ctx context.Context, userID, channelID, catagoryID string) (bool, error) {
	channelPerms, _, err := service.fetchChannelAndCatagoryPermissions(ctx, userID, channelID, catagoryID)
	if err != nil {
		return false, err
	}
	for _, perm := range channelPerms {
		if perm.Permission == domain.ChannelPermissionManage || perm.Permission == domain.ChannelPermissionAll {
			return true, nil
		}
	}
	return false, nil
}

func (service *PermissionService) CanManageCatagory(ctx context.Context, userID, catagoryID string) (bool, error) {
	catagoryPerms, err := service.repo.GetUserCatagoryPermissions(ctx, userID, catagoryID)
	if err != nil {
		return false, err
	}
	for _, perm := range catagoryPerms {
		if perm.Permission == domain.CatagoryPermissionManage || perm.Permission == domain.CatagoryPermissionAll {
			return true, nil
		}
	}
	return false, nil
}

func (service *PermissionService) fetchChannelAndCatagoryPermissions(
	ctx context.Context,
	userID,
	channelID,
	catagoryID string) ([]domain.ChannelPermission, []domain.CatagoryPermission, error) {
	channelPerms, err := service.repo.GetUserChannelPermissions(ctx, userID, channelID)
	if err != nil {
		return nil, nil, err
	}
	catagoryPerms, err := service.repo.GetUserCatagoryPermissions(ctx, userID, catagoryID)
	if err != nil {
		return nil, nil, err
	}
	return channelPerms, catagoryPerms, nil
}

func (service *PermissionService) CanSendChannelMessage(ctx context.Context, userID, channelID, catagoryID string) (bool, error) {
	channelPerms, catagoryPerms, err := service.fetchChannelAndCatagoryPermissions(ctx, userID, channelID, catagoryID)
	if err != nil {
		return false, err
	}
	for _, perm := range channelPerms {
		if perm.Permission == domain.ChannelPermissionSendMessage || perm.Permission == domain.ChannelPermissionAll {
			return true, nil
		}
	}
	for _, perm := range catagoryPerms {
		if perm.Permission == domain.CatagoryPermissionSendMessage || perm.Permission == domain.CatagoryPermissionAll {
			return true, nil
		}
	}
	return false, nil
}

func (service *PermissionService) CanViewChannel(ctx context.Context, userID, channelID, catagoryID string) (bool, error) {
	chatPerms, err := service.repo.GetUserChannelPermissions(ctx, userID, channelID)
	if err != nil {
		return false, err
	}
	for _, perm := range chatPerms {
		if perm.Permission == domain.ChannelPermissionView || perm.Permission == domain.ChannelPermissionAll {
			return true, nil
		}
	}
	return false, nil
}

func (service *PermissionService) CanCreateChannelInCatagory(ctx context.Context, userID, catagoryID string) (bool, error) {
	catagoryPerms, err := service.repo.GetUserCatagoryPermissions(ctx, userID, catagoryID)
	if err != nil {
		return false, err
	}
	for _, perm := range catagoryPerms {
		if perm.Permission == domain.CatagoryPermissionCreateChannel || perm.Permission == domain.CatagoryPermissionAll {
			return true, nil
		}
	}
	return false, nil
}

func (service *PermissionService) CanViewCatagory(ctx context.Context, userID, catagoryID string) (bool, error) {
	catagoryPerms, err := service.repo.GetUserCatagoryPermissions(ctx, userID, catagoryID)
	if err != nil {
		return false, err
	}
	for _, perm := range catagoryPerms {
		if perm.Permission == domain.CatagoryPermissionView || perm.Permission == domain.CatagoryPermissionAll {
			return true, nil
		}
	}
	return false, nil
}

func NewPermissionService(repo ports.ChatRepository) PermissionService {
	return PermissionService{repo: repo}
}
