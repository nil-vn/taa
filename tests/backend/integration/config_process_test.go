package integration_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	processValidHashKey  = "synthetic-production-hash-key-with-at-least-32-characters"
	processValidBlockKey = "abcdef0123456789abcdef0123456789"
)

// SEC-CONFIG-001
func TestSEC_CONFIG_001_ProductionEntrypointsRejectPublicAndMissingCookieKeysWithoutLeakingValues(t *testing.T) {
	repositoryRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	developmentHashKey, developmentBlockKey := readDevelopmentCookieKeys(t, repositoryRoot)
	binaryDirectory := t.TempDir()
	entrypoints := []struct {
		name string
		path string
		args []string
	}{
		{name: "api", path: "./cmd/api"},
		{name: "worker", path: "./cmd/worker"},
		{name: "admin", path: "./cmd/admin", args: []string{"migrate", "status"}},
	}
	for i := range entrypoints {
		entrypoint := &entrypoints[i]
		entrypoint.path = buildEntrypoint(t, repositoryRoot, binaryDirectory, entrypoint.name, entrypoint.path)
	}

	scenarios := []struct {
		name     string
		hashKey  string
		blockKey string
		fields   []string
	}{
		{
			name:     "public development hash key",
			hashKey:  developmentHashKey,
			blockKey: processValidBlockKey,
			fields:   []string{"APP_COOKIE_HASH_KEY"},
		},
		{
			name:     "public development block key",
			hashKey:  processValidHashKey,
			blockKey: developmentBlockKey,
			fields:   []string{"APP_COOKIE_BLOCK_KEY"},
		},
		{
			name:     "missing cookie keys",
			hashKey:  "",
			blockKey: "",
			fields:   []string{"APP_COOKIE_HASH_KEY", "APP_COOKIE_BLOCK_KEY"},
		},
	}

	for _, entrypoint := range entrypoints {
		for _, scenario := range scenarios {
			t.Run(entrypoint.name+"/"+scenario.name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()

				command := exec.CommandContext(ctx, entrypoint.path, entrypoint.args...)
				command.Env = productionProcessEnvironment(scenario.hashKey, scenario.blockKey)
				var output bytes.Buffer
				command.Stdout = &output
				command.Stderr = &output

				err := command.Run()
				if ctx.Err() != nil {
					t.Fatalf("entrypoint did not fail fast: %v", ctx.Err())
				}
				if err == nil {
					t.Fatalf("entrypoint exit = 0, want non-zero; output=%s", output.String())
				}
				var exitError *exec.ExitError
				if !errors.As(err, &exitError) || exitError.ExitCode() == 0 {
					t.Fatalf("entrypoint error = %v, want non-zero process exit", err)
				}
				for _, field := range scenario.fields {
					if !strings.Contains(output.String(), field) {
						t.Errorf("entrypoint output missing field %s: %s", field, output.String())
					}
				}
				for _, secret := range []string{scenario.hashKey, scenario.blockKey} {
					if secret != "" && strings.Contains(output.String(), secret) {
						t.Fatalf("entrypoint output leaked cookie key: %s", output.String())
					}
				}
			})
		}
	}
}

func readDevelopmentCookieKeys(t *testing.T, repositoryRoot string) (string, string) {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(repositoryRoot, ".env.example"))
	if err != nil {
		t.Fatalf("read .env.example: %v", err)
	}
	values := make(map[string]string)
	for _, line := range strings.Split(string(contents), "\n") {
		name, value, found := strings.Cut(line, "=")
		if found {
			values[name] = value
		}
	}
	hashKey := values["APP_COOKIE_HASH_KEY"]
	blockKey := values["APP_COOKIE_BLOCK_KEY"]
	if hashKey == "" || blockKey == "" {
		t.Fatal(".env.example must distribute both local cookie placeholders")
	}
	return hashKey, blockKey
}

func buildEntrypoint(
	t *testing.T,
	repositoryRoot string,
	binaryDirectory string,
	name string,
	packagePath string,
) string {
	t.Helper()
	binaryPath := filepath.Join(binaryDirectory, name)
	command := exec.Command("go", "build", "-buildvcs=false", "-o", binaryPath, packagePath)
	command.Dir = repositoryRoot
	command.Env = os.Environ()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build %s entrypoint: %v\n%s", name, err, output)
	}
	return binaryPath
}

func productionProcessEnvironment(hashKey, blockKey string) []string {
	environment := []string{
		"APP_MODE=production",
		"APP_HTTP_ADDR=127.0.0.1:18080",
		"APP_CORS_ALLOWED_ORIGINS=https://app.example.invalid",
		"APP_DB_PATH=/tmp/recruitment-automation-config-process.db",
		"APP_STORAGE_DRIVER=filesystem",
		"APP_STORAGE_PATH=/tmp/recruitment-automation-config-process-files",
		"APP_SMTP_ENABLED=false",
		"APP_SMTP_TLS=true",
		"APP_AI_ENABLED=false",
		"APP_LOG_LEVEL=info",
		"APP_METRICS_ENABLED=false",
	}
	if hashKey != "" {
		environment = append(environment, "APP_COOKIE_HASH_KEY="+hashKey)
	}
	if blockKey != "" {
		environment = append(environment, "APP_COOKIE_BLOCK_KEY="+blockKey)
	}
	return environment
}
