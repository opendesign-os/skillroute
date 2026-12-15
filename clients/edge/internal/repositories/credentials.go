package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"

	"github.com/opendesign-os/skillroute/packages/go/disk"
)

const (
	service         = "skillroute"
	credentialsFile = "credentials.json"
	credentialsLock = "credentials.lock"
)

type Credential struct {
	Issuer string `json:"issuer"`
	oauth2.Token
}

type Credentials struct {
	server string
	vault  vault
	lock   string
}

type vault interface {
	get(key string) ([]byte, error)
	set(key string, value []byte) error
	remove(key string) error
}

type CredentialOptions struct {
	Directory string
	Store     string
	Server    string
}

func NewCredentials(options CredentialOptions) *Credentials {
	var storage vault = keychain{}
	if options.Store == "file" {
		storage = file{path: filepath.Join(options.Directory, credentialsFile)}
	}
	return &Credentials{server: options.Server, vault: storage, lock: filepath.Join(options.Directory, credentialsLock)}
}

func (c *Credentials) Load() (*Credential, error) {
	data, err := c.vault.get(c.server)
	if err != nil || data == nil {
		return nil, err
	}
	var credential Credential
	if json.Unmarshal(data, &credential) != nil || credential.Issuer == "" || credential.AccessToken == "" {
		return nil, nil
	}
	return &credential, nil
}

func (c *Credentials) Save(credential *Credential) error {
	stored := *credential
	stored.ExpiresIn = 0
	data, err := json.Marshal(stored)
	if err != nil {
		return err
	}
	err = c.vault.set(c.server, data)
	if errors.Is(err, keyring.ErrSetDataTooBig) {
		return fmt.Errorf("credentials exceed the system keychain size limit, set credentials: file in the config: %w", err)
	}
	return err
}

func (c *Credentials) Delete() error {
	return c.vault.remove(c.server)
}

func (c *Credentials) Lock(ctx context.Context) (func(), error) {
	return acquire(ctx, c.lock)
}

type keychain struct{}

func (keychain) get(key string) ([]byte, error) {
	secret, err := keyring.Get(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, nil
	}
	return []byte(secret), err
}

func (keychain) set(key string, value []byte) error {
	return keyring.Set(service, key, string(value))
}

func (keychain) remove(key string) error {
	err := keyring.Delete(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

type file struct {
	path string
}

func (f file) get(key string) ([]byte, error) {
	all, err := f.read()
	return all[key], err
}

func (f file) set(key string, value []byte) error {
	all, err := f.read()
	if err != nil {
		return err
	}
	all[key] = value
	return f.write(all)
}

func (f file) remove(key string) error {
	all, err := f.read()
	if _, ok := all[key]; err != nil || !ok {
		return err
	}
	delete(all, key)
	return f.write(all)
}

func (f file) read() (map[string]json.RawMessage, error) {
	all := map[string]json.RawMessage{}
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return all, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w", f.path, err)
	}
	return all, nil
}

func (f file) write(all map[string]json.RawMessage) error {
	if len(all) == 0 {
		return os.Remove(f.path)
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	return disk.Write(f.path, append(data, '\n'), 0o600)
}
