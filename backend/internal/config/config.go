// Package config 使用 Viper 加载配置，支持配置文件 + 环境变量覆盖。
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Server struct {
		Addr        string `mapstructure:"addr"`
		Mode        string `mapstructure:"mode"`
		CorsOrigins string `mapstructure:"cors_origins"`
	}
	Database struct {
		Driver string `mapstructure:"driver"`
		DSN    string `mapstructure:"dsn"`
	}
	Redis struct {
		Enabled  bool   `mapstructure:"enabled"`
		Addr     string `mapstructure:"addr"`
		Password string `mapstructure:"password"`
		DB       int    `mapstructure:"db"`
	}
	JWT struct {
		Secret     string        `mapstructure:"secret"`
		AccessTTL  time.Duration `mapstructure:"access_ttl"`
		RefreshTTL time.Duration `mapstructure:"refresh_ttl"`
		Issuer     string        `mapstructure:"issuer"`
	}
	Security struct {
		AESKey string `mapstructure:"aes_key"`
	}
	Workspace struct {
		Root string `mapstructure:"root"`
	}
	Log struct {
		Level string `mapstructure:"level"`
	}
}

// Load 加载配置：优先使用 path 指定的文件，其次 ./configs/config.yaml
func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	if path != "" {
		v.SetConfigFile(path)
	} else {
		v.SetConfigFile("configs/config.yaml")
	}

	v.SetDefault("server.addr", ":8080")
	v.SetDefault("server.mode", "debug")
	v.SetDefault("server.cors_origins", "http://localhost:5173")
	v.SetDefault("database.driver", "postgres")
	v.SetDefault("database.dsn", "host=localhost user=postgres password=postgres dbname=devops port=5432 sslmode=disable TimeZone=Asia/Shanghai")
	v.SetDefault("redis.enabled", false)
	v.SetDefault("redis.addr", "localhost:6379")
	v.SetDefault("jwt.secret", "devops-sphere-secret-change-me")
	v.SetDefault("jwt.access_ttl", "2h")
	v.SetDefault("jwt.refresh_ttl", "168h")
	v.SetDefault("jwt.issuer", "devops-sphere")
	v.SetDefault("security.aes_key", "devops-sphere-aes-key-32bytes!!")
	v.SetDefault("workspace.root", "./workspace")
	v.SetDefault("log.level", "info")

	// 环境变量覆盖：DEVOPS_DATABASE_DRIVER=sqlite
	v.SetEnvPrefix("DEVOPS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !isNotFound(err, &notFound) {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}
	return cfg, nil
}

func isNotFound(err error, target *viper.ConfigFileNotFoundError) bool {
	if e, ok := err.(viper.ConfigFileNotFoundError); ok {
		*target = e
		return true
	}
	return false
}
