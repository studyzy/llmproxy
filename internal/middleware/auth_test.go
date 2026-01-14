package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func Test_AuthMiddleware(t *testing.T) {
	const validKey = "test-proxy-key"

	handler := AuthMiddleware(validKey)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "有效的 Bearer token",
			authHeader:     "Bearer " + validKey,
			expectedStatus: http.StatusOK,
			expectedBody:   "success",
		},
		{
			name:           "无效的 Bearer token",
			authHeader:     "Bearer invalid-key",
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "Unauthorized: invalid proxy key\n",
		},
		{
			name:           "缺少 Bearer 前缀",
			authHeader:     validKey,
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "Unauthorized: missing or invalid Authorization header\n",
		},
		{
			name:           "空 Authorization 头",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "Unauthorized: missing or invalid Authorization header\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("期望状态码 %d, 实际 %d", tt.expectedStatus, w.Code)
			}

			if w.Body.String() != tt.expectedBody {
				t.Errorf("期望响应体 %q, 实际 %q", tt.expectedBody, w.Body.String())
			}
		})
	}
}
