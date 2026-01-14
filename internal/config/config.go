// Package config 提供配置管理功能
package config

import (
	"fmt"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 代理服务配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Upstream UpstreamConfig `yaml:"upstream"`
	Security SecurityConfig `yaml:"security"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Listen         string        `yaml:"listen"`           // 监听地址,如 ":8080"
	ReadTimeout    time.Duration `yaml:"read_timeout"`     // 读超时
	WriteTimeout   time.Duration `yaml:"write_timeout"`    // 写超时
	IdleTimeout    time.Duration `yaml:"idle_timeout"`     // 空闲超时
	MaxHeaderBytes int           `yaml:"max_header_bytes"` // 最大请求头字节数
}

// UpstreamConfig 上游配置
type UpstreamConfig struct {
	BaseURL string        `yaml:"base_url"` // 上游服务地址
	Timeout time.Duration `yaml:"timeout"`  // 请求超时
	Key     string        `yaml:"key"`      // 上游鉴权 Key
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	ProxyKey string `yaml:"proxy_key"` // 代理服务的鉴权 Key
}

// Manager 配置管理器,支持热加载
type Manager struct {
	mu          sync.RWMutex
	config      *Config
	configPath  string
	lastModTime time.Time
}

// NewManager 创建配置管理器
func NewManager(configPath string) (*Manager, error) {
	m := &Manager{
		configPath: configPath,
	}
	if err := m.loadConfig(); err != nil {
		return nil, err
	}
	return m, nil
}

// loadConfig 加载配置文件
func (m *Manager) loadConfig() error {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	if err := validateConfig(&cfg); err != nil {
		return fmt.Errorf("配置校验失败: %w", err)
	}

	info, err := os.Stat(m.configPath)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	m.mu.Lock()
	m.config = &cfg
	m.lastModTime = info.ModTime()
	m.mu.Unlock()

	return nil
}

// validateConfig 校验配置
func validateConfig(cfg *Config) error {
	if cfg.Server.Listen == "" {
		return fmt.Errorf("server.listen 不能为空")
	}
	if cfg.Upstream.BaseURL == "" {
		return fmt.Errorf("upstream.base_url 不能为空")
	}
	if cfg.Upstream.Key == "" {
		return fmt.Errorf("upstream.key 不能为空")
	}
	if cfg.Security.ProxyKey == "" {
		return fmt.Errorf("security.proxy_key 不能为空")
	}
	return nil
}

// Get 获取当前配置(只读副本)
func (m *Manager) Get() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return *m.config
}

// StartWatcher 启动配置文件监听,定期检查文件变更
func (m *Manager) StartWatcher(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			m.checkAndReload()
		}
	}()
}

// checkAndReload 检查文件是否变更并重新加载
func (m *Manager) checkAndReload() {
	info, err := os.Stat(m.configPath)
	if err != nil {
		// 文件不存在或无法访问,不处理
		return
	}

	m.mu.RLock()
	lastMod := m.lastModTime
	m.mu.RUnlock()

	if info.ModTime().After(lastMod) {
		if err := m.loadConfig(); err != nil {
			// 加载失败,保留旧配置,记录错误(调用方应在日志中处理)
			// 这里不打印日志以避免循环依赖
			return
		}
	}
}
