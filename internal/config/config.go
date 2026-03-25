package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env                 string
	APIAddr             string
	MetricsAddr         string
	DatabaseURL         string
	RedisAddr           string
	DefaultProjectID    string
	AgentBootstrapToken string
	MigrationsDir       string

	MinIOEndpoint  string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOBucket    string
	MinIOUseSSL    bool
}

func Load() Config {
	return Config{
		Env:                 getEnv("EDGEPOINT_ENV", "development"),
		APIAddr:             getEnv("EDGEPOINT_API_ADDR", ":8080"),
		MetricsAddr:         getEnv("EDGEPOINT_METRICS_ADDR", ":9090"),
		DatabaseURL:         getEnv("EDGEPOINT_DATABASE_URL", "postgres://edgepoint:edgepoint@localhost:5432/edgepoint?sslmode=disable"),
		RedisAddr:           getEnv("EDGEPOINT_REDIS_ADDR", "localhost:6379"),
		DefaultProjectID:    os.Getenv("EDGEPOINT_DEFAULT_PROJECT_ID"),
		AgentBootstrapToken: getEnv("EDGEPOINT_AGENT_BOOTSTRAP_TOKEN", "edgepoint-bootstrap-dev"),
		MigrationsDir:       getEnv("EDGEPOINT_MIGRATIONS_DIR", "migrations"),

		MinIOEndpoint:  getEnv("EDGEPOINT_MINIO_ENDPOINT", "localhost:9000"),
		MinIOAccessKey: getEnv("EDGEPOINT_MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey: getEnv("EDGEPOINT_MINIO_SECRET_KEY", "minioadmin"),
		MinIOBucket:    getEnv("EDGEPOINT_MINIO_BUCKET", "edgepoint-artifacts"),
		MinIOUseSSL:    getEnvBool("EDGEPOINT_MINIO_USE_SSL", false),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
