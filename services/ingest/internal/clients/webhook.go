package clients

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/locale"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

type signature struct {
	header string
	expect func(secret string, body []byte) string
}

var signatures = []signature{
	{header: "X-Hub-Signature-256", expect: func(secret string, body []byte) string {
		hash := hmac.New(sha256.New, []byte(secret))
		hash.Write(body)
		return "sha256=" + hex.EncodeToString(hash.Sum(nil))
	}},
	{header: "X-Gitlab-Token", expect: func(secret string, _ []byte) string { return secret }},
}

var addresses = []string{"clone_url", "ssh_url", "git_url", "html_url", "url", "git_http_url", "git_ssh_url", "http_url", "ssh_url_to_repo", "http_url_to_repo", "web_url", "homepage"}

type push struct {
	branch       string
	repositories map[string]bool
}

func (p push) Matches(location domain.Location) bool {
	return p.branch == location["ref"] && p.repositories[repository(location["repo"]).key()]
}

func (f *Fetcher) Verify(request domain.Webhook) (domain.Change, error) {
	if f.Secret == "" {
		return nil, domain.ErrSecret
	}
	if err := authenticate(f.Secret, request); err != nil {
		return nil, err
	}
	pushed, err := decode(request.Body)
	if err != nil {
		return nil, err
	}
	return pushed, nil
}

func authenticate(secret string, request domain.Webhook) error {
	for _, scheme := range signatures {
		if value := request.Header.Get(scheme.header); value != "" {
			if !hmac.Equal([]byte(value), []byte(scheme.expect(secret, request.Body))) {
				return domain.ErrSignature
			}
			return nil
		}
	}
	return domain.ErrUnsigned
}

func decode(body []byte) (push, error) {
	var payload struct {
		Ref        string         `json:"ref"`
		After      string         `json:"after"`
		Deleted    bool           `json:"deleted"`
		Repository map[string]any `json:"repository"`
		Project    map[string]any `json:"project"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return push{}, locale.Errorf("Webhook payload is not JSON: %v", err)
	}
	pushed := push{repositories: map[string]bool{}}
	branch, ok := strings.CutPrefix(payload.Ref, "refs/heads/")
	if !ok || payload.Deleted || strings.Trim(payload.After, "0") == "" {
		return pushed, nil
	}
	pushed.branch = branch
	for _, fields := range []map[string]any{payload.Repository, payload.Project} {
		for _, name := range addresses {
			if address, ok := fields[name].(string); ok && address != "" {
				pushed.repositories[repository(address).key()] = true
			}
		}
	}
	return pushed, nil
}
