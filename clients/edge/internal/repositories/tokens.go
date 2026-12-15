package repositories

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

const keychain = "skillroute"

type Tokens struct {
	account string
}

func NewTokens(server string) *Tokens {
	return &Tokens{account: server}
}

func (t *Tokens) Load() (*oauth2.Token, error) {
	secret, err := keyring.Get(keychain, t.account)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var token oauth2.Token
	return &token, json.Unmarshal([]byte(secret), &token)
}

func (t *Tokens) Save(token *oauth2.Token) error {
	kept := &oauth2.Token{RefreshToken: token.RefreshToken}
	if kept.RefreshToken == "" {
		kept = &oauth2.Token{AccessToken: token.AccessToken, TokenType: token.TokenType, Expiry: token.Expiry}
	}
	data, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	return keyring.Set(keychain, t.account, string(data))
}

func (t *Tokens) Delete() error {
	err := keyring.Delete(keychain, t.account)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

func (t *Tokens) Keep(source oauth2.TokenSource, last string) oauth2.TokenSource {
	return &kept{source: source, tokens: t, last: last}
}

type kept struct {
	source oauth2.TokenSource
	tokens *Tokens
	mu     sync.Mutex
	last   string
}

func (k *kept) Token() (*oauth2.Token, error) {
	token, err := k.source.Token()
	if err != nil {
		return nil, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if token.RefreshToken != "" && token.RefreshToken != k.last && k.tokens.Save(token) == nil {
		k.last = token.RefreshToken
	}
	return token, nil
}
