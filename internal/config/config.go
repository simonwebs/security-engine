package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName           string
	AppEnv            string
	AppVersion        string
	Port              string
	MongoURI          string
	MongoDB           string
	CORSOrigins       []string
	TrustedProxies    []string
	WorkerConcurrency int
	WorkerQueueSize   int
	JWTSecret         string
	JWTIssuer         string
	GoogleClientID    string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		AppName:           getEnv("APP_NAME", "Security Engine"),
		AppEnv:            getEnv("APP_ENV", "development"),
		AppVersion:        getEnv("APP_VERSION", "1.0.0"),
		Port:              getEnv("APP_PORT", "8080"),
		MongoURI:          getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:           getEnv("MONGO_DB", "security_engine"),
		CORSOrigins:       splitCSV(getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173")),
		TrustedProxies:    splitCSV(getEnv("TRUSTED_PROXIES", "127.0.0.1,::1")),
		WorkerConcurrency: getInt("WORKER_CONCURRENCY", 5),
		WorkerQueueSize:   getInt("WORKER_QUEUE_SIZE", 100),
		JWTSecret:         getEnv("JWT_SECRET", "change-this-secret-in-production"),
		JWTIssuer:         getEnv("JWT_ISSUER", "security-engine"),
		GoogleClientID:    getEnv("GOOGLE_CLIENT_ID", ""),
	}
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return fallback
	}

	return n
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))

	for _, part := range parts {
		clean := strings.TrimSpace(part)
		if clean != "" {
			out = append(out, clean)
		}
	}

	return out
}
