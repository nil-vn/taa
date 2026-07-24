// Package config owns typed application configuration loading and validation.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultHTTPAddress     = ":8080"
	defaultDatabasePath    = "./data/app.db"
	defaultStoragePath     = "./data/files"
	defaultSMTPPort        = 587
	defaultBodyLimit       = int64(1 << 20)
	defaultUploadLimit     = int64(10 << 20)
	defaultRequestTimeout  = 15 * time.Second
	defaultShutdownTimeout = 10 * time.Second
	maxBodyLimit           = int64(100 << 20)
	maxUploadLimit         = int64(500 << 20)

	// These values are public local-development placeholders distributed in
	// .env.example and docker-compose.yml. They are never valid production
	// secrets, even though they satisfy the cookie key length requirements.
	localDevelopmentCookieHashKey  = "local-development-only-cookie-hash-key-change-before-production"
	localDevelopmentCookieBlockKey = "local-development-block-key-32!!"
)

// Mode controls environment-specific safety validation.
type Mode string

const (
	ModeDevelopment Mode = "development"
	ModeTest        Mode = "test"
	ModeProduction  Mode = "production"
)

// StorageDriver selects the configured object storage adapter.
type StorageDriver string

const (
	StorageFilesystem StorageDriver = "filesystem"
	StorageS3         StorageDriver = "s3"
)

// LogLevel selects the minimum structured log level.
type LogLevel string

const (
	LogDebug LogLevel = "debug"
	LogInfo  LogLevel = "info"
	LogWarn  LogLevel = "warn"
	LogError LogLevel = "error"
)

// Config is the validated process configuration shared by application
// entrypoints. Secret values must never be logged or serialized.
type Config struct {
	Mode          Mode
	HTTP          HTTPConfig
	Database      DatabaseConfig
	Cookies       CookieConfig
	Storage       StorageConfig
	SMTP          SMTPConfig
	AI            AIConfig
	Limits        LimitsConfig
	Observability ObservabilityConfig
}

type HTTPConfig struct {
	Address        string
	AllowedOrigins []string
}

type DatabaseConfig struct {
	Path string
}

type CookieConfig struct {
	HashKey  string
	BlockKey string
}

type StorageConfig struct {
	Driver StorageDriver
	Path   string
	S3     S3Config
}

type S3Config struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
}

type SMTPConfig struct {
	Enabled  bool
	Host     string
	Port     int
	Username string
	Password string
	TLS      bool
}

type AIConfig struct {
	Enabled bool
	BaseURL string
	APIKey  string
}

type LimitsConfig struct {
	BodyBytes       int64
	UploadBytes     int64
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
}

type ObservabilityConfig struct {
	LogLevel       LogLevel
	MetricsEnabled bool
}

// ValidationError identifies invalid environment fields without including
// their values, so errors remain safe to write to operational logs.
type ValidationError struct {
	Fields []FieldError
}

type FieldError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if len(e.Fields) == 0 {
		return "configuration is invalid"
	}

	parts := make([]string, 0, len(e.Fields))
	for _, field := range e.Fields {
		parts = append(parts, field.Field+": "+field.Message)
	}
	return "configuration is invalid: " + strings.Join(parts, "; ")
}

// Load reads process environment variables, applies safe local defaults and
// validates the full configuration before returning it.
func Load() (Config, error) {
	cfg := Config{
		Mode: Mode(value("APP_MODE", string(ModeDevelopment))),
		HTTP: HTTPConfig{
			Address:        value("APP_HTTP_ADDR", defaultHTTPAddress),
			AllowedOrigins: commaSeparated("APP_CORS_ALLOWED_ORIGINS"),
		},
		Database: DatabaseConfig{
			Path: value("APP_DB_PATH", defaultDatabasePath),
		},
		Cookies: CookieConfig{
			HashKey:  value("APP_COOKIE_HASH_KEY", ""),
			BlockKey: value("APP_COOKIE_BLOCK_KEY", ""),
		},
		Storage: StorageConfig{
			Driver: StorageDriver(value("APP_STORAGE_DRIVER", string(StorageFilesystem))),
			Path:   value("APP_STORAGE_PATH", defaultStoragePath),
			S3: S3Config{
				Endpoint:  value("APP_STORAGE_S3_ENDPOINT", ""),
				Bucket:    value("APP_STORAGE_S3_BUCKET", ""),
				Region:    value("APP_STORAGE_S3_REGION", ""),
				AccessKey: value("APP_STORAGE_S3_ACCESS_KEY", ""),
				SecretKey: value("APP_STORAGE_S3_SECRET_KEY", ""),
			},
		},
		SMTP: SMTPConfig{
			Enabled:  boolean("APP_SMTP_ENABLED", false),
			Host:     value("APP_SMTP_HOST", ""),
			Port:     integer("APP_SMTP_PORT", defaultSMTPPort),
			Username: value("APP_SMTP_USERNAME", ""),
			Password: value("APP_SMTP_PASSWORD", ""),
			TLS:      boolean("APP_SMTP_TLS", true),
		},
		AI: AIConfig{
			Enabled: boolean("APP_AI_ENABLED", false),
			BaseURL: value("APP_AI_BASE_URL", ""),
			APIKey:  value("APP_AI_API_KEY", ""),
		},
		Limits: LimitsConfig{
			BodyBytes:       integer64("APP_BODY_LIMIT_BYTES", defaultBodyLimit),
			UploadBytes:     integer64("APP_UPLOAD_LIMIT_BYTES", defaultUploadLimit),
			RequestTimeout:  duration("APP_REQUEST_TIMEOUT", defaultRequestTimeout),
			ShutdownTimeout: duration("APP_SHUTDOWN_TIMEOUT", defaultShutdownTimeout),
		},
		Observability: ObservabilityConfig{
			LogLevel:       LogLevel(value("APP_LOG_LEVEL", string(LogInfo))),
			MetricsEnabled: boolean("APP_METRICS_ENABLED", true),
		},
	}

	fields := environmentSyntaxErrors()
	if err := cfg.Validate(); err != nil {
		if validation, ok := err.(*ValidationError); ok {
			fields = append(fields, validation.Fields...)
		} else {
			return Config{}, err
		}
	}
	if len(fields) > 0 {
		return Config{}, &ValidationError{Fields: fields}
	}
	return cfg, nil
}

// Validate enforces provider dependencies and production safety invariants.
func (c Config) Validate() error {
	var fields []FieldError
	add := func(field, message string) {
		fields = append(fields, FieldError{Field: field, Message: message})
	}

	if !oneOf(c.Mode, ModeDevelopment, ModeTest, ModeProduction) {
		add("APP_MODE", "must be development, test, or production")
	}
	validateAddress(c.HTTP.Address, add)
	validateAllowedOrigins(c.HTTP.AllowedOrigins, c.Mode, add)

	if strings.TrimSpace(c.Database.Path) == "" {
		add("APP_DB_PATH", "is required")
	} else if c.Mode == ModeProduction {
		if isMemoryDatabase(c.Database.Path) {
			add("APP_DB_PATH", "must use persistent storage in production")
		} else if !filepath.IsAbs(c.Database.Path) {
			add("APP_DB_PATH", "must be an absolute path in production")
		}
	}

	if len(c.Cookies.HashKey) < 32 {
		add("APP_COOKIE_HASH_KEY", "must contain at least 32 characters")
	}
	if !oneOf(len(c.Cookies.BlockKey), 16, 24, 32) {
		add("APP_COOKIE_BLOCK_KEY", "must contain exactly 16, 24, or 32 characters")
	}
	if c.Mode == ModeProduction {
		if isLocalOnlyKey(c.Cookies.HashKey) {
			add("APP_COOKIE_HASH_KEY", "must not use the local development key in production")
		}
		if isLocalOnlyKey(c.Cookies.BlockKey) {
			add("APP_COOKIE_BLOCK_KEY", "must not use the local development key in production")
		}
	}

	switch c.Storage.Driver {
	case StorageFilesystem:
		if strings.TrimSpace(c.Storage.Path) == "" {
			add("APP_STORAGE_PATH", "is required for filesystem storage")
		} else if c.Mode == ModeProduction && !filepath.IsAbs(c.Storage.Path) {
			add("APP_STORAGE_PATH", "must be an absolute path in production")
		}
	case StorageS3:
		required(add, "APP_STORAGE_S3_ENDPOINT", c.Storage.S3.Endpoint)
		required(add, "APP_STORAGE_S3_BUCKET", c.Storage.S3.Bucket)
		required(add, "APP_STORAGE_S3_ACCESS_KEY", c.Storage.S3.AccessKey)
		required(add, "APP_STORAGE_S3_SECRET_KEY", c.Storage.S3.SecretKey)
		validateProviderURL(add, "APP_STORAGE_S3_ENDPOINT", c.Storage.S3.Endpoint, c.Mode)
	default:
		add("APP_STORAGE_DRIVER", "must be filesystem or s3")
	}

	if c.SMTP.Port < 1 || c.SMTP.Port > 65535 {
		add("APP_SMTP_PORT", "must be between 1 and 65535")
	}
	if c.SMTP.Enabled {
		required(add, "APP_SMTP_HOST", c.SMTP.Host)
		if (c.SMTP.Username == "") != (c.SMTP.Password == "") {
			add("APP_SMTP_USERNAME", "username and password must be provided together")
			add("APP_SMTP_PASSWORD", "username and password must be provided together")
		}
		if c.Mode == ModeProduction && !c.SMTP.TLS {
			add("APP_SMTP_TLS", "must be enabled in production")
		}
	}

	if c.AI.Enabled {
		required(add, "APP_AI_BASE_URL", c.AI.BaseURL)
		required(add, "APP_AI_API_KEY", c.AI.APIKey)
		validateProviderURL(add, "APP_AI_BASE_URL", c.AI.BaseURL, c.Mode)
	}

	if c.Limits.BodyBytes < 1024 || c.Limits.BodyBytes > maxBodyLimit {
		add("APP_BODY_LIMIT_BYTES", fmt.Sprintf("must be between 1024 and %d", maxBodyLimit))
	}
	if c.Limits.UploadBytes < 1024 || c.Limits.UploadBytes < c.Limits.BodyBytes || c.Limits.UploadBytes > maxUploadLimit {
		add("APP_UPLOAD_LIMIT_BYTES", fmt.Sprintf("must be at least the body limit and at most %d", maxUploadLimit))
	}
	if c.Limits.RequestTimeout <= 0 || c.Limits.RequestTimeout > 5*time.Minute {
		add("APP_REQUEST_TIMEOUT", "must be greater than zero and at most 5m")
	}
	if c.Limits.ShutdownTimeout <= 0 || c.Limits.ShutdownTimeout > 2*time.Minute {
		add("APP_SHUTDOWN_TIMEOUT", "must be greater than zero and at most 2m")
	}
	if !oneOf(c.Observability.LogLevel, LogDebug, LogInfo, LogWarn, LogError) {
		add("APP_LOG_LEVEL", "must be debug, info, warn, or error")
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func value(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return value
}

func boolean(name string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false
	}
	return value
}

func integer(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

func integer64(name string, fallback int64) int64 {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0
	}
	return value
}

func duration(name string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0
	}
	return value
}

func commaSeparated(name string) []string {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return nil
	}

	values := strings.Split(raw, ",")
	result := make([]string, 0, len(values))
	for _, item := range values {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func environmentSyntaxErrors() []FieldError {
	var fields []FieldError
	add := func(field, message string) {
		fields = append(fields, FieldError{Field: field, Message: message})
	}

	for _, name := range []string{
		"APP_SMTP_ENABLED",
		"APP_SMTP_TLS",
		"APP_AI_ENABLED",
		"APP_METRICS_ENABLED",
	} {
		raw := strings.TrimSpace(os.Getenv(name))
		if raw == "" {
			continue
		}
		if _, err := strconv.ParseBool(raw); err != nil {
			add(name, "must be true or false")
		}
	}

	for _, name := range []string{"APP_SMTP_PORT"} {
		raw := strings.TrimSpace(os.Getenv(name))
		if raw == "" {
			continue
		}
		if _, err := strconv.Atoi(raw); err != nil {
			add(name, "must be an integer")
		}
	}

	for _, name := range []string{"APP_BODY_LIMIT_BYTES", "APP_UPLOAD_LIMIT_BYTES"} {
		raw := strings.TrimSpace(os.Getenv(name))
		if raw == "" {
			continue
		}
		if _, err := strconv.ParseInt(raw, 10, 64); err != nil {
			add(name, "must be an integer")
		}
	}

	for _, name := range []string{"APP_REQUEST_TIMEOUT", "APP_SHUTDOWN_TIMEOUT"} {
		raw := strings.TrimSpace(os.Getenv(name))
		if raw == "" {
			continue
		}
		if _, err := time.ParseDuration(raw); err != nil {
			add(name, "must be a duration such as 15s or 2m")
		}
	}

	return fields
}

func validateAddress(address string, add func(string, string)) {
	_, portText, err := net.SplitHostPort(address)
	if err != nil {
		add("APP_HTTP_ADDR", "must be a host:port address")
		return
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		add("APP_HTTP_ADDR", "port must be between 1 and 65535")
	}
}

func validateAllowedOrigins(origins []string, mode Mode, add func(string, string)) {
	seen := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		parsed, err := url.ParseRequestURI(origin)
		if err != nil ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.Host == "" ||
			parsed.User != nil ||
			parsed.Path != "" ||
			parsed.RawQuery != "" ||
			parsed.Fragment != "" {
			add("APP_CORS_ALLOWED_ORIGINS", "must contain only absolute HTTP or HTTPS origins")
			continue
		}
		if mode == ModeProduction && parsed.Scheme != "https" {
			add("APP_CORS_ALLOWED_ORIGINS", "must use HTTPS origins in production")
		}
		if _, exists := seen[origin]; exists {
			add("APP_CORS_ALLOWED_ORIGINS", "must not contain duplicate origins")
		}
		seen[origin] = struct{}{}
	}
}

func validateProviderURL(add func(string, string), field, raw string, mode Mode) {
	if strings.TrimSpace(raw) == "" {
		return
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		add(field, "must be an absolute HTTP or HTTPS URL")
		return
	}
	if mode == ModeProduction && parsed.Scheme != "https" {
		add(field, "must use HTTPS in production")
	}
}

func required(add func(string, string), field, value string) {
	if strings.TrimSpace(value) == "" {
		add(field, "is required")
	}
}

func isMemoryDatabase(path string) bool {
	lower := strings.ToLower(strings.TrimSpace(path))
	return lower == ":memory:" || strings.Contains(lower, "mode=memory")
}

func isLocalOnlyKey(value string) bool {
	lower := strings.ToLower(value)
	return value == "" ||
		value == localDevelopmentCookieHashKey ||
		value == localDevelopmentCookieBlockKey ||
		strings.Contains(lower, "local-development-only") ||
		strings.Contains(lower, "local-dev-")
}

func oneOf[T comparable](value T, allowed ...T) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}
