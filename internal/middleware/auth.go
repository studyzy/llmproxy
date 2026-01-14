// Package middleware 提供 HTTP 中间件
package middleware

import (
	"net/http"
	"strings"
)

// AuthMiddleware 创建鉴权中间件
func AuthMiddleware(proxyKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")

			// 检查 Authorization 头格式
			if !strings.HasPrefix(auth, "Bearer ") {
				http.Error(w, "Unauthorized: missing or invalid Authorization header", http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(auth, "Bearer ")
			if token != proxyKey {
				http.Error(w, "Unauthorized: invalid proxy key", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
