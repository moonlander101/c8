package web

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moonlander101/c8-workspace/internal/logging"
)

func TestRecoverMiddlewareReturnsJSON500(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler := LoggingMiddleware(logger, RecoverMiddleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := logging.RequestIDFromContext(r.Context())
		if !ok || id != w.Header().Get(requestIDHeader) {
			t.Error("request context and response header must share a request ID")
		}
		panic("private panic details")
	})))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/workspaces", nil))
	if recorder.Code != http.StatusInternalServerError || recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("status = %d, headers = %v", recorder.Code, recorder.Header())
	}
	var response ErrorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if want := (ErrorResponse{Code: "INTERNAL_SERVER_ERROR", Message: "internal server error"}); response != want {
		t.Fatalf("response = %+v, want %+v", response, want)
	}
	output := logs.String()
	for _, field := range []string{`"msg":"panic recovered"`, `"panic":"private panic details"`, `"stack":"goroutine`, `"msg":"http request"`, `"status":500`} {
		if !strings.Contains(output, field) {
			t.Errorf("missing %s in logs: %s", field, output)
		}
	}
}

func TestRecoverMiddlewareAbortsCommittedResponse(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler := LoggingMiddleware(logger, RecoverMiddleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("partial response"))
		panic("write interrupted")
	})))

	recorder := httptest.NewRecorder()
	defer func() {
		if value := recover(); value != http.ErrAbortHandler {
			t.Fatalf("recovered %v, want http.ErrAbortHandler", value)
		}
		if recorder.Code != http.StatusOK || recorder.Body.String() != "partial response" {
			t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
		}
		if !strings.Contains(logs.String(), `"msg":"panic recovered"`) {
			t.Fatalf("missing panic log: %s", logs.String())
		}
	}()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/workspaces", nil))
}
