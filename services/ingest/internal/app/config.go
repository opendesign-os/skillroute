package app

import (
	"errors"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
)

type Config struct {
	config.Service `yaml:",inline"`
	Annotate       clients.Endpoint `yaml:"-" envPrefix:"OPENAI_"`
	Domains        []string         `yaml:"domains"`
	Webhook        string           `yaml:"-" env:"WEBHOOK_SECRET"`
	Console        string           `yaml:"-" env:"CONSOLE"`
	Git            clients.Git      `yaml:"git"`
	Grace          time.Duration    `yaml:"grace"`
}

var domains = []string{"development", "data", "documents", "devops", "security", "design", "product", "business", "finance", "research", "education", "productivity", "other"}

func Load(path string) (Config, error) {
	loaded := Config{
		Domains: domains,
		Git:     clients.Git{Protocols: []string{"https", "ssh"}, Timeout: 5 * time.Minute, Limit: 256 << 20, Interval: 3 * time.Minute},
		Grace:   7 * 24 * time.Hour,
	}
	if err := config.Load(path, &loaded); err != nil {
		return loaded, err
	}
	return loaded, loaded.check()
}

func (c *Config) check() error {
	if err := c.Resolve(); err != nil {
		return err
	}
	switch {
	case c.Annotate.Model != "" && c.Annotate.URL == "":
		return errors.New("OPENAI_BASE_URL is required when OPENAI_MODEL is set: the OpenAI-compatible endpoint of the metadata model, such as https://api.openai.com/v1")
	case len(c.Domains) == 0:
		return errors.New("domains must not be empty")
	case len(c.Git.Protocols) == 0:
		return errors.New("git.protocols must not be empty")
	case c.Git.Timeout <= 0 || c.Git.Limit <= 0:
		return errors.New("git.timeout and git.limit must be greater than 0")
	case c.Git.Interval < time.Second:
		return errors.New("git.interval must be at least 1s")
	case c.Grace <= 0:
		return errors.New("grace must be greater than 0")
	}
	return nil
}
