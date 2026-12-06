package web

import (
	"crypto/rand"
	"encoding/base64"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/logging"
)

const requestIDHeader = "X-Request-ID"

// ResWriterWithStatus records the first final response status.
type ResWriterWithStatus struct {
	http.ResponseWriter
	status int
}

func (r *ResWriterWithStatus) WriteHeader(code int) {
	r.ResponseWriter.WriteHeader(code)
	if r.status == 0 && (code >= http.StatusOK || code == http.StatusSwitchingProtocols) {
		r.status = code
	}
}

func (r *ResWriterWithStatus) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(p)
}

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// LoggingMiddleware generates a request ID, stores it in the request context
// (so downstream *Context log calls auto-attach it via the ctxHandler),
// delegates to next, then logs one structured line per request.
func LoggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := newRequestID()
		w.Header().Set(requestIDHeader, requestID)

		ctx := logging.WithValue(r.Context(), requestID)

		newWriter := &ResWriterWithStatus{ResponseWriter: w}

		next.ServeHTTP(newWriter, r.WithContext(ctx))

		status := newWriter.status
		if status == 0 {
			status = http.StatusOK
		}
		logger.InfoContext(ctx, "http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", status),
		)
	})
}

// RecoverMiddleware logs handler panics and writes a 500 before the response is committed.
func RecoverMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			value := recover()
			if value == nil {
				return
			}
			if value == http.ErrAbortHandler {
				panic(value)
			}
			logger.ErrorContext(r.Context(), "panic recovered",
				slog.Any("panic", value),
				slog.String("stack", string(debug.Stack())),
			)
			if recorder, ok := w.(*ResWriterWithStatus); ok && recorder.status != 0 {
				panic(http.ErrAbortHandler)
			}
			status, response := classifyError(domain.ErrInternal)
			writeErrorResponse(w, status, response)
		}()
		next.ServeHTTP(w, r)
	})
}
