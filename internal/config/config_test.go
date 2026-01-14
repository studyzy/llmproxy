package config

import (
	"os"
	"testing"
	"time"
)

func Test_LoadConfig(t *testing.T) {
	// 创建临时配置文件
	tmpfile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	configContent := `
server:
  listen: ":8080"
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 60s
  max_header_bytes: 1048576

upstream:
  base_url: "https://api.openai.com"
  timeout: 60s
  key: "sk-test-upstream-key"

security:
  proxy_key: "test-proxy-key"
`
	if _, err := tmpfile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpfile.Close()

	// 测试加载配置
	manager, err := NewManager(tmpfile.Name())
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	cfg := manager.Get()

	if cfg.Server.Listen != ":8080" {
		t.Errorf("期望 listen 为 :8080, 实际 %s", cfg.Server.Listen)
	}
	if cfg.Upstream.BaseURL != "https://api.openai.com" {
		t.Errorf("期望 base_url 为 https://api.openai.com, 实际 %s", cfg.Upstream.BaseURL)
	}
	if cfg.Security.ProxyKey != "test-proxy-key" {
		t.Errorf("期望 proxy_key 为 test-proxy-key, 实际 %s", cfg.Security.ProxyKey)
	}
}

func Test_ValidateConfig(t *testing.T) {
	tests := []struct {
		name      string
		cfg       Config
		expectErr bool
	}{
		{
			name: "有效配置",
			cfg: Config{
				Server: ServerConfig{
					Listen: ":8080",
				},
				Upstream: UpstreamConfig{
					BaseURL: "https://api.openai.com",
					Key:     "sk-test",
				},
				Security: SecurityConfig{
					ProxyKey: "proxy-key",
				},
			},
			expectErr: false,
		},
		{
			name: "缺少 listen",
			cfg: Config{
				Upstream: UpstreamConfig{
					BaseURL: "https://api.openai.com",
					Key:     "sk-test",
				},
				Security: SecurityConfig{
					ProxyKey: "proxy-key",
				},
			},
			expectErr: true,
		},
		{
			name: "缺少 base_url",
			cfg: Config{
				Server: ServerConfig{
					Listen: ":8080",
				},
				Upstream: UpstreamConfig{
					Key: "sk-test",
				},
				Security: SecurityConfig{
					ProxyKey: "proxy-key",
				},
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(&tt.cfg)
			if (err != nil) != tt.expectErr {
				t.Errorf("期望错误: %v, 实际错误: %v", tt.expectErr, err)
			}
		})
	}
}

func Test_ConfigHotReload(t *testing.T) {
	// 创建临时配置文件
	tmpfile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	initialConfig := `
server:
  listen: ":8080"
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 60s
  max_header_bytes: 1048576

upstream:
  base_url: "https://api.openai.com"
  timeout: 60s
  key: "sk-initial-key"

security:
  proxy_key: "initial-proxy-key"
`
	if _, err := tmpfile.Write([]byte(initialConfig)); err != nil {
		t.Fatal(err)
	}
	tmpfile.Close()

	// 创建配置管理器
	manager, err := NewManager(tmpfile.Name())
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	// 验证初始配置
	cfg := manager.Get()
	if cfg.Security.ProxyKey != "initial-proxy-key" {
		t.Errorf("期望初始 proxy_key 为 initial-proxy-key, 实际 %s", cfg.Security.ProxyKey)
	}

	// 修改配置文件
	time.Sleep(100 * time.Millisecond) // 确保文件修改时间不同
	updatedConfig := `
server:
  listen: ":8080"
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 60s
  max_header_bytes: 1048576

upstream:
  base_url: "https://api.openai.com"
  timeout: 60s
  key: "sk-updated-key"

security:
  proxy_key: "updated-proxy-key"
`
	if err := os.WriteFile(tmpfile.Name(), []byte(updatedConfig), 0644); err != nil {
		t.Fatal(err)
	}

	// 触发热加载
	manager.checkAndReload()

	// 验证配置已更新
	cfg = manager.Get()
	if cfg.Security.ProxyKey != "updated-proxy-key" {
		t.Errorf("期望更新后 proxy_key 为 updated-proxy-key, 实际 %s", cfg.Security.ProxyKey)
	}
}
