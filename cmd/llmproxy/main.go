// Package main LLM Proxy 服务主程序
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/studyzy/llmproxy/internal/config"
	"github.com/studyzy/llmproxy/internal/logger"
	"github.com/studyzy/llmproxy/internal/middleware"
	"github.com/studyzy/llmproxy/internal/proxy"
)

const defaultConfigPath = "./config.yaml"

func main() {
	// 解析命令行参数
	configPath := flag.String("config", defaultConfigPath, "配置文件路径")
	flag.Parse()

	// 加载配置
	configManager, err := config.NewManager(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 启动配置热加载
	configManager.StartWatcher(5 * time.Second)

	// 初始化日志
	lg := logger.New()
	lg.LogInfo("LLM Proxy 服务启动中...")

	// 获取初始配置
	cfg := configManager.Get()

	// 创建反向代理
	proxyHandler, err := proxy.New(cfg.Upstream.BaseURL, cfg.Upstream.Key, cfg.Upstream.Timeout)
	if err != nil {
		log.Fatalf("创建代理失败: %v", err)
	}

	// 构建中间件链
	handler := middleware.AuthMiddleware(cfg.Security.ProxyKey)(proxyHandler)
	handler = lg.LoggingMiddleware(handler)

	// 创建路由
	mux := http.NewServeMux()

	// 健康检查端点
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// 代理路由
	mux.Handle("/v1/", handler)

	// 创建 HTTP 服务器
	server := &http.Server{
		Addr:           cfg.Server.Listen,
		Handler:        mux,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	// 启动服务器
	go func() {
		lg.LogInfo("服务监听地址: " + cfg.Server.Listen)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.LogError("服务启动失败", err)
			os.Exit(1)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	lg.LogInfo("服务正在关闭...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		lg.LogError("服务关闭失败", err)
		os.Exit(1)
	}

	lg.LogInfo("服务已关闭")
}
