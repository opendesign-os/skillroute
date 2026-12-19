package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/caarlos0/env/v11"
	"go.yaml.in/yaml/v3"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
)

type Listen struct {
	Host string `yaml:"-" env:"HOST,notEmpty"`
	Port uint16 `yaml:"-" env:"PORT,notEmpty"`
}

type Database struct {
	URL string `yaml:"-" env:"DATABASE_URL,notEmpty"`
}

type Service struct {
	URL     string `yaml:"-" env:"URL"`
	Storage string `yaml:"-" env:"STORAGE_URL,notEmpty"`
	Encoder string `yaml:"-" env:"ENCODER_URL"`
	origin  string
	path    string
}

func (l *Listen) Address() string {
	return net.JoinHostPort(l.Host, strconv.Itoa(int(l.Port)))
}

func (s *Service) Origin() string {
	return s.origin
}

func (s *Service) Path() string {
	return s.path
}

func (s *Service) Issuer() string {
	return s.origin + "/auth"
}

func (s *Service) Resources() []string {
	return []string{s.URL, s.origin + adapter.Endpoint}
}

func (s *Service) Resolve() error {
	s.URL = strings.TrimSuffix(s.URL, "/")
	address, err := URL("URL", s.URL)
	if err != nil {
		return err
	}
	s.origin, s.path = address.Scheme+"://"+address.Host, address.Path
	return nil
}

func URL(name, value string) (*url.URL, error) {
	address, err := url.Parse(value)
	if err != nil || address.Scheme == "" || address.Host == "" {
		return nil, fmt.Errorf("%s must be an absolute URL with a scheme and host: %q", name, value)
	}
	return address, nil
}

func Parse(target any) error {
	return env.Parse(target)
}

func Load(path string, target any) error {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
