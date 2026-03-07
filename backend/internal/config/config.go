package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Cache    CacheConfig
	JWT      JWTConfig
	LLM      LLMConfig
}

type ServerConfig struct {
	Host string
	Port string
}

func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%s", s.Host, s.Port)
}

type DatabaseConfig struct {
	Type     string // sqlite or mysql
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	Path     string // SQLite数据库文件路径
}

func (d DatabaseConfig) DSN() string {
	if d.Type == "sqlite" {
		return d.Path
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.DBName)
}

type CacheConfig struct {
	Type     string // memory or redis
	Host     string
	Port     string
	Password string
	DB       int
}

func (c CacheConfig) Address() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

type LLMConfig struct {
	DefaultProvider string
	OpenAIKey       string
	ClaudeKey       string
}

func Load() (*Config, error) {
	// 加载.env文件
	_ = godotenv.Load()

	cfg := &Config{
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Type:     getEnv("DB_TYPE", "sqlite"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "sponge_ai"),
			Path:     getEnv("DB_PATH", "./data/sponge.db"),
		},
		Cache: CacheConfig{
			Type:     getEnv("CACHE_TYPE", "memory"),
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       0,
		},
		JWT: JWTConfig{
			Secret:      getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			ExpireHours: 24,
		},
		LLM: LLMConfig{
			DefaultProvider: getEnv("DEFAULT_LLM_PROVIDER", "openai"),
			OpenAIKey:       getEnv("OPENAI_API_KEY", ""),
			ClaudeKey:       getEnv("CLAUDE_API_KEY", ""),
		},
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
