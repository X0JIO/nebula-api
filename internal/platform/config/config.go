package config

import (
	"errors"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	App AppConfig

	Database DatabaseConfig

	Redis RedisConfig

	Xray XrayConfig

	Billing BillingConfig

	Security SecurityConfig

	Alerts AlertsConfig
}

type AlertsConfig struct {
	Enabled            bool          `env:"ALERTS_ENABLED" envDefault:"false"`
	Interval           time.Duration `env:"ALERTS_INTERVAL" envDefault:"30s"`
	TelegramBotToken   string        `env:"TELEGRAM_BOT_TOKEN"`
	TelegramUserIDs    string        `env:"TELEGRAM_USER_IDS"`
	TelegramAutoEnroll bool          `env:"TELEGRAM_AUTO_ENROLL" envDefault:"false"`
	// Deprecated: use TELEGRAM_USER_IDS. Kept for compatibility with existing deployments.
	TelegramChatID  string        `env:"TELEGRAM_CHAT_ID"`
	TelegramChatIDs string        `env:"TELEGRAM_CHAT_IDS"`
	TelegramAPIURL  string        `env:"TELEGRAM_API_URL" envDefault:"https://api.telegram.org"`
	RequestTimeout  time.Duration `env:"TELEGRAM_REQUEST_TIMEOUT" envDefault:"10s"`
	MiniAppURL      string        `env:"TELEGRAM_MINI_APP_URL"`
	AdminIDs        string        `env:"TELEGRAM_ADMIN_IDS"` // Deprecated: use TELEGRAM_USER_IDS.
	InitDataMaxAge  time.Duration `env:"TELEGRAM_INIT_DATA_MAX_AGE" envDefault:"10m"`
}

type SecurityConfig struct {
	AllowedOrigins    string        `env:"ALLOWED_ORIGINS"`
	TrustedProxyCIDRs string        `env:"TRUSTED_PROXY_CIDRS" envDefault:"127.0.0.1/32,::1/128"`
	AuthRateLimit     int           `env:"AUTH_RATE_LIMIT" envDefault:"10"`
	PublicRateLimit   int           `env:"PUBLIC_RATE_LIMIT" envDefault:"120"`
	RateLimitWindow   time.Duration `env:"RATE_LIMIT_WINDOW" envDefault:"1m"`
	MaxBodyBytes      int64         `env:"MAX_BODY_BYTES" envDefault:"1048576"`
}

type BillingConfig struct {
	YooKassaShopID    string        `env:"YOOKASSA_SHOP_ID"`
	YooKassaSecretKey string        `env:"YOOKASSA_SECRET_KEY"`
	YooKassaAPIURL    string        `env:"YOOKASSA_API_URL" envDefault:"https://api.yookassa.ru/v3"`
	WebhookTimeout    time.Duration `env:"BILLING_WEBHOOK_TIMEOUT" envDefault:"10s"`
	ReconcileInterval time.Duration `env:"BILLING_RECONCILE_INTERVAL" envDefault:"5m"`
	ReturnURL         string        `env:"YOOKASSA_RETURN_URL"`
}

type DatabaseConfig struct {
	Host string `env:"POSTGRES_HOST" envDefault:"localhost"`
	Port int    `env:"POSTGRES_PORT" envDefault:"5432"`

	Database string `env:"POSTGRES_DB" envDefault:"nebula"`
	User     string `env:"POSTGRES_USER" envDefault:"nebula"`
	Password string `env:"POSTGRES_PASSWORD" envDefault:"nebula"`

	SSLMode string `env:"POSTGRES_SSLMODE" envDefault:"disable"`

	MaxConns int32 `env:"POSTGRES_MAX_CONNS" envDefault:"20"`
	MinConns int32 `env:"POSTGRES_MIN_CONNS" envDefault:"2"`
}

type XrayConfig struct {
	Enabled bool `env:"XRAY_ENABLED" envDefault:"false"`

	BinaryPath string `env:"XRAY_BINARY_PATH"`

	ConfigPath string `env:"XRAY_CONFIG_PATH"`

	WorkingDir string `env:"XRAY_WORKING_DIR"`

	BaseURL string `env:"XRAY_API_URL"`

	APIKey string `env:"XRAY_API_KEY"`

	Timeout time.Duration `env:"XRAY_TIMEOUT" envDefault:"10s"`

	EntitlementSyncInterval time.Duration `env:"XRAY_ENTITLEMENT_SYNC_INTERVAL" envDefault:"1m"`

	UsageSyncInterval time.Duration `env:"XRAY_USAGE_SYNC_INTERVAL" envDefault:"1m"`

	StatsAddress string `env:"XRAY_STATS_ADDRESS" envDefault:"127.0.0.1:10085"`

	AccessLog string `env:"XRAY_ACCESS_LOG"`

	ErrorLog string `env:"XRAY_ERROR_LOG"`
}

type AppConfig struct {
	Name string `env:"APP_NAME,required"`

	Env string `env:"APP_ENV" envDefault:"development"`

	Host string `env:"SERVER_HOST" envDefault:"0.0.0.0"`

	Port int `env:"SERVER_PORT" envDefault:"8080"`

	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

	Postgres PostgresConfig

	Redis RedisConfig

	JWT JWTConfig
}

type PostgresConfig struct {
	Host string `env:"POSTGRES_HOST" envDefault:"localhost"`

	Port int `env:"POSTGRES_PORT" envDefault:"5432"`

	Database string `env:"POSTGRES_DB" envDefault:"nebula"`

	User string `env:"POSTGRES_USER" envDefault:"nebula"`

	Password string `env:"POSTGRES_PASSWORD" envDefault:"nebula"`

	SSLMode string `env:"POSTGRES_SSLMODE" envDefault:"disable"`

	MaxConns int32 `env:"POSTGRES_MAX_CONNS" envDefault:"20"`

	MinConns int32 `env:"POSTGRES_MIN_CONNS" envDefault:"2"`
}

type RedisConfig struct {
	Host string `env:"REDIS_HOST" envDefault:"localhost"`

	Port string `env:"REDIS_PORT" envDefault:"6379"`

	Password string `env:"REDIS_PASSWORD"`

	DB int `env:"REDIS_DB" envDefault:"0"`
}

type JWTConfig struct {
	Secret string `env:"JWT_SECRET,required"`

	AccessTTL time.Duration `env:"JWT_ACCESS_TTL" envDefault:"15m"`

	RefreshTTL time.Duration `env:"JWT_REFRESH_TTL" envDefault:"720h"`
}

func Load() (*Config, error) {

	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.App.Name) == "" {
		return nil, errors.New("APP_NAME must not be empty")
	}
	if strings.TrimSpace(cfg.App.JWT.Secret) == "" {
		return nil, errors.New("JWT_SECRET must not be empty")
	}

	return cfg, nil
}
