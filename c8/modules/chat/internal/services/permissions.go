package services

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/ports"
	"context"
)

type PermissionService struct {
	repo ports.ChatRepository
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

func NewPermissionService(repo ports.ChatRepository) *PermissionService {
	return &PermissionService{repo: repo}
}
