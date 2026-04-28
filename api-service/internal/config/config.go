package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPPort      string
	DBServiceAddr string
	Kafka         KafkaConfig
	JWT           JWTConfig
	LogLevel      string
}

type KafkaConfig struct {
	Brokers     []string
	TopicClicks string
}

type JWTConfig struct {
	Secret string
	TTL    time.Duration
}

func MustLoad() *Config {
	jwtTTL, err := strconv.Atoi(getEnv("JWT_TTL_HOURS", "72"))
	if err != nil {
		log.Fatalf("config: invalid JWT_TTL_HOURS: %v", err)
	}

	return &Config{
		HTTPPort:      getEnv("HTTP_PORT", "8080"),
		DBServiceAddr: getEnv("DB_SERVICE_GRPC_ADDR", "localhost:50051"),
		Kafka: KafkaConfig{
			Brokers:     []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
			TopicClicks: getEnv("KAFKA_TOPIC_CLICKS", "clicks"),
		},
		JWT: JWTConfig{
			Secret: mustGetEnv("JWT_SECRET"),
			TTL:    time.Duration(jwtTTL) * time.Hour,
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustGetEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("config: required env variable %q is not set", key)
	}
	return v
}
