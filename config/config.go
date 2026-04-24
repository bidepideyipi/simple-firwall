package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 结构体定义系统配置
type Config struct {
	Redis struct {
		Addr     string `yaml:"addr"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`
	Server struct {
		Port string `yaml:"port"`
	} `yaml:"server"`
	Whitelist    []string `yaml:"whitelist"`
	CuckooFilter struct {
		Capacity   uint    `yaml:"capacity"`
		FPRate     float64 `yaml:"fp_rate"`
		BucketSize int     `yaml:"bucket_size"`
	} `yaml:"cuckoo_filter"`
	TTL struct {
		Enabled         bool `yaml:"enabled"`
		Duration        int  `yaml:"duration"`         // TTL duration in seconds
		CleanupInterval int  `yaml:"cleanup_interval"` // Cleanup interval in seconds
	} `yaml:"ttl"`
}

// Load 加载配置信息
func Load() (*Config, error) {
	// 读取 firewall.yml 文件
	data, err := os.ReadFile("firewall.yml")
	if err != nil {
		// 如果文件不存在，返回默认配置
		return getDefaultConfig(), nil
	}

	// 解析 YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// 使用默认值填充缺失的配置
	return fillDefaultConfig(&config), nil
}

// SaveWhitelist 保存白名单到 firewall.yml 文件
func SaveWhitelist(whitelist []string) error {
	// 加载现有配置
	config, err := Load()
	if err != nil {
		return err
	}

	// 更新白名单
	config.Whitelist = whitelist

	// 序列化 YAML
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}

	// 写回文件
	return os.WriteFile("firewall.yml", data, 0644)
}

// getDefaultConfig 获取默认配置
func getDefaultConfig() *Config {
	config := &Config{}
	config.Redis.Addr = "localhost:6379"
	config.Redis.Password = ""
	config.Redis.DB = 0
	config.Server.Port = "8080"
	config.Whitelist = []string{"127.0.0.1", "192.168.1.1"}
	config.CuckooFilter.Capacity = 100000
	config.CuckooFilter.FPRate = 0.01
	config.CuckooFilter.BucketSize = 4
	config.TTL.Enabled = true
	config.TTL.Duration = 3600       // 1 hour
	config.TTL.CleanupInterval = 600 // 10 minutes
	return config
}

// fillDefaultConfig 填充默认配置
func fillDefaultConfig(config *Config) *Config {
	if config.Redis.Addr == "" {
		config.Redis.Addr = "localhost:6379"
	}
	if config.Redis.DB < 0 {
		config.Redis.DB = 0
	}
	if config.Server.Port == "" {
		config.Server.Port = "8080"
	}
	if config.CuckooFilter.Capacity == 0 {
		config.CuckooFilter.Capacity = 100000
	}
	if config.CuckooFilter.FPRate == 0 {
		config.CuckooFilter.FPRate = 0.01
	}
	if config.CuckooFilter.BucketSize == 0 {
		config.CuckooFilter.BucketSize = 4
	}
	return config
}
