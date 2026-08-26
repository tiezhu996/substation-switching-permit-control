package config

import "testing"

func validConfig() *Config {
	return &Config{
		AppEnv:             "development",
		RedisAddr:          "localhost:6379",
		JWTSecret:          "local-development-secret-change-me",
		JWTExpireHours:     12,
		RateLimitPerMinute: 120,
		LoginAttemptLimit:  10,
		LoginWindowSeconds: 300,
		UploadMaxMB:        10,
		CORSOrigins:        []string{"http://localhost:18503"},
	}
}

func TestProductionRejectsDefaultJWTSecret(t *testing.T) {
	cfg := validConfig()
	cfg.AppEnv = "production"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected production default JWT secret to be rejected")
	}
	cfg.JWTSecret = "c4a64f73b3bd4d4e86803bea2aa7807e"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected strong production configuration, got %v", err)
	}
}

func TestProductionRejectsWildcardCORS(t *testing.T) {
	cfg := validConfig()
	cfg.AppEnv = "production"
	cfg.JWTSecret = "c4a64f73b3bd4d4e86803bea2aa7807e"
	cfg.CORSOrigins = []string{"*"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected wildcard production CORS origin to be rejected")
	}
}
