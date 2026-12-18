package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/oauth2"

	"github.com/opendesign-os/skillroute/clients/edge/internal/clients"
	"github.com/opendesign-os/skillroute/clients/edge/internal/repositories"
)

const userKey = "ak_usr_"

var (
	ErrBrowser = errors.New("no browser could be opened")
	ErrRevoke  = errors.New("could not revoke the refresh token")
)

type CredentialOptions struct {
	Identity clients.IdentityOptions
	Store    *repositories.Credentials
}

type Credentials struct {
	identity clients.IdentityOptions
	store    *repositories.Credentials
}

type LoginOptions struct {
	Device bool
	Open   func(url string) error
	Show   func(*oauth2.DeviceAuthResponse) error
}

func NewCredentials(options CredentialOptions) *Credentials {
	return &Credentials{identity: options.Identity, store: options.Store}
}

func (c *Credentials) Login(ctx context.Context, options LoginOptions) error {
	identity, err := clients.Discover(ctx, c.identity)
	if err != nil {
		return err
	}
	var token *oauth2.Token
	if !options.Device {
		token, err = identity.Login(ctx, func(url string) error {
			if err := options.Open(url); err != nil && identity.DeviceFlow() {
				return fmt.Errorf("%w: %w", ErrBrowser, err)
			}
			return nil
		})
	}
	if options.Device || errors.Is(err, ErrBrowser) {
		token, err = identity.Device(ctx, options.Show)
	}
	if err != nil {
		return err
	}
	return c.save(ctx, &repositories.Credential{Issuer: identity.Issuer(), Token: *token})
}

func (c *Credentials) Store(ctx context.Context, key string) error {
	if !strings.HasPrefix(key, userKey) {
		return fmt.Errorf("expected a user API key starting with %s, created under account settings in the console", userKey)
	}
	return c.save(ctx, &repositories.Credential{Token: oauth2.Token{AccessToken: key, TokenType: "Bearer"}})
}

func (c *Credentials) save(ctx context.Context, credential *repositories.Credential) error {
	unlock, err := c.store.Lock(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return c.store.Save(credential)
}

func (c *Credentials) Logout(ctx context.Context) error {
	unlock, err := c.store.Lock(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	saved, err := c.store.Load()
	if err != nil {
		return err
	}
	var revoked error
	if saved != nil && saved.Issuer != "" {
		revoked = c.revoke(ctx, saved)
	}
	if err := c.store.Delete(); err != nil {
		return err
	}
	if revoked != nil {
		return fmt.Errorf("%w: %w", ErrRevoke, revoked)
	}
	return nil
}

func (c *Credentials) Source(ctx context.Context) (oauth2.TokenSource, error) {
	saved, err := c.store.Load()
	if err != nil {
		return nil, fmt.Errorf("read credentials: %w", err)
	}
	if saved == nil {
		return nil, fmt.Errorf("not logged in to %s, run edge login", c.identity.Server)
	}
	return oauth2.ReuseTokenSource(&saved.Token, refresher{ctx: ctx, credentials: c}), nil
}

func (c *Credentials) revoke(ctx context.Context, saved *repositories.Credential) error {
	identity, err := clients.Discover(ctx, c.identity)
	if err != nil {
		return err
	}
	if identity.Issuer() != saved.Issuer {
		return fmt.Errorf("the authorization server changed from %s to %s", saved.Issuer, identity.Issuer())
	}
	return identity.Revoke(ctx, &saved.Token)
}

func (c *Credentials) refresh(ctx context.Context) (*oauth2.Token, error) {
	unlock, err := c.store.Lock(ctx)
	if err != nil {
		return nil, err
	}
	defer unlock()
	saved, err := c.store.Load()
	switch {
	case err != nil:
		return nil, err
	case saved == nil:
		return nil, fmt.Errorf("not logged in to %s, run edge login", c.identity.Server)
	case saved.Valid():
		return &saved.Token, nil
	case saved.RefreshToken == "":
		return nil, fmt.Errorf("the login to %s expired, run edge login", c.identity.Server)
	}
	ctx = context.WithoutCancel(ctx)
	identity, err := clients.Discover(ctx, c.identity)
	if err != nil {
		return nil, err
	}
	if identity.Issuer() != saved.Issuer {
		if err := c.store.Delete(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("the authorization server of %s changed from %s to %s, run edge login", c.identity.Server, saved.Issuer, identity.Issuer())
	}
	token, err := identity.Refresh(ctx, saved.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh the access token, run edge login if this persists: %w", err)
	}
	return token, c.store.Save(&repositories.Credential{Issuer: saved.Issuer, Token: *token})
}

type refresher struct {
	ctx         context.Context
	credentials *Credentials
}

func (r refresher) Token() (*oauth2.Token, error) {
	return r.credentials.refresh(r.ctx)
}
