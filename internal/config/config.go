// Package config loads application settings from the environment
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	LogLevel      slog.Level
	HTTPAddr      string
	DatabaseURL   string
	RedisAddr     string
	RedisPassword string

	TBAddresses []string
	TBClusterID uint64
	RabbitMQURL string
	SMTPAddr    string
	PublicURL   string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return &Config{}, fmt.Errorf("error loading .env file %w", err)
	}

	var errs []error
	required := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", key))
		}
		return v
	}

	db := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(required("POSTGRES_USER"), required("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort(required("POSTGRES_HOST"), required("POSTGRES_PORT")),
		Path:   required("POSTGRES_DB"),
		RawQuery: url.Values{
			"sslmode": {
				required("POSTGRES_SSLMODE"),
			},
		}.Encode(),
	}

	rabbit := url.URL{
		Scheme: "amqp",
		User:   url.UserPassword(required("RABBITMQ_USER"), required("RABBITMQ_PASSWORD")),
		Host:   net.JoinHostPort(required("RABBITMQ_HOST"), required("RABBITMQ_PORT")),
		Path:   "/",
	}

	cfg := &Config{
		HTTPAddr:      required("HTTP_ADDR"),
		DatabaseURL:   db.String(),
		RedisAddr:     required("REDIS_ADDR"),
		RedisPassword: required("REDIS_PASSWORD"),
		RabbitMQURL:   rabbit.String(),
		TBAddresses:   strings.Split(required("TB_ADDRESS"), ","),
		SMTPAddr:      required("SMTP_ADDR"),
		PublicURL:     strings.TrimRight(required("PUBLIC_URL"), "/"),
	}

	for _, addr := range cfg.TBAddresses {
		if _, err := netip.ParseAddrPort(addr); err != nil {
			errs = append(errs, fmt.Errorf("TB_ADDRESS: %w", err))
		}
	}

	var err error
	if cfg.TBClusterID, err = strconv.ParseUint(required("TB_CLUSTER_ID"), 10, 64); err != nil {
		errs = append(errs, fmt.Errorf("TB_CLUSTER_ID %w", err))
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(required("LOG_LEVEL"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return cfg, nil
}
