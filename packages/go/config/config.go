package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

type Identity struct {
	Issuer   string              `yaml:"issuer"`
	Audience string              `yaml:"audience"`
	User     string              `yaml:"user"`
	Groups   string              `yaml:"groups"`
	Roles    map[string][]string `yaml:"roles"`
}

type Service struct {
	Listen   string    `yaml:"listen"`
	Database string    `yaml:"database"`
	Storage  string    `yaml:"storage"`
	Encoder  string    `yaml:"encoder"`
	Identity *Identity `yaml:"identity"`
}

func (s Service) Check() error {
	switch {
	case s.Database == "":
		return errors.New("database is required: the Postgres connection URL")
	case s.Storage == "":
		return errors.New("storage is required: the content storage URL, such as s3://bucket or file:///path")
	case s.Identity == nil:
		return errors.New("identity is required: the API authenticates tokens issued by the identity provider; use a test identity provider for local development")
	}
	return nil
}

func Load(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
