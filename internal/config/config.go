package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds application configuration (SME-first; Enterprise via env).
type Config struct {
	// SME
	DatabaseURL string
	APIKey      string
	HTTPPort    int

	// Enterprise (optional)
	MultiTenant       bool
	RBACEnabled      bool
	DistributedLock  string // "none" | "postgres" | "redis"
	AuditLogEnabled  bool
	QuotaEnabled     bool
	SSRFAllowlist    []string // comma-separated hosts allowed for handler URL
	BrokerType       string   // "kafka" | "rabbitmq" | ""
	BrokerKafkaAddr  string
	BrokerRabbitURL  string
}

// Load reads config from environment.
func Load() *Config {
	c := &Config{
		DatabaseURL:      getEnv("DATABASE_URL", "postgres://localhost:5432/scheduler?sslmode=disable"),
		APIKey:           getEnv("API_KEY", ""),
		HTTPPort:         getIntEnv("HTTP_PORT", 8080),
		MultiTenant:      getBoolEnv("MULTI_TENANT", false),
		RBACEnabled:      getBoolEnv("RBAC_ENABLED", false),
		DistributedLock:  getEnv("DISTRIBUTED_LOCK", "none"),
		AuditLogEnabled:  getBoolEnv("AUDIT_LOG_ENABLED", false),
		QuotaEnabled:     getBoolEnv("QUOTA_ENABLED", false),
		BrokerType:       getEnv("BROKER_TYPE", ""),
		BrokerKafkaAddr:  getEnv("BROKER_KAFKA_ADDR", "localhost:9092"),
		BrokerRabbitURL:  getEnv("BROKER_RABBIT_URL", "amqp://guest:guest@localhost:5672/"),
	}
	if v := getEnv("SSRF_ALLOWLIST", ""); v != "" {
		c.SSRFAllowlist = strings.Split(v, ",")
		for i := range c.SSRFAllowlist {
			c.SSRFAllowlist[i] = strings.TrimSpace(c.SSRFAllowlist[i])
		}
	}
	return c
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getIntEnv(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func getBoolEnv(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		return strings.EqualFold(v, "true") || v == "1"
	}
	return def
}
