package web

import (
	"net/http"
	"testing"

	"github.com/moonlander101/c8-chat/internal/domain"
)

func TestCreateChannelRequestValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		request CreateChannelRequest
		wantErr bool
	}{
		{
			name: "accepts text channel",
			request: CreateChannelRequest{
				ServerID:   "server-1",
				CategoryID: "category-1",
				Name:       "general",
				Type:       domain.ChannelTypeText,
			},
		},
		{
			name: "accepts voice channel",
			request: CreateChannelRequest{
				ServerID:   "server-1",
				CategoryID: "category-1",
				Name:       "Lobby",
				Type:       domain.ChannelTypeVoice,
			},
		},
		{name: "requires server", request: CreateChannelRequest{CategoryID: "category-1", Name: "general", Type: domain.ChannelTypeText}, wantErr: true},
		{name: "requires category", request: CreateChannelRequest{ServerID: "server-1", Name: "general", Type: domain.ChannelTypeText}, wantErr: true},
		{name: "requires name", request: CreateChannelRequest{ServerID: "server-1", CategoryID: "category-1", Type: domain.ChannelTypeText}, wantErr: true},
		{name: "rejects unknown type", request: CreateChannelRequest{ServerID: "server-1", CategoryID: "category-1", Name: "general", Type: "forum"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.request.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCreateChannelErrorsMapToHTTPStatus(t *testing.T) {
	t.Parallel()

	if status := mapErrorToStatus(domain.ErrCategoryNotFound); status != http.StatusNotFound {
		t.Fatalf("category not found status = %d, want %d", status, http.StatusNotFound)
	}
	if status := mapErrorToStatus(domain.ErrCategoryNotInServer); status != http.StatusBadRequest {
		t.Fatalf("category mismatch status = %d, want %d", status, http.StatusBadRequest)
	}
}
