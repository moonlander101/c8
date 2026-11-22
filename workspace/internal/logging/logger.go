package logging

import (
	"context"
	"log/slog"
	"os"
)

type ctxKey struct{}

var requestIDKey ctxKey = ctxKey{}

type WorkspaceLogger struct {
	inner slog.Handler
}

func (h WorkspaceLogger) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h WorkspaceLogger) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(requestIDKey).(string); ok && id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.inner.Handle(ctx, r)
}

func (h WorkspaceLogger) WithAttrs(attrs []slog.Attr) slog.Handler {
	return WorkspaceLogger{inner: h.inner.WithAttrs(attrs)}
}

func (h WorkspaceLogger) WithGroup(name string) slog.Handler {
	return WorkspaceLogger{inner: h.inner.WithGroup(name)}
}

// NewLogger builds a *slog.Logger for the given stage, wrapped so that
// request_id is auto-injected from each log call's context. Non-production
// stages use Debug level with a human-readable text handler; production uses
// Info level with structured JSON. All output goes to stdout.
func NewLogger(stage string) *slog.Logger {
	opts := &slog.HandlerOptions{}
	if stage != "production" {
		opts.Level = slog.LevelDebug
		return slog.New(WorkspaceLogger{inner: slog.NewTextHandler(os.Stdout, opts)})
	}
	opts.Level = slog.LevelInfo
	return slog.New(WorkspaceLogger{inner: slog.NewJSONHandler(os.Stdout, opts)})
}

// WithValue returns a copy of ctx carrying the given request_id, so that log
// calls passing this ctx (via the *Context method variants) emit the id.
func WithValue(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// RequestIDFromContext returns the request_id stored in ctx, if any.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok && id != ""
}
