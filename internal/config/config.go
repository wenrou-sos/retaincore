package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 汇总运行所需的全部配置，均在启动时校验。
type Config struct {
	Address          string
	DatabasePath     string
	EvaluateInterval time.Duration
	ExecuteInterval  time.Duration
	MaxAttempts      int
	Workers          int
	PurgeTimeout     time.Duration
	LogLevel         string
}

// Load 从环境变量加载配置并应用安全默认值，非法配置直接报错。
func Load() (Config, error) {
	cfg := Config{
		Address:          getString("RETAINCORE_ADDRESS", "127.0.0.1:8080"),
		DatabasePath:     getString("RETAINCORE_DATABASE", "./data/retaincore.db"),
		EvaluateInterval: getDuration("RETAINCORE_EVALUATE_INTERVAL", 30*time.Second),
		ExecuteInterval:  getDuration("RETAINCORE_EXECUTE_INTERVAL", 5*time.Second),
		MaxAttempts:      getInt("RETAINCORE_MAX_ATTEMPTS", 5),
		Workers:          getInt("RETAINCORE_WORKERS", 4),
		PurgeTimeout:     getDuration("RETAINCORE_PURGE_TIMEOUT", 10*time.Second),
		LogLevel:         getString("RETAINCORE_LOG_LEVEL", "info"),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate 校验配置的边界值，任何非法值都会阻止进程启动。
func (c Config) Validate() error {
	if strings.TrimSpace(c.Address) == "" {
		return fmt.Errorf("监听地址不能为空")
	}
	if strings.TrimSpace(c.DatabasePath) == "" {
		return fmt.Errorf("数据库路径不能为空")
	}
	if c.EvaluateInterval <= 0 {
		return fmt.Errorf("评估周期必须大于 0")
	}
	if c.ExecuteInterval <= 0 {
		return fmt.Errorf("执行周期必须大于 0")
	}
	if c.MaxAttempts < 1 {
		return fmt.Errorf("最大尝试次数必须为正整数")
	}
	if c.Workers < 1 {
		return fmt.Errorf("执行器并发数必须为正整数")
	}
	if c.PurgeTimeout <= 0 {
		return fmt.Errorf("清除超时必须大于 0")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("日志级别必须是 debug/info/warn/error 之一")
	}
	return nil
}

func getString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func getInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}
