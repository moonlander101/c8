package adapters

import (
	"c8/modules/chat/api"
	"c8/modules/chat/internal/ports"
	"context"
)

type PublicChatService struct {
	internal ports.ChatService
}

func NewPublicChatService(internal ports.ChatService) api.ChatService {
	return &PublicChatService{internal: internal}
}

func (p *PublicChatService) ListChats(ctx context.Context) ([]api.ChatChannel, error) {
	domainChannels, err := p.internal.ListChats(ctx)
	if err != nil {
		return nil, err
	}

	publicChannels := make([]api.ChatChannel, len(domainChannels))
	for i, dc := range domainChannels {
		publicChannels[i] = api.ChatChannel{
			ID:   dc.ID,
			Name: dc.Name,
		}
	}

	return publicChannels, nil
}

func (p *PublicChatService) SendMessage(ctx context.Context, channelID string, typeOf string, content string) error {
	return p.internal.SendMessage(ctx, channelID, typeOf, content)
}
