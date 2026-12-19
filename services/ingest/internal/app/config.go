package app

import (
	"errors"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
)

type Config struct {
	config.Listen  `yaml:",inline"`
	config.Service `yaml:",inline"`
	Database       config.Database  `yaml:"-"`
	Annotate       clients.Endpoint `yaml:"-" envPrefix:"OPENAI_"`
	Domains        []string         `yaml:"domains"`
	Webhook        string           `yaml:"-" env:"WEBHOOK_SECRET"`
	Console        string           `yaml:"-" env:"CONSOLE"`
	Git            clients.Git      `yaml:"git"`
	Grace          time.Duration    `yaml:"grace"`
}

var domains = []string{"development", "data", "documents", "devops", "security", "design", "product", "business", "finance", "research", "education", "productivity", "other"}

func Load(path string) (Config, error) {
	loaded := defaults()
	errs := []error{config.Load(path, &loaded), config.Parse(&loaded), loaded.Resolve(), loaded.check()}
	if loaded.Annotate.Model != "" && loaded.Annotate.URL == "" {
		errs = append(errs, errors.New("OPENAI_BASE_URL is required when OPENAI_MODEL is set: the OpenAI-compatible endpoint of the metadata model, such as https://api.openai.com/v1"))
	}
	return loaded, errors.Join(errs...)
}

func Database(path string) (string, error) {
	loaded := defaults()
	err := errors.Join(config.Load(path, &loaded), config.Parse(&loaded.Database), loaded.check())
	return loaded.Database.URL, err
}

func defaults() Config {
	return Config{
		Domains: domains,
		Git:     clients.Git{Protocols: []string{"https", "ssh"}, Timeout: 5 * time.Minute, Limit: 256 << 20, Interval: 3 * time.Minute},
		Grace:   7 * 24 * time.Hour,
	}
}

func (c *Config) check() error {
	var errs []error
	if len(c.Domains) == 0 {
		errs = append(errs, errors.New("domains must not be empty"))
	}
	if len(c.Git.Protocols) == 0 {
		errs = append(errs, errors.New("git.protocols must not be empty"))
	}
	if c.Git.Timeout <= 0 || c.Git.Limit <= 0 {
		errs = append(errs, errors.New("git.timeout and git.limit must be greater than 0"))
	}
	if c.Git.Interval < time.Second {
		errs = append(errs, errors.New("git.interval must be at least 1s"))
	}
	if c.Grace <= 0 {
		errs = append(errs, errors.New("grace must be greater than 0"))
	}
	return errors.Join(errs...)
}
