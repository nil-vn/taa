package unit_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"recruitment-automation/internal/platform/config"
)

const (
	validHashKey              = "synthetic-hash-key-with-at-least-32-characters"
	validBlockKey             = "0123456789abcdef0123456789abcdef"
	publicDevelopmentHashKey  = "local-development-only-cookie-hash-key-change-before-production"
	publicDevelopmentBlockKey = "local-development-block-key-32!!"
)

// NFR-CONFIG-001
func TestNFR_CONFIG_001_given_valid_environment_when_loading_then_returns_typed_configuration(t *testing.T) {
	setValidDevelopmentEnvironment(t)
	t.Setenv("APP_HTTP_ADDR", "127.0.0.1:9090")
	t.Setenv("APP_SMTP_ENABLED", "true")
	t.Setenv("APP_SMTP_HOST", "smtp.example.invalid")
	t.Setenv("APP_SMTP_USERNAME", "mailer")
	t.Setenv("APP_SMTP_PASSWORD", "synthetic-password")
	t.Setenv("APP_AI_ENABLED", "true")
	t.Setenv("APP_AI_BASE_URL", "http://ai.example.invalid/v1")
	t.Setenv("APP_AI_API_KEY", "synthetic-ai-key")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Mode != config.ModeDevelopment {
		t.Fatalf("Mode = %q, want %q", cfg.Mode, config.ModeDevelopment)
	}
	if cfg.HTTP.Address != "127.0.0.1:9090" {
		t.Fatalf("HTTP.Address = %q", cfg.HTTP.Address)
	}
	if cfg.Database.Path != "./data/app.db" {
		t.Fatalf("Database.Path = %q", cfg.Database.Path)
	}
	if len(cfg.HTTP.AllowedOrigins) != 1 || cfg.HTTP.AllowedOrigins[0] != "http://localhost:5173" {
		t.Fatalf("HTTP.AllowedOrigins = %v", cfg.HTTP.AllowedOrigins)
	}
	if cfg.Storage.Driver != config.StorageFilesystem {
		t.Fatalf("Storage.Driver = %q", cfg.Storage.Driver)
	}
	if !cfg.SMTP.Enabled || !cfg.SMTP.TLS || !cfg.AI.Enabled {
		t.Fatal("enabled provider configuration was not preserved")
	}
	if cfg.Limits.RequestTimeout != 15*time.Second || cfg.Limits.ShutdownTimeout != 10*time.Second {
		t.Fatalf("unexpected timeouts: %+v", cfg.Limits)
	}
	if cfg.Observability.LogLevel != config.LogDebug || !cfg.Observability.MetricsEnabled {
		t.Fatalf("unexpected observability configuration: %+v", cfg.Observability)
	}
}

// NFR-CONFIG-002
func TestNFR_CONFIG_002_given_invalid_core_values_when_loading_then_reports_every_invalid_field(t *testing.T) {
	setValidDevelopmentEnvironment(t)
	t.Setenv("APP_MODE", "staging")
	t.Setenv("APP_HTTP_ADDR", "localhost")
	t.Setenv("APP_CORS_ALLOWED_ORIGINS", "*,https://example.invalid/path")
	t.Setenv("APP_DB_PATH", "")
	t.Setenv("APP_COOKIE_HASH_KEY", "short")
	t.Setenv("APP_COOKIE_BLOCK_KEY", "wrong-length")
	t.Setenv("APP_STORAGE_DRIVER", "unknown")
	t.Setenv("APP_BODY_LIMIT_BYTES", "not-a-number")
	t.Setenv("APP_UPLOAD_LIMIT_BYTES", "1")
	t.Setenv("APP_REQUEST_TIMEOUT", "forever")
	t.Setenv("APP_SHUTDOWN_TIMEOUT", "-1s")
	t.Setenv("APP_LOG_LEVEL", "verbose")
	t.Setenv("APP_METRICS_ENABLED", "sometimes")

	_, err := config.Load()
	assertInvalidFields(t, err,
		"APP_MODE",
		"APP_HTTP_ADDR",
		"APP_CORS_ALLOWED_ORIGINS",
		"APP_COOKIE_HASH_KEY",
		"APP_COOKIE_BLOCK_KEY",
		"APP_STORAGE_DRIVER",
		"APP_BODY_LIMIT_BYTES",
		"APP_UPLOAD_LIMIT_BYTES",
		"APP_REQUEST_TIMEOUT",
		"APP_SHUTDOWN_TIMEOUT",
		"APP_LOG_LEVEL",
		"APP_METRICS_ENABLED",
	)
}

// NFR-CONFIG-003
func TestNFR_CONFIG_003_given_unsafe_production_values_when_loading_then_fails_fast(t *testing.T) {
	setValidDevelopmentEnvironment(t)
	t.Setenv("APP_MODE", "production")
	t.Setenv("APP_DB_PATH", ":memory:")
	t.Setenv("APP_STORAGE_PATH", "./data/files")
	t.Setenv("APP_COOKIE_HASH_KEY", publicDevelopmentHashKey)
	t.Setenv("APP_COOKIE_BLOCK_KEY", publicDevelopmentBlockKey)
	t.Setenv("APP_SMTP_ENABLED", "true")
	t.Setenv("APP_SMTP_HOST", "smtp.example.invalid")
	t.Setenv("APP_SMTP_TLS", "false")
	t.Setenv("APP_AI_ENABLED", "true")
	t.Setenv("APP_AI_BASE_URL", "http://ai.example.invalid/v1")
	t.Setenv("APP_AI_API_KEY", "synthetic-ai-key")

	_, err := config.Load()
	assertInvalidFields(t, err,
		"APP_DB_PATH",
		"APP_STORAGE_PATH",
		"APP_COOKIE_HASH_KEY",
		"APP_COOKIE_BLOCK_KEY",
		"APP_SMTP_TLS",
		"APP_AI_BASE_URL",
	)
}

// NFR-CONFIG-004
func TestNFR_CONFIG_004_given_enabled_provider_without_dependencies_when_loading_then_rejects_it(t *testing.T) {
	setValidDevelopmentEnvironment(t)
	t.Setenv("APP_STORAGE_DRIVER", "s3")
	t.Setenv("APP_STORAGE_PATH", "")
	t.Setenv("APP_SMTP_ENABLED", "true")
	t.Setenv("APP_SMTP_HOST", "")
	t.Setenv("APP_SMTP_USERNAME", "mailer")
	t.Setenv("APP_SMTP_PASSWORD", "")
	t.Setenv("APP_AI_ENABLED", "true")
	t.Setenv("APP_AI_BASE_URL", "not-a-url")
	t.Setenv("APP_AI_API_KEY", "")

	_, err := config.Load()
	assertInvalidFields(t, err,
		"APP_STORAGE_S3_ENDPOINT",
		"APP_STORAGE_S3_BUCKET",
		"APP_STORAGE_S3_ACCESS_KEY",
		"APP_STORAGE_S3_SECRET_KEY",
		"APP_SMTP_HOST",
		"APP_SMTP_USERNAME",
		"APP_SMTP_PASSWORD",
		"APP_AI_BASE_URL",
		"APP_AI_API_KEY",
	)
}

// NFR-CONFIG-005
func TestNFR_CONFIG_005_given_secret_values_when_validation_fails_then_error_is_redacted(t *testing.T) {
	setValidDevelopmentEnvironment(t)
	const (
		smtpSecret = "smtp-secret-that-must-not-appear"
		aiSecret   = "ai-secret-that-must-not-appear"
		s3Secret   = "s3-secret-that-must-not-appear"
	)
	t.Setenv("APP_STORAGE_DRIVER", "s3")
	t.Setenv("APP_STORAGE_S3_ENDPOINT", "invalid")
	t.Setenv("APP_STORAGE_S3_BUCKET", "test-bucket")
	t.Setenv("APP_STORAGE_S3_ACCESS_KEY", "synthetic-access")
	t.Setenv("APP_STORAGE_S3_SECRET_KEY", s3Secret)
	t.Setenv("APP_SMTP_ENABLED", "true")
	t.Setenv("APP_SMTP_HOST", "")
	t.Setenv("APP_SMTP_USERNAME", "mailer")
	t.Setenv("APP_SMTP_PASSWORD", smtpSecret)
	t.Setenv("APP_AI_ENABLED", "true")
	t.Setenv("APP_AI_BASE_URL", "invalid")
	t.Setenv("APP_AI_API_KEY", aiSecret)

	_, err := config.Load()
	if err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}
	for _, secret := range []string{smtpSecret, aiSecret, s3Secret, validHashKey, validBlockKey} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("validation error leaked secret %q: %v", secret, err)
		}
	}
}

// NFR-CONFIG-006
func TestNFR_CONFIG_006_given_valid_production_environment_when_loading_then_succeeds(t *testing.T) {
	setValidDevelopmentEnvironment(t)
	t.Setenv("APP_MODE", "production")
	t.Setenv("APP_DB_PATH", "/var/lib/recruitment-automation/app.db")
	t.Setenv("APP_CORS_ALLOWED_ORIGINS", "https://app.example.invalid")
	t.Setenv("APP_STORAGE_PATH", "/var/lib/recruitment-automation/files")
	t.Setenv("APP_COOKIE_HASH_KEY", "production-hash-key-synthetic-value-with-64-characters-000000000")
	t.Setenv("APP_COOKIE_BLOCK_KEY", "abcdef0123456789abcdef0123456789")
	t.Setenv("APP_LOG_LEVEL", "warn")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Mode != config.ModeProduction || cfg.Observability.LogLevel != config.LogWarn {
		t.Fatalf("Mode = %q, LogLevel = %q", cfg.Mode, cfg.Observability.LogLevel)
	}
}

// NFR-CONFIG-007
func TestNFR_CONFIG_007_given_public_or_missing_cookie_keys_in_production_when_loading_then_rejects_without_leaking_values(t *testing.T) {
	tests := []struct {
		name     string
		hashKey  string
		blockKey string
		fields   []string
	}{
		{
			name:     "public development hash key",
			hashKey:  publicDevelopmentHashKey,
			blockKey: validBlockKey,
			fields:   []string{"APP_COOKIE_HASH_KEY"},
		},
		{
			name:     "public development block key",
			hashKey:  validHashKey,
			blockKey: publicDevelopmentBlockKey,
			fields:   []string{"APP_COOKIE_BLOCK_KEY"},
		},
		{
			name:     "missing cookie keys",
			hashKey:  "",
			blockKey: "",
			fields:   []string{"APP_COOKIE_HASH_KEY", "APP_COOKIE_BLOCK_KEY"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidProductionEnvironment(t)
			t.Setenv("APP_COOKIE_HASH_KEY", tt.hashKey)
			t.Setenv("APP_COOKIE_BLOCK_KEY", tt.blockKey)

			_, err := config.Load()
			assertInvalidFields(t, err, tt.fields...)
			for _, secret := range []string{tt.hashKey, tt.blockKey} {
				if secret != "" && strings.Contains(err.Error(), secret) {
					t.Fatalf("validation error leaked cookie key: %v", err)
				}
			}
		})
	}
}

func setValidDevelopmentEnvironment(t *testing.T) {
	t.Helper()
	values := map[string]string{
		"APP_MODE":                  "development",
		"APP_HTTP_ADDR":             ":8080",
		"APP_CORS_ALLOWED_ORIGINS":  "http://localhost:5173",
		"APP_DB_PATH":               "./data/app.db",
		"APP_COOKIE_HASH_KEY":       validHashKey,
		"APP_COOKIE_BLOCK_KEY":      validBlockKey,
		"APP_STORAGE_DRIVER":        "filesystem",
		"APP_STORAGE_PATH":          "./data/files",
		"APP_STORAGE_S3_ENDPOINT":   "",
		"APP_STORAGE_S3_BUCKET":     "",
		"APP_STORAGE_S3_REGION":     "",
		"APP_STORAGE_S3_ACCESS_KEY": "",
		"APP_STORAGE_S3_SECRET_KEY": "",
		"APP_SMTP_ENABLED":          "false",
		"APP_SMTP_HOST":             "",
		"APP_SMTP_PORT":             "587",
		"APP_SMTP_USERNAME":         "",
		"APP_SMTP_PASSWORD":         "",
		"APP_SMTP_TLS":              "true",
		"APP_AI_ENABLED":            "false",
		"APP_AI_BASE_URL":           "",
		"APP_AI_API_KEY":            "",
		"APP_BODY_LIMIT_BYTES":      "1048576",
		"APP_UPLOAD_LIMIT_BYTES":    "10485760",
		"APP_REQUEST_TIMEOUT":       "15s",
		"APP_SHUTDOWN_TIMEOUT":      "10s",
		"APP_LOG_LEVEL":             "debug",
		"APP_METRICS_ENABLED":       "true",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func setValidProductionEnvironment(t *testing.T) {
	t.Helper()
	setValidDevelopmentEnvironment(t)
	t.Setenv("APP_MODE", "production")
	t.Setenv("APP_DB_PATH", "/var/lib/recruitment-automation/app.db")
	t.Setenv("APP_CORS_ALLOWED_ORIGINS", "https://app.example.invalid")
	t.Setenv("APP_STORAGE_PATH", "/var/lib/recruitment-automation/files")
	t.Setenv("APP_COOKIE_HASH_KEY", validHashKey)
	t.Setenv("APP_COOKIE_BLOCK_KEY", validBlockKey)
}

func assertInvalidFields(t *testing.T, err error, fields ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}

	var validation *config.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("Load() error type = %T, want *config.ValidationError", err)
	}

	actual := make(map[string]bool, len(validation.Fields))
	for _, field := range validation.Fields {
		actual[field.Field] = true
	}
	for _, field := range fields {
		if !actual[field] {
			t.Errorf("validation fields = %v, missing %s", actual, field)
		}
	}
}
