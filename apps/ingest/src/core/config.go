package core

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/integrations"
)

type Config struct {
	Listen   string                 `yaml:"listen"`
	User     string                 `yaml:"user"`
	Data     string                 `yaml:"data"`
	Database string                 `yaml:"database"`
	Storage  string                 `yaml:"storage"`
	Encoder  string                 `yaml:"encoder"`
	Model    string                 `yaml:"model"`
	Domains  []string               `yaml:"domains"`
	Identity *integrations.Identity `yaml:"identity"`
	Webhook  string                 `yaml:"webhook"`
	Git      integrations.Git       `yaml:"git"`
	Grace    time.Duration          `yaml:"grace"`
}

var domains = []string{"development", "data", "documents", "devops", "security", "design", "product", "business", "finance", "research", "education", "productivity", "other"}

func Load(path string) (Config, error) {
	var c Config
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist) && path == "ingest.yaml":
	case err != nil:
		return c, err
	default:
		decoder := yaml.NewDecoder(bytes.NewReader([]byte(os.ExpandEnv(string(raw)))))
		decoder.KnownFields(true)
		if err := decoder.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
			return c, fmt.Errorf("%s 格式错误：%w", path, err)
		}
	}
	return c, c.complete()
}

func (c *Config) complete() error {
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8200"
	}
	if c.User == "" {
		c.User = "local"
	}
	if c.Data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		c.Data = filepath.Join(home, ".skillroute", "ingest")
	}
	if c.Storage == "" {
		folder := "/" + strings.TrimPrefix(filepath.ToSlash(filepath.Join(c.Data, "content")), "/")
		c.Storage = (&url.URL{Scheme: "file", Path: folder, RawQuery: "create_dir=true&no_tmp_dir=true&metadata=skip"}).String()
	}
	if len(c.Domains) == 0 {
		c.Domains = domains
	}
	if c.Grace <= 0 {
		c.Grace = 7 * 24 * time.Hour
	}
	if c.Identity == nil {
		if err := value_objects.CheckOwner(c.User); err != nil {
			return fmt.Errorf("user：%w", err)
		}
	}
	return nil
}
