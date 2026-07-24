package logging

import (
	"errors"
	"io"
	"log/slog"
	"strings"
)

const redactedValue = "[REDACTED]"

// NewJSON creates a structured operational logger at the configured level.
func NewJSON(output io.Writer, level string, service string) (*slog.Logger, error) {
	if output == nil {
		return nil, errors.New("log output is required")
	}
	if strings.TrimSpace(service) == "" {
		return nil, errors.New("log service name is required")
	}

	slogLevel, err := parseLevel(level)
	if err != nil {
		return nil, err
	}
	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: slogLevel,
		ReplaceAttr: func(_ []string, attribute slog.Attr) slog.Attr {
			if attribute.Key == slog.TimeKey {
				return slog.Time(slog.TimeKey, attribute.Value.Time().UTC())
			}
			if sensitiveLogField(attribute.Key) {
				return slog.String(attribute.Key, redactedValue)
			}
			return attribute
		},
	})
	return slog.New(handler).With("service", service), nil
}

func parseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, errors.New("log level must be debug, info, warn, or error")
	}
}

func sensitiveLogField(field string) bool {
	normalized := strings.ToLower(strings.TrimSpace(field))
	normalized = strings.NewReplacer("-", "_", ".", "_", " ", "_").Replace(normalized)
	for _, part := range strings.Split(normalized, "_") {
		switch part {
		case "answer", "answers", "authorization", "bearer", "binary", "cookie",
			"csrf", "cv", "email", "password", "resume", "secret", "token":
			return true
		}
	}
	return normalized == "ai_context" || normalized == "search_query"
}
