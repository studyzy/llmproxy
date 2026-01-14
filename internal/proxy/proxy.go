// Package proxy 提供反向代理功能
package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// Proxy 反向代理
type Proxy struct {
	reverseProxy *httputil.ReverseProxy
	upstreamKey  string
	baseURL      string
}

// New 创建反向代理
func New(baseURL, upstreamKey string, timeout time.Duration) (*Proxy, error) {
	target, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	proxy := &Proxy{
		baseURL:     baseURL,
		upstreamKey: upstreamKey,
	}

	// 创建反向代理
	rp := httputil.NewSingleHostReverseProxy(target)

	// 自定义 Director 以修改请求
	originalDirector := rp.Director
	rp.Director = func(req *http.Request) {
		originalDirector(req)
		// 注入上游鉴权 Key
		req.Header.Set("Authorization", "Bearer "+upstreamKey)
		// 设置正确的 Host
		req.Host = target.Host
	}

	// 配置传输层以支持流式响应
	rp.Transport = &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  true, // 禁用压缩以支持流式
	}

	// 设置刷新间隔以支持 SSE
	rp.FlushInterval = 100 * time.Millisecond

	proxy.reverseProxy = rp
	return proxy, nil
}

// ServeHTTP 实现 http.Handler 接口
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 检查路径是否以 /v1/ 开头
	if !strings.HasPrefix(r.URL.Path, "/v1/") {
		http.Error(w, "Bad Request: only /v1/* paths are supported", http.StatusBadRequest)
		return
	}

	p.reverseProxy.ServeHTTP(w, r)
}
