package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 集中解析全部环境变量配置。
type Config struct {
	AppEnv             string
	ServerPort         string
	DBHost             string
	DBPort             string
	DBName             string
	DBUser             string
	DBPassword         string
	RedisAddr          string
	JWTSecret          string
	JWTExpireHours     int
	RateLimitPerMinute int
	LoginAttemptLimit  int
	LoginWindowSeconds int
	UploadDir          string
	UploadMaxMB        int64
	CORSOrigins        []string
	TrustedProxies     []string
}

// Load 从环境变量加载配置。
func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		DBHost:             getEnv("DB_HOST", "127.0.0.1"),
		DBPort:             getEnv("DB_PORT", "3306"),
		DBName:             getEnv("DB_NAME", "gridpermit_db"),
		DBUser:             getEnv("DB_USER", "gridpermit_user"),
		DBPassword:         getEnv("DB_PASSWORD", "gridpermit_pwd"),
		RedisAddr:          getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		JWTSecret:          getEnv("JWT_SECRET", "local-development-secret-change-me"),
		JWTExpireHours:     getEnvInt("JWT_EXPIRE_HOURS", 72),
		RateLimitPerMinute: getEnvInt("RATE_LIMIT_PER_MINUTE", 120),
		LoginAttemptLimit:  getEnvInt("LOGIN_ATTEMPT_LIMIT", 10),
		LoginWindowSeconds: getEnvInt("LOGIN_WINDOW_SECONDS", 300),
		UploadDir:          getEnv("UPLOAD_DIR", "./uploads"),
		UploadMaxMB:        int64(getEnvInt("UPLOAD_MAX_MB", 10)),
		CORSOrigins:        parseCSV(getEnv("APP_CORS_ORIGINS", "http://localhost:18503")),
		TrustedProxies:     parseCSV(getEnv("TRUSTED_PROXIES", "")),
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate rejects unsafe production defaults and invalid runtime limits.
func (c *Config) Validate() error {
	if len(c.JWTSecret) < 24 {
		return fmt.Errorf("JWT_SECRET must contain at least 24 characters")
	}
	if c.JWTExpireHours < 1 || c.RateLimitPerMinute < 1 || c.LoginAttemptLimit < 1 || c.LoginWindowSeconds < 1 {
		return fmt.Errorf("JWT and rate-limit values must be positive")
	}
	if c.UploadMaxMB < 1 || strings.TrimSpace(c.RedisAddr) == "" {
		return fmt.Errorf("UPLOAD_MAX_MB and REDIS_ADDR must be configured")
	}
	for _, proxy := range c.TrustedProxies {
		if net.ParseIP(proxy) == nil {
			if _, _, err := net.ParseCIDR(proxy); err != nil {
				return fmt.Errorf("invalid TRUSTED_PROXIES entry %q", proxy)
			}
		}
	}
	if strings.EqualFold(c.AppEnv, "production") {
		lowerSecret := strings.ToLower(c.JWTSecret)
		if len(c.JWTSecret) < 32 || strings.Contains(lowerSecret, "change_me") ||
			strings.Contains(lowerSecret, "change-me") || strings.Contains(lowerSecret, "replace-with") ||
			strings.Contains(lowerSecret, "development-secret") {
			return fmt.Errorf("JWT_SECRET must contain at least 32 non-default characters in production")
		}
		for _, origin := range c.CORSOrigins {
			if origin == "*" {
				return fmt.Errorf("APP_CORS_ORIGINS cannot contain wildcard in production")
			}
		}
	}
	return nil
}

// DBDSN 返回 GORM MySQL DSN。
func (c *Config) DBDSN() string {
	return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName +
		"?charset=utf8mb4&parseTime=True&loc=Local"
}

// JWTExpireDuration 返回 JWT 过期时长。
func (c *Config) JWTExpireDuration() time.Duration {
	return time.Duration(c.JWTExpireHours) * time.Hour
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func parseCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}
