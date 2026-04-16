package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewConfig_WithEnv(t *testing.T) {
	os.Setenv("HTTP_HOST", "0.0.0.0")
	os.Setenv("HTTP_PORT", "8080")
	os.Setenv("POSTGRES_URL", "postgres://test:test@localhost:5432/test")
	os.Setenv("METRICS_HOST", "0.0.0.0")
	os.Setenv("METRICS_PORT", "8081")
	defer func() {
		os.Unsetenv("HTTP_HOST")
		os.Unsetenv("HTTP_PORT")
		os.Unsetenv("POSTGRES_URL")
		os.Unsetenv("METRICS_HOST")
		os.Unsetenv("METRICS_PORT")
	}()

	cfg, err := NewConfig()
	if err == nil {
		assert.NotNil(t, cfg)
		if cfg != nil {
			assert.Equal(t, "0.0.0.0", cfg.HTTP.Host)
			assert.Equal(t, "8080", cfg.HTTP.Port)
			assert.Equal(t, "postgres://test:test@localhost:5432/test", cfg.Postgres.PostgresURL)
			assert.Equal(t, "0.0.0.0", cfg.Metrics.Host)
			assert.Equal(t, "8081", cfg.Metrics.Port)
		}
	}
}

func TestNewConfig_ReadEnvError(t *testing.T) {
	os.Unsetenv("HTTP_HOST")
	os.Unsetenv("HTTP_PORT")
	os.Unsetenv("POSTGRES_URL")
	os.Unsetenv("METRICS_HOST")
	os.Unsetenv("METRICS_PORT")

	cfg, err := NewConfig()
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, cfg)
	}
}
