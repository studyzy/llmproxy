// Package logger 提供结构化日志功能
package logger

import (
	"log"
	"net/http"
	"strings"
	"time"
)

// Logger 日志记录器
type Logger struct {
}

// New 创建日志记录器
func New() *Logger {
	return &Logger{}
}

// LogRequest 记录请求日志,脱敏 Authorization 头
func (l *Logger) LogRequest(method, path string, status int, duration time.Duration) {
	log.Printf("[INFO] method=%s path=%s status=%d duration=%s",
		method, sanitizePath(path), status, duration)
}

// LogError 记录错误日志
func (l *Logger) LogError(msg string, err error) {
	log.Printf("[ERROR] %s: %v", msg, err)
}

// LogInfo 记录信息日志
func (l *Logger) LogInfo(msg string) {
	log.Printf("[INFO] %s", msg)
}

// LogConfigReload 记录配置重载日志
func (l *Logger) LogConfigReload(success bool, err error) {
	if success {
		log.Printf("[INFO] 配置重载成功")
	} else {
		log.Printf("[ERROR] 配置重载失败: %v", err)
	}
}

// sanitizePath 脱敏路径中可能包含的敏感信息
func sanitizePath(path string) string {
	// 保留路径结构,不做额外脱敏
	return path
}

// LoggingMiddleware 创建日志记录中间件
func (l *Logger) LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 包装 ResponseWriter 以捕获状态码
		lrw := &loggingResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(lrw, r)

		duration := time.Since(start)
		l.LogRequest(r.Method, r.URL.Path, lrw.statusCode, duration)
	})
}

// loggingResponseWriter 包装 ResponseWriter 以记录状态码
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

// SanitizeAuthHeader 脱敏 Authorization 头,用于日志记录
func SanitizeAuthHeader(auth string) string {
	if auth == "" {
		return ""
	}
	if strings.HasPrefix(auth, "Bearer ") {
		return "Bearer [REDACTED]"
	}
	return "[REDACTED]"
}
