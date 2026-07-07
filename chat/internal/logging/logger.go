package logging

import (
	"context"
	"log/slog"
	"os"
)

type ctxKey struct{ name string }

var (
	requestIDKey    = ctxKey{"request_id"}
	connectionIDKey = ctxKey{"connection_id"}
	eventIDKey      = ctxKey{"event_id"}
)

// ctxHandler is a slog.Handler decorator that injects any request_id,
// connection_id, and event_id stored in each log call's context into the
// record, so request/event-scoped correlation is automatic for any caller
// using the *Context method variants (InfoContext, etc.).
type ctxHandler struct {
	inner slog.Handler
}

func (h ctxHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h ctxHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(requestIDKey).(string); ok && id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	if id, ok := ctx.Value(connectionIDKey).(string); ok && id != "" {
		r.AddAttrs(slog.String("connection_id", id))
	}
	if id, ok := ctx.Value(eventIDKey).(string); ok && id != "" {
		r.AddAttrs(slog.String("event_id", id))
	}
	return h.inner.Handle(ctx, r)
}

func (h ctxHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return ctxHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h ctxHandler) WithGroup(name string) slog.Handler {
	return ctxHandler{inner: h.inner.WithGroup(name)}
}

// NewLogger builds a *slog.Logger for the given stage, wrapped so that
// request_id / connection_id / event_id are auto-injected from each log
// call's context. Non-production stages use Debug level with a human-readable
// text handler; production uses Info level with structured JSON. All output
// goes to stdout.
func NewLogger(stage string) *slog.Logger {
	opts := &slog.HandlerOptions{}
	if stage != "production" {
		opts.Level = slog.LevelDebug
		return slog.New(ctxHandler{inner: slog.NewTextHandler(os.Stdout, opts)})
	}
	opts.Level = slog.LevelInfo
	return slog.New(ctxHandler{inner: slog.NewJSONHandler(os.Stdout, opts)})
}

// WithRequestValue returns a copy of ctx carrying the given request_id, so
// that log calls passing this ctx (via the *Context method variants) emit it.
func WithRequestValue(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// WithConnectionValue returns a copy of ctx carrying the given connection_id
// for WebSocket-scoped correlation.
func WithConnectionValue(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, connectionIDKey, id)
}

// WithEventValue returns a copy of ctx carrying the given event_id for
// pub/sub-scoped correlation.
func WithEventValue(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, eventIDKey, id)
}

// RequestIDFromContext returns the request_id stored in ctx, if any.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok && id != ""
}

// ConnectionIDFromContext returns the connection_id stored in ctx, if any.
func ConnectionIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(connectionIDKey).(string)
	return id, ok && id != ""
}

// EventIDFromContext returns the event_id stored in ctx, if any.
func EventIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(eventIDKey).(string)
	return id, ok && id != ""
}
