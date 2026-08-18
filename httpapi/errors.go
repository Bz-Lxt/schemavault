package httpapi

import (
	"net/http"

	"github.com/Bz-Lxt/schemavault/types"
)

// statusOf 把领域错误映射为 HTTP 状态码。
func statusOf(err error) int {
	switch err {
	case types.ErrInvalid:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrConflict, types.ErrDeprecated, types.ErrIncompat:
		return 409
	case types.ErrCanceled:
		return 499
	default:
		return 500
	}
}

// recoverer 包裹处理器，捕获 panic 返回 500，避免单次请求拖垮进程。
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeJSON(w, 500, map[string]string{"error": "internal"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
