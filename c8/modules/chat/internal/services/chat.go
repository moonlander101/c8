package services

import (
	"c8/modules/chat/internal/domain"
	"c8/modules/chat/ports"
	"context"
	"errors"
)

type chatService struct {
	repo               ports.ChatRepository
	permissionsService PermissionService
}

func (service chatService) ListCatagories(ctx context.Context, req ports.ListCatagoriesCommand) ([]ports.ChatCatagory, error) {
	res := []ports.ChatCatagory{}

	catagories, err := service.repo.GetAllCatagoriesByServerID(ctx, req.ServerID)
	if err != nil {
		return nil, err
	}

	for _, catagory := range catagories {
		canView, err := service.permissionsService.CanViewCatagory(ctx, req.Principal.ID, catagory.ID)
		if err != nil {
			return nil, err
		}
		if canView {
			res = append(res, catagory)
		}
	}

	return res, nil
}

func (service chatService) ListCatagoryChannels(ctx context.Context, req ports.ListCatagoryChannelsCommand) ([]ports.ChatChannel, error) {
	res := []ports.ChatChannel{}
	println("Something")
	canView, err := service.permissionsService.CanViewCatagory(ctx, req.Principal.ID, req.CatagoryID)
	if err != nil {
		return nil, err
	}
	if !canView {
		return nil, errors.New("User does not have permission to view this category")
	}

	channels, err := service.repo.GetAllChannelsByCatagoryID(ctx, req.CatagoryID)
	if err != nil {
		return nil, err
	}

	for _, channel := range channels {
		canView, err := service.permissionsService.CanViewChannel(ctx, req.Principal.ID, channel.ID, channel.CatagoryID)
		if err != nil {
			return nil, err
		}
		if canView {
			res = append(res, channel)
		}
	}

	return res, nil
}

func (service chatService) SendMessage(ctx context.Context, req ports.SendMessageCommand) error {

	canSend, err := service.permissionsService.CanSendChannelMessage(ctx, req.Principal.ID, req.ChannelID, req.CatagoryID)
	if err != nil {
		return err
	}

	if !canSend {
		return errors.New("User does not have permission to send messages in this channel")
	}

	_, err = service.repo.GetChannelByID(ctx, req.ChannelID)
	if err != nil {
		return err
	}

	domainMsg, err := domain.NewMessage(req.Principal.ID, req.TypeOf, req.Content, req.ChannelID)
	if err != nil {
		return err
	}

	portMsg := ports.Message{
		ID:        domainMsg.ID,
		CreatedAt: domainMsg.CreatedAt,
		UserID:    domainMsg.UserID,
		Type:      req.TypeOf,
		Content:   req.Content,
		ChannelID: req.ChannelID,
	}

	err = service.repo.SaveMessage(ctx, req.ChannelID, portMsg)
	if err != nil {
		return errors.New("Could not create a new message in the database")
	}
	return nil
}

func NewChatService(repo ports.ChatRepository, permissionService PermissionService) ports.ChatService {
	return &chatService{repo: repo, permissionsService: permissionService}
}
