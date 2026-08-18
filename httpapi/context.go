package httpapi

import (
	"context"
	"net/http"
	"time"
)

// requestContext 携带请求级元信息，便于日志与超时控制。
type requestContext struct {
	base    context.Context
	timeout time.Duration
}

// withTimeout 给请求派生一个带超时的子上下文。
func withTimeout(r *http.Request, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		return r.Context(), func() {}
	}
	return context.WithTimeout(r.Context(), d)
}

// methodGuard 限制请求方法，不匹配时返回 405。
func methodGuard(allowed string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != allowed {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		h(w, r)
	}
}

// clientIP 提取请求来源 IP，优先取 X-Forwarded-For。
func clientIP(r *http.Request) string {
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		return v
	}
	return r.RemoteAddr
}

// requestID 取请求头中的追踪标识，无则返回空。
func requestID(r *http.Request) string {
	return r.Header.Get("X-Request-Id")
}
