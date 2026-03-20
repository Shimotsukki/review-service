package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// ============================================
// [本次修改] 配置中心客户端
// 功能：支持从本地文件或远程配置中心加载配置
// 适用端：C端(用户)、B端(商家)、O端(运营)
// 修改时间：2026-03-08
// ============================================

// ConfigCenter 配置中心接口
// [本次修改] 定义配置中心接口，支持多种实现
type ConfigCenter interface {
	// Get 获取配置值
	Get(key string) (string, error)
	// GetJSON 获取JSON配置并解析
	GetJSON(key string, v interface{}) error
	// Watch 监听配置变化
	Watch(key string, callback func(string))
	// Close 关闭配置中心连接
	Close() error
}

// FileConfigCenter 文件配置中心实现
// [本次修改] 基于本地文件的配置中心实现
type FileConfigCenter struct {
	configPath string
	data       map[string]interface{}
	mu         sync.RWMutex
	watchers   map[string][]func(string)
}

// NewFileConfigCenter 创建文件配置中心
// [本次修改] 配置文件中心构造函数
func NewFileConfigCenter(configPath string) (*FileConfigCenter, error) {
	fcc := &FileConfigCenter{
		configPath: configPath,
		data:       make(map[string]interface{}),
		watchers:   make(map[string][]func(string)),
	}

	// 初始加载配置
	if err := fcc.load(); err != nil {
		return nil, err
	}

	// 启动定时刷新
	go fcc.watchLoop()

	return fcc, nil
}

// load 从文件加载配置
// [本次修改] 加载配置文件
func (fcc *FileConfigCenter) load() error {
	data, err := os.ReadFile(fcc.configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %v", err)
	}

	fcc.mu.Lock()
	defer fcc.mu.Unlock()

	if err := json.Unmarshal(data, &fcc.data); err != nil {
		return fmt.Errorf("failed to parse config file: %v", err)
	}

	return nil
}

// watchLoop 定时检查配置变化
// [本次修改] 实现配置热更新
func (fcc *FileConfigCenter) watchLoop() {
	ticker := time.NewTicker(30 * time.Second) // 每30秒检查一次
	defer ticker.Stop()

	for range ticker.C {
		if err := fcc.load(); err != nil {
			fmt.Printf("[CONFIG] Failed to reload config: %v\n", err)
			continue
		}

		// 通知所有监听器
		fcc.mu.RLock()
		for key, callbacks := range fcc.watchers {
			if value, ok := fcc.data[key]; ok {
				jsonValue, _ := json.Marshal(value)
				for _, callback := range callbacks {
					go callback(string(jsonValue))
				}
			}
		}
		fcc.mu.RUnlock()
	}
}

// Get 获取配置值
// [本次修改] 实现配置获取
func (fcc *FileConfigCenter) Get(key string) (string, error) {
	fcc.mu.RLock()
	defer fcc.mu.RUnlock()

	value, ok := fcc.data[key]
	if !ok {
		return "", fmt.Errorf("config key not found: %s", key)
	}

	jsonValue, err := json.Marshal(value)
	if err != nil {
		return "", err
	}

	return string(jsonValue), nil
}

// GetJSON 获取JSON配置并解析
// [本次修改] 实现配置解析
func (fcc *FileConfigCenter) GetJSON(key string, v interface{}) error {
	value, err := fcc.Get(key)
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(value), v)
}

// Watch 监听配置变化
// [本次修改] 实现配置监听
func (fcc *FileConfigCenter) Watch(key string, callback func(string)) {
	fcc.mu.Lock()
	defer fcc.mu.Unlock()

	fcc.watchers[key] = append(fcc.watchers[key], callback)
}

// Close 关闭配置中心
// [本次修改] 实现资源释放
func (fcc *FileConfigCenter) Close() error {
	// 清理资源
	fcc.mu.Lock()
	fcc.watchers = make(map[string][]func(string))
	fcc.mu.Unlock()
	return nil
}

// GlobalConfigCenter 全局配置中心实例
// [本次修改] 创建全局配置中心
var GlobalConfigCenter ConfigCenter

// InitConfigCenter 初始化配置中心
// [本次修改] 配置中心初始化函数
func InitConfigCenter(configPath string) error {
	fcc, err := NewFileConfigCenter(configPath)
	if err != nil {
		return err
	}

	GlobalConfigCenter = fcc
	fmt.Printf("[CONFIG] Config center initialized with path: %s\n", configPath)
	return nil
}

// GetConfig 获取配置值（便捷函数）
// [本次修改] 提供便捷访问函数
func GetConfig(key string) (string, error) {
	if GlobalConfigCenter == nil {
		return "", fmt.Errorf("config center not initialized")
	}
	return GlobalConfigCenter.Get(key)
}

// GetConfigJSON 获取JSON配置（便捷函数）
// [本次修改] 提供便捷访问函数
func GetConfigJSON(key string, v interface{}) error {
	if GlobalConfigCenter == nil {
		return fmt.Errorf("config center not initialized")
	}
	return GlobalConfigCenter.GetJSON(key, v)
}

// JWTConfig JWT配置结构
// [本次修改] 定义JWT配置结构体
type JWTConfig struct {
	Secret     string `json:"secret"`
	ExpireTime int    `json:"expire_time"` // 小时
}

// RateLimitConfig 限流配置结构
// [本次修改] 定义限流配置结构体
type RateLimitConfig struct {
	QPS   int `json:"qps"`
	Burst int `json:"burst"`
}

// CircuitBreakerConfig 熔断配置结构
// [本次修改] 定义熔断配置结构体
type CircuitBreakerConfig struct {
	FailureThreshold int `json:"failure_threshold"`
	SuccessThreshold int `json:"success_threshold"`
	Timeout          int `json:"timeout"` // 秒
}

// LoadJWTConfig 加载JWT配置
// [本次修改] 从配置中心加载JWT配置
func LoadJWTConfig() (*JWTConfig, error) {
	config := &JWTConfig{
		Secret:     "review-system-secret-key-2026",
		ExpireTime: 24,
	}

	if err := GetConfigJSON("jwt", config); err != nil {
		fmt.Printf("[CONFIG] Using default JWT config: %v\n", err)
	}

	return config, nil
}

// LoadRateLimitConfig 加载限流配置
// [本次修改] 从配置中心加载限流配置
func LoadRateLimitConfig() (*RateLimitConfig, error) {
	config := &RateLimitConfig{
		QPS:   100,
		Burst: 150,
	}

	if err := GetConfigJSON("ratelimit", config); err != nil {
		fmt.Printf("[CONFIG] Using default rate limit config: %v\n", err)
	}

	return config, nil
}

// LoadCircuitBreakerConfig 加载熔断配置
// [本次修改] 从配置中心加载熔断配置
func LoadCircuitBreakerConfig() (*CircuitBreakerConfig, error) {
	config := &CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 3,
		Timeout:          30,
	}

	if err := GetConfigJSON("circuitbreaker", config); err != nil {
		fmt.Printf("[CONFIG] Using default circuit breaker config: %v\n", err)
	}

	return config, nil
}
