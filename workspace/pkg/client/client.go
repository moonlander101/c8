package workspaceclient

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

type WorkspaceClient struct {
	BaseURL string
}

type Workspace struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Metadata map[string]any `json:"metadata"`
	OwnerID  string         `json:"owner_id"`
	Access   string         `json:"access"`
}

type MembershipResponse struct {
	IsMember bool `json:"is_member"`
}

func (c *WorkspaceClient) IsUserInWorkspaceRequest(userID, workspaceID string) (*http.Request, error) {
	base := strings.TrimRight(c.BaseURL, "/")
	url := fmt.Sprintf("%s/workspaces/%s/membership?user_id=%s", base, workspaceID, userID)
	return http.NewRequest(http.MethodGet, url, nil)
}

func (c *WorkspaceClient) GetUserWorkspaces(userID string) ([]Workspace, error) {
	res, err := http.Get(c.BaseURL + "/workspaces/user")
	if err != nil {
		log.Printf(err.Error())
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	var data []Workspace
	if err = json.Unmarshal(body, &data); err != nil {
		log.Printf(err.Error())
		return nil, err
	}

	return data, nil
}
