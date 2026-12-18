package app

import (
	"errors"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

type Config struct {
	config.Service  `yaml:",inline"`
	Secret          string        `yaml:"-" env:"SECRET_KEY,notEmpty"`
	Retention       time.Duration `yaml:"retention"`
	Redact          []string      `yaml:"redact"`
	services.Policy `yaml:",inline"`
}

func Load(path string) (Config, error) {
	loaded := Config{Retention: 30 * 24 * time.Hour, Policy: services.Defaults()}
	if err := config.Load(path, &loaded); err != nil {
		return loaded, err
	}
	return loaded, loaded.check()
}

func (c *Config) check() error {
	if err := c.Resolve(); err != nil {
		return err
	}
	if c.Retention < 24*time.Hour {
		return errors.New("retention must be at least 24h: route records are summarized daily")
	}
	return c.Check()
}
