package httpapi

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"retaincore/internal/service"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// withMiddleware 为处理器添加操作者注入、请求日志与崩溃恢复。
func withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("请求处理崩溃", "panic", recovered, "stack", string(debug.Stack()))
				writeError(recorder, &panicError{})
			}
			slog.Info("HTTP 请求", "method", r.Method, "path", r.URL.Path, "status", recorder.status, "duration", time.Since(start))
		}()

		actor := r.Header.Get("X-Actor")
		ctx := service.WithActor(r.Context(), actor)
		next.ServeHTTP(recorder, r.WithContext(ctx))
	})
}

type panicError struct{}

func (p *panicError) Error() string { return "服务器内部错误" }
