package integrations

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

var (
	ErrSecret    = errors.New("没有配置 webhook 密钥")
	ErrSignature = errors.New("webhook 签名不匹配")
	ErrUnsigned  = errors.New("缺少 webhook 签名")
)

var addresses = []string{"clone_url", "ssh_url", "git_url", "html_url", "url", "git_http_url", "git_ssh_url", "http_url", "ssh_url_to_repo", "http_url_to_repo", "web_url", "homepage"}

type Push struct {
	Branch string
	Repos  map[string]bool
}

func (p Push) Matches(location value_objects.Location) bool {
	return p.Branch == location["ref"] && p.Repos[Key(location["repo"])]
}

func Verify(secret, signature, token string, body []byte) error {
	switch {
	case secret == "":
		return ErrSecret
	case signature != "":
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		if !hmac.Equal([]byte("sha256="+hex.EncodeToString(mac.Sum(nil))), []byte(signature)) {
			return ErrSignature
		}
	case token != "":
		if subtle.ConstantTimeCompare([]byte(token), []byte(secret)) != 1 {
			return ErrSignature
		}
	default:
		return ErrUnsigned
	}
	return nil
}

func ParsePush(body []byte) (Push, bool, error) {
	var p struct {
		Ref        string         `json:"ref"`
		After      string         `json:"after"`
		Deleted    bool           `json:"deleted"`
		Repository map[string]any `json:"repository"`
		Project    map[string]any `json:"project"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		return Push{}, false, fmt.Errorf("webhook 内容不是 JSON：%w", err)
	}
	branch, ok := strings.CutPrefix(p.Ref, "refs/heads/")
	if !ok || p.Deleted || strings.Trim(p.After, "0") == "" {
		return Push{}, false, nil
	}
	push := Push{Branch: branch, Repos: map[string]bool{}}
	for _, fields := range []map[string]any{p.Repository, p.Project} {
		for _, name := range addresses {
			if address, ok := fields[name].(string); ok && address != "" {
				push.Repos[Key(address)] = true
			}
		}
	}
	return push, true, nil
}
