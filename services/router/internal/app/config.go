package app

import (
	"cmp"
	"errors"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

type Config struct {
	config.Service  `yaml:",inline"`
	URL             string        `yaml:"url"`
	Retention       time.Duration `yaml:"retention"`
	Redact          []string      `yaml:"redact"`
	services.Policy `yaml:",inline"`
}

func Load(path string) (Config, error) {
	loaded := Config{Service: config.Service{Listen: "127.0.0.1:8300"}, Retention: 30 * 24 * time.Hour, Policy: services.Defaults()}
	if err := config.Load(path, &loaded); err != nil {
		return loaded, err
	}
	loaded.URL = strings.TrimSuffix(cmp.Or(loaded.URL, "http://"+loaded.Listen), "/")
	return loaded, loaded.check()
}

func (c *Config) check() error {
	if err := c.Service.Check(); err != nil {
		return err
	}
	if c.Retention < 24*time.Hour {
		return errors.New("retention must be at least 24h: route records are summarized daily")
	}
	return c.Policy.Check()
}
