package workspaceclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestIsMemberUsesExecutor(t *testing.T) {
	ctx := t.Context()
	const userID = "user+name&another=value"
	client := New("http://workspace.example/", func(execCtx context.Context, req *http.Request) (*http.Response, error) {
		if execCtx != ctx || req.Context() != ctx {
			t.Fatal("membership request did not use the caller's context")
		}
		if req.Method != http.MethodGet || req.URL.EscapedPath() != "/workspaces/team%2Fone/membership" {
			t.Fatalf("unexpected membership request: %s %s", req.Method, req.URL)
		}
		if got := req.URL.Query().Get("user_id"); got != userID {
			t.Fatalf("user_id = %q, want %q", got, userID)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"is_member":true}`)),
		}, nil
	})

	if member, err := client.IsMember(ctx, "team/one", userID); err != nil || !member {
		t.Fatalf("IsMember() = %t, %v, want true, nil", member, err)
	}
}

func TestIsMemberReportsServiceUnavailable(t *testing.T) {
	client := New("http://workspace.example", func(context.Context, *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
	})

	if _, err := client.IsMember(t.Context(), "team", "user"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("IsMember() error = %v, want ErrUnavailable", err)
	}
}
