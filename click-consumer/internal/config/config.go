package config

import (
	"log"
	"os"
)

type Config struct {
	DBServiceAddr string
	Kafka         KafkaConfig
	LogLevel      string
}

type KafkaConfig struct {
	Brokers     []string
	TopicClicks string
	GroupID     string
}

func MustLoad() *Config {
	return &Config{
		DBServiceAddr: getEnv("DB_SERVICE_GRPC_ADDR", "localhost:50051"),
		Kafka: KafkaConfig{
			Brokers:     []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
			TopicClicks: getEnv("KAFKA_TOPIC_CLICKS", "clicks"),
			GroupID:     getEnv("KAFKA_GROUP_ID", "click-consumer-group"),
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
