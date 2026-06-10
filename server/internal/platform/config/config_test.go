package config

import (
	"os"
	"testing"
	"time"

	"github.com/spf13/viper"
)

func TestNewConfig_Defaults(t *testing.T) {
	// Set env to dev so we use dev defaults
	t.Setenv("APP_ENV", "dev")
	// Ensure config file is found
	t.Setenv("DENTALOS_DATABASE_URL", "postgres://test:test@localhost:5432/dentalos?sslmode=disable")
	t.Setenv("DENTALOS_REDIS_URL", "redis://localhost:6379")
	t.Setenv("DENTALOS_AUTH_PRIVATE_KEY_PATH", "/tmp/test_private.pem")
	t.Setenv("DENTALOS_AUTH_PUBLIC_KEY_PATH", "/tmp/test_public.pem")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}

	if cfg.App.Name != "DentalOS" {
		t.Errorf("App.Name = %q, want %q", cfg.App.Name, "DentalOS")
	}

	if cfg.App.Port != 3000 {
		t.Errorf("App.Port = %d, want %d", cfg.App.Port, 3000)
	}

	if cfg.App.Env != "dev" {
		t.Errorf("App.Env = %q, want %q", cfg.App.Env, "dev")
	}
}

func TestNewConfig_EnvOverride(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("DENTALOS_DATABASE_URL", "postgres://override:pass@localhost:9999/dentalos?sslmode=disable")
	t.Setenv("DENTALOS_REDIS_URL", "redis://override:6379")
	t.Setenv("DENTALOS_AUTH_PRIVATE_KEY_PATH", "/tmp/test_private.pem")
	t.Setenv("DENTALOS_AUTH_PUBLIC_KEY_PATH", "/tmp/test_public.pem")
	t.Setenv("DENTALOS_APP_PORT", "9999")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}

	if cfg.App.Port != 9999 {
		t.Errorf("App.Port = %d, want %d", cfg.App.Port, 9999)
	}

	if cfg.Database.URL != "postgres://override:pass@localhost:9999/dentalos?sslmode=disable" {
		t.Errorf("Database.URL = %q, want override", cfg.Database.URL)
	}
}

func TestNewConfig_ENVOverrideDirect(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("DATABASE_URL", "postgres://direct:pass@localhost:8888/dentalos?sslmode=disable")
	t.Setenv("DENTALOS_REDIS_URL", "redis://localhost:6379")
	t.Setenv("DENTALOS_AUTH_PRIVATE_KEY_PATH", "/tmp/test_private.pem")
	t.Setenv("DENTALOS_AUTH_PUBLIC_KEY_PATH", "/tmp/test_public.pem")

	// Direct env var DATABASE_URL should override
	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}

	if cfg.Database.URL != "postgres://direct:pass@localhost:8888/dentalos?sslmode=disable" {
		t.Errorf("Database.URL via direct env = %q", cfg.Database.URL)
	}
}

func TestConfig_Validate_MissingFields(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				App: AppConfig{Name: "DentalOS", Env: "dev", Port: 3000},
				Database: DatabaseConfig{URL: "postgres://localhost/dentalos"},
				Redis:    RedisConfig{URL: "redis://localhost"},
				Auth:     AuthConfig{PrivateKeyPath: "/keys/private.pem", PublicKeyPath: "/keys/public.pem"},
			},
			wantErr: false,
		},
		{
			name: "missing database url",
			config: Config{
				App: AppConfig{Name: "DentalOS", Env: "dev", Port: 3000},
				Redis: RedisConfig{URL: "redis://localhost"},
				Auth:  AuthConfig{PrivateKeyPath: "/keys/private.pem", PublicKeyPath: "/keys/public.pem"},
			},
			wantErr: true,
		},
		{
			name: "missing auth key paths",
			config: Config{
				App:      AppConfig{Name: "DentalOS", Env: "dev", Port: 3000},
				Database: DatabaseConfig{URL: "postgres://localhost/dentalos"},
				Redis:    RedisConfig{URL: "redis://localhost"},
				Auth:     AuthConfig{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestSetDefaults(t *testing.T) {
	v := viper.New()
	setDefaults(v)

	if v.GetInt("app.port") != 3000 {
		t.Errorf("default app.port = %d, want 3000", v.GetInt("app.port"))
	}

	if v.GetDuration("auth.access_token_ttl") != 15*time.Minute {
		t.Errorf("default access_token_ttl = %v, want 15m", v.GetDuration("auth.access_token_ttl"))
	}

	if v.GetInt("rate_limit.api_default.requests") != 120 {
		t.Errorf("default api_default.requests = %d, want 120", v.GetInt("rate_limit.api_default.requests"))
	}
}

func TestMain(m *testing.M) {
	// Set up test environment
	os.Setenv("APP_ENV", "test")
	code := m.Run()
	os.Unsetenv("APP_ENV")
	os.Exit(code)
}
