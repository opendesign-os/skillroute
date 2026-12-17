package config

import (
	"cmp"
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
)

type Identity struct {
	Issuer   string `yaml:"-" env:"ISSUER"`
	Audience string `yaml:"-" env:"AUDIENCE"`
}

type Service struct {
	Host     string   `yaml:"-" env:"HOST,notEmpty"`
	Port     uint16   `yaml:"-" env:"PORT,notEmpty"`
	URL      string   `yaml:"-" env:"URL"`
	Database string   `yaml:"-" env:"DATABASE_URL,notEmpty"`
	Storage  string   `yaml:"-" env:"STORAGE_URL,notEmpty"`
	Encoder  string   `yaml:"-" env:"ENCODER_URL"`
	Identity Identity `yaml:"-" envPrefix:"IDENTITY_"`
}

func (s *Service) Address() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(int(s.Port)))
}

func (s *Service) Resolve() error {
	s.URL = strings.TrimSuffix(cmp.Or(s.URL, "http://"+s.Address()), "/")
	address, err := url.Parse(s.URL)
	if err != nil || address.Scheme == "" || address.Host == "" {
		return fmt.Errorf("URL must be an absolute URL, such as https://skills.example.com: %q", s.URL)
	}
	origin := address.Scheme + "://" + address.Host
	s.Identity.Issuer = cmp.Or(s.Identity.Issuer, origin+"/auth")
	s.Identity.Audience = cmp.Or(s.Identity.Audience, origin)
	return nil
}

func Load(path string, target any) error {
	file, err := os.Open(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return env.Parse(target)
	case err != nil:
		return err
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return env.Parse(target)
}
