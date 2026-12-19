package app

import (
	"errors"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

type Config struct {
	config.Listen   `yaml:",inline" env:"-"`
	config.Service  `yaml:",inline"`
	Database        config.Database `yaml:"-"`
	Ingest          string          `yaml:"-" env:"INGEST_URL"`
	Secret          string          `yaml:"-" env:"SECRET_KEY"`
	Retention       time.Duration   `yaml:"retention"`
	Redact          []string        `yaml:"redact"`
	services.Policy `yaml:",inline"`
}

func Load(path string) (Config, error) {
	loaded := defaults()
	err := errors.Join(config.Load(path, &loaded), config.Parse(&loaded), loaded.Resolve(), loaded.check())
	return loaded, err
}

func Database(path string) (string, error) {
	loaded := defaults()
	err := errors.Join(config.Load(path, &loaded), config.Parse(&loaded.Database), loaded.check())
	return loaded.Database.URL, err
}

func defaults() Config {
	return Config{Retention: 30 * 24 * time.Hour, Policy: services.Defaults()}
}

func (c *Config) check() error {
	errs := []error{c.Check()}
	if c.Retention < 24*time.Hour {
		errs = append(errs, errors.New("retention must be at least 24h: route records are summarized daily"))
	}
	return errors.Join(errs...)
}

func (c *Config) Serving() error {
	errs := []error{config.Parse(&c.Listen)}
	if _, err := config.URL("INGEST_URL", c.Ingest); err != nil {
		errs = append(errs, err)
	}
	if c.Secret == "" {
		errs = append(errs, errors.New("SECRET_KEY is required: the HMAC key of trace handles, the same on every instance"))
	}
	return errors.Join(errs...)
}
