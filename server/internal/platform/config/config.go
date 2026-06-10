package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application.
type Config struct {
	App           AppConfig           `mapstructure:"app"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Auth          AuthConfig          `mapstructure:"auth"`
	RateLimit     RateLimitConfig     `mapstructure:"rate_limit"`
	Agents        AgentsConfig        `mapstructure:"agents"`
	Storage       StorageConfig       `mapstructure:"storage"`
	Observability ObservabilityConfig `mapstructure:"observability"`
}

type AppConfig struct {
	Name  string `mapstructure:"name"`
	Env   string `mapstructure:"env"`
	Port  int    `mapstructure:"port"`
	Debug bool   `mapstructure:"debug"`
}

type DatabaseConfig struct {
	URL             string        `mapstructure:"url"`
	MaxOpen         int           `mapstructure:"max_open"`
	MaxIdle         int           `mapstructure:"max_idle"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
	URL      string `mapstructure:"url"`
	Password string `mapstructure:"password"`
}

type AuthConfig struct {
	AccessTokenTTL  time.Duration `mapstructure:"access_token_ttl"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
	CookieDomain    string        `mapstructure:"cookie_domain"`
	CookieSecure    bool          `mapstructure:"cookie_secure"`
	PrivateKeyPath  string        `mapstructure:"private_key_path"`
	PublicKeyPath   string        `mapstructure:"public_key_path"`
}

type RateLimitConfig struct {
	Public          TierConfig `mapstructure:"public"`
	AuthLogin       TierConfig `mapstructure:"auth_login"`
	AuthReset       TierConfig `mapstructure:"auth_reset"`
	APIDefault      TierConfig `mapstructure:"api_default"`
	APISearch       TierConfig `mapstructure:"api_search"`
	APIReports      TierConfig `mapstructure:"api_reports"`
	AIAgent         TierConfig `mapstructure:"api_ai_agent"`
	WebhookIncoming TierConfig `mapstructure:"webhook_incoming"`
}

type TierConfig struct {
	Requests int           `mapstructure:"requests"`
	Window   time.Duration `mapstructure:"window"`
}

type AgentsConfig struct {
	Runner        RunnerConfig        `mapstructure:"runner"`
	LLM           LLMConfig           `mapstructure:"llm"`
	CircuitBreaker CircuitBreakerConfig `mapstructure:"circuit_breaker"`
	Escalation    EscalationConfig    `mapstructure:"escalation"`
}

type RunnerConfig struct {
	Concurrency    int           `mapstructure:"concurrency"`
	PollInterval   time.Duration `mapstructure:"poll_interval"`
	DefaultTimeout time.Duration `mapstructure:"default_timeout"`
}

type LLMConfig struct {
	Provider  string        `mapstructure:"provider"`
	APIKey    string        `mapstructure:"api_key"`
	Model     string        `mapstructure:"model"`
	MaxTokens int           `mapstructure:"max_tokens"`
	Timeout   time.Duration `mapstructure:"timeout"`
}

type CircuitBreakerConfig struct {
	FailureThreshold int           `mapstructure:"failure_threshold"`
	ResetTimeout     time.Duration `mapstructure:"reset_timeout"`
}

type EscalationConfig struct {
	DefaultDeadline      time.Duration `mapstructure:"default_deadline"`
	NotificationChannels []string      `mapstructure:"notification_channels"`
}

type StorageConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"use_ssl"`
}

type ObservabilityConfig struct {
	JaegerEndpoint string `mapstructure:"jaeger_endpoint"`
	MetricsPort    int    `mapstructure:"metrics_port"`
}

// Validate checks that required configuration fields are set.
func (c *Config) Validate() error {
	var missing []string

	if c.App.Name == "" {
		missing = append(missing, "app.name")
	}
	if c.Database.URL == "" {
		missing = append(missing, "database.url")
	}
	if c.Redis.URL == "" {
		missing = append(missing, "redis.url")
	}
	if c.Auth.PrivateKeyPath == "" {
		missing = append(missing, "auth.private_key_path")
	}
	if c.Auth.PublicKeyPath == "" {
		missing = append(missing, "auth.public_key_path")
	}
	if c.App.Port == 0 {
		c.App.Port = 3000
	}
	if c.App.Env == "" {
		c.App.Env = "dev"
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration fields: %s", strings.Join(missing, ", "))
	}
	return nil
}

// NewConfig loads configuration from YAML files and environment variables.
func NewConfig() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")

	// Determine environment
	env := v.GetString("APP_ENV")
	if env == "" {
		env = "dev"
	}

	// Add config paths
	v.AddConfigPath("./config")
	v.AddConfigPath("../config")
	v.AddConfigPath("/etc/dentalos")

	// Set defaults
	setDefaults(v)

	// Try to read the specific environment file
	envFile := fmt.Sprintf("config.%s", env)
	v.SetConfigName(envFile)
	if err := v.MergeInConfig(); err != nil {
		// Fall back to config.dev.yaml
		if env != "dev" {
			v.SetConfigName("config.dev")
			_ = v.MergeInConfig()
		}
	}

	// Environment variable overrides
	v.SetEnvPrefix("DENTALOS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	// Also allow direct env vars like DATABASE_URL
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.BindEnv("database.url", "DATABASE_URL")
	v.BindEnv("redis.url", "REDIS_URL")
	v.BindEnv("redis.password", "REDIS_PASSWORD")
	v.BindEnv("auth.private_key_path", "JWE_PRIVATE_KEY_PATH")
	v.BindEnv("auth.public_key_path", "JWE_PUBLIC_KEY_PATH")

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("app.name", "DentalOS")
	v.SetDefault("app.env", "dev")
	v.SetDefault("app.port", 3000)
	v.SetDefault("app.debug", true)
	v.SetDefault("database.max_open", 25)
	v.SetDefault("database.max_idle", 10)
	v.SetDefault("database.conn_max_lifetime", "5m")
	v.SetDefault("auth.access_token_ttl", "15m")
	v.SetDefault("auth.refresh_token_ttl", "720h")
	v.SetDefault("auth.cookie_domain", "localhost")
	v.SetDefault("auth.cookie_secure", false)
	v.SetDefault("rate_limit.public.requests", 20)
	v.SetDefault("rate_limit.public.window", "1m")
	v.SetDefault("rate_limit.auth_login.requests", 5)
	v.SetDefault("rate_limit.auth_login.window", "1m")
	v.SetDefault("rate_limit.auth_reset.requests", 3)
	v.SetDefault("rate_limit.auth_reset.window", "1h")
	v.SetDefault("rate_limit.api_default.requests", 120)
	v.SetDefault("rate_limit.api_default.window", "1m")
	v.SetDefault("rate_limit.api_search.requests", 60)
	v.SetDefault("rate_limit.api_search.window", "1m")
	v.SetDefault("rate_limit.api_reports.requests", 10)
	v.SetDefault("rate_limit.api_reports.window", "1m")
	v.SetDefault("rate_limit.api_ai_agent.requests", 30)
	v.SetDefault("rate_limit.api_ai_agent.window", "1m")
	v.SetDefault("rate_limit.webhook_incoming.requests", 1000)
	v.SetDefault("rate_limit.webhook_incoming.window", "1m")
	v.SetDefault("agents.runner.concurrency", 2)
	v.SetDefault("agents.runner.poll_interval", "1s")
	v.SetDefault("agents.runner.default_timeout", "30s")
	v.SetDefault("agents.llm.provider", "openai")
	v.SetDefault("agents.llm.model", "gpt-4o")
	v.SetDefault("agents.llm.max_tokens", 4096)
	v.SetDefault("agents.llm.timeout", "30s")
	v.SetDefault("agents.circuit_breaker.failure_threshold", 5)
	v.SetDefault("agents.circuit_breaker.reset_timeout", "2m")
	v.SetDefault("agents.escalation.default_deadline", "4h")
	v.SetDefault("storage.use_ssl", false)
	v.SetDefault("observability.metrics_port", 9090)
}
