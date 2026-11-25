package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL    string
	Addr           string
	JWTSecret      []byte
	AllowedOrigins []string
	KafkaBrokers   []string
}

func Load() (Config, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return Config{}, errors.New("DATABASE_URL 환경 변수 필요")
	}

	addr := os.Getenv("KERUX_ADDR")
	if addr == "" {
		addr = ":8081"
	}

	secret := os.Getenv("KERUX_JWT_SECRET")
	if secret == "" {
		return Config{}, errors.New("KERUX_JWT_SECRET 환경 변수 필요")
	}

	origins := os.Getenv("KERUX_ALLOWED_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173"
	}

	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "localhost:9092"
	}

	return Config{
		DatabaseURL:    dsn,
		Addr:           addr,
		JWTSecret:      []byte(secret),
		AllowedOrigins: strings.Split(origins, ","),
		KafkaBrokers:   strings.Split(brokers, ","),
	}, nil
}
