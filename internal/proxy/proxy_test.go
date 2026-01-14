package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func Test_ProxyHeaderInjection(t *testing.T) {
	const upstreamKey = "sk-upstream-test-key"

	// 创建模拟上游服务器
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 检查 Authorization 头是否正确注入
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+upstreamKey {
			t.Errorf("期望 Authorization 为 'Bearer %s', 实际 '%s'", upstreamKey, auth)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("upstream response"))
	}))
	defer upstream.Close()

	// 创建代理
	proxy, err := New(upstream.URL, upstreamKey, 30*time.Second)
	if err != nil {
		t.Fatalf("创建代理失败: %v", err)
	}

	// 创建测试请求
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader("test body"))
	req.Header.Set("Authorization", "Bearer client-key")
	w := httptest.NewRecorder()

	// 执行请求
	proxy.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 200, 实际 %d", w.Code)
	}
}

func Test_ProxyPathRestriction(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	proxy, err := New(upstream.URL, "test-key", 30*time.Second)
	if err != nil {
		t.Fatalf("创建代理失败: %v", err)
	}

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{
			name:           "允许 /v1/ 路径",
			path:           "/v1/chat/completions",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "拒绝非 /v1/ 路径",
			path:           "/api/test",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "拒绝根路径",
			path:           "/",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()

			proxy.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("路径 %s: 期望状态码 %d, 实际 %d", tt.path, tt.expectedStatus, w.Code)
			}
		})
	}
}

func Test_ProxyStreamingResponse(t *testing.T) {
	// 创建模拟流式上游服务器
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("ResponseWriter 不支持 Flusher")
			return
		}

		// 模拟流式响应
		for i := 0; i < 3; i++ {
			w.Write([]byte("data: chunk " + string(rune('0'+i)) + "\n\n"))
			flusher.Flush()
			time.Sleep(10 * time.Millisecond)
		}
	}))
	defer upstream.Close()

	proxy, err := New(upstream.URL, "test-key", 30*time.Second)
	if err != nil {
		t.Fatalf("创建代理失败: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"stream":true}`))
	w := httptest.NewRecorder()

	proxy.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 200, 实际 %d", w.Code)
	}

	body, _ := io.ReadAll(w.Body)
	bodyStr := string(body)

	// 验证流式响应包含所有 chunk
	for i := 0; i < 3; i++ {
		expected := "data: chunk " + string(rune('0'+i))
		if !strings.Contains(bodyStr, expected) {
			t.Errorf("响应体缺少预期内容: %s", expected)
		}
	}
}
