package tests

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/integrations"
)

var tree = map[string]string{
	"README.md":                         "repo",
	"skills/pdf-extract/SKILL.md":       "---\nname: pdf-extract\n---\n",
	"skills/pdf-extract/scripts/run.py": "print('x')\n",
	"skills/other/SKILL.md":             "---\nname: other\n---\n",
	"skills-old/pdf-extract/SKILL.md":   "old",
	"docs/表格.md":                        "中文路径",
}

func paths(snapshot integrations.Snapshot) []string {
	var out []string
	for _, e := range snapshot.Entries {
		out = append(out, e.Path)
	}
	slices.Sort(out)
	return out
}

func TestFetchReadsOnlyTheDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "repo")
	head := repository(t, dir, tree)
	fetcher := integrations.NewFetcher(integrations.Git{Protocols: []string{"file"}})
	ctx := context.Background()
	snapshot, err := fetcher.Fetch(ctx, address(dir), "main", "skills")
	require.NoError(t, err)
	assert.Equal(t, head, snapshot.Commit)
	assert.Equal(t, []string{"other/SKILL.md", "pdf-extract/SKILL.md", "pdf-extract/scripts/run.py"}, paths(snapshot))
	one, err := fetcher.Fetch(ctx, address(dir), "main", "skills/pdf-extract")
	require.NoError(t, err)
	assert.Equal(t, []string{"SKILL.md", "scripts/run.py"}, paths(one))
	root, err := fetcher.Fetch(ctx, address(dir), "main", "")
	require.NoError(t, err)
	assert.Len(t, root.Entries, len(tree))
	_, err = fetcher.Fetch(ctx, address(dir), "main", "missing")
	assert.Error(t, err)
	_, err = fetcher.Fetch(ctx, address(dir), "nope", "skills")
	assert.Error(t, err)
}

func TestFetchRejectsLinksAndDisallowedProtocols(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "repo")
	repository(t, dir, tree)
	run(t, dir, "update-index", "--add", "--cacheinfo", "120000,"+run(t, dir, "hash-object", "-w", "README.md")+",skills/pdf-extract/link")
	run(t, dir, "commit", "-qm", "link")
	_, err := integrations.NewFetcher(integrations.Git{Protocols: []string{"file"}}).Fetch(context.Background(), address(dir), "main", "skills")
	assert.ErrorContains(t, err, "软链接")
	_, err = integrations.NewFetcher(integrations.Git{}).Fetch(context.Background(), address(dir), "main", "skills")
	assert.Error(t, err, "file:// is not allowed by default")
}

func TestFetchStopsAtTheSizeLimit(t *testing.T) {
	big := make([]byte, 3<<20)
	for i := range big {
		big[i] = byte(i*7919 + i/13)
	}
	dir := filepath.Join(t.TempDir(), "repo")
	repository(t, dir, map[string]string{"skills/a/SKILL.md": "x", "skills/a/big.bin": string(big)})
	fetcher := integrations.NewFetcher(integrations.Git{Protocols: []string{"file"}, Limit: 1 << 20})
	_, err := fetcher.Fetch(context.Background(), address(dir), "main", "skills")
	assert.ErrorContains(t, err, "超过")
}

func TestRepositoryRules(t *testing.T) {
	names := map[[2]string]string{
		{"https://github.com/acme/skills.git", "skills/pdf"}: "pdf",
		{"https://github.com/acme/pdf-extract.git", ""}:      "pdf-extract",
		{"git@github.com:acme/notes.git", ""}:                "notes",
		{"https://git.example.com/acme/tools/", ""}:          "tools",
	}
	for in, want := range names {
		assert.Equal(t, want, integrations.Name(in[0], in[1]), in)
	}
	for _, address := range []string{"https://GitHub.com/acme/skills.git", "git@github.com:acme/skills.git", "ssh://git@github.com/acme/skills", "github.com/acme/skills/"} {
		assert.Equal(t, "github.com/acme/skills", integrations.Key(address), address)
	}
	fetcher := integrations.NewFetcher(integrations.Git{Repos: map[string][]string{
		"acme":     {"https://github.com/acme"},
		"platform": {"git@git.example.com:platform/skills.git"},
		"*":        {"github.com/public-skills"},
	}})
	allowed := map[[2]string]bool{
		{"acme/billing", "git@github.com:acme/skills.git"}:           true,
		{"acme", "https://github.com/acme2/skills"}:                  false,
		{"zeta", "https://github.com/acme/skills"}:                   false,
		{"platform/pdf", "https://git.example.com/platform/skills"}:  true,
		{"platform/pdf", "https://git.example.com/platform/private"}: false,
		{"alice", "https://github.com/public-skills/notes.git"}:      true,
		{"alice", "https://github.com/public-skills-evil/notes.git"}: false,
	}
	for in, want := range allowed {
		assert.Equal(t, want, fetcher.Allows(in[0], in[1]), in)
	}
	assert.False(t, integrations.NewFetcher(integrations.Git{}).Allows("acme", "https://github.com/acme/skills"), "nothing is allowed without rules")
	for _, ok := range []string{"https://github.com/acme/skills.git", "git@github.com:acme/skills.git", "ssh://git@github.com/acme/skills"} {
		assert.NoError(t, integrations.Check(ok), ok)
	}
	for _, bad := range []string{"", "-uhttps://x", "https://x y", "https://oauth2:glpat-secret@gitlab.com/acme/skills.git", "https://token@github.com/acme/skills", "ssh://git:secret@github.com/acme/skills"} {
		assert.Error(t, integrations.Check(bad), bad)
	}
}

func TestWebhookPayloads(t *testing.T) {
	body := []byte(`{"ref":"refs/heads/main","after":"abc","repository":{"clone_url":"https://GitHub.com/acme/skills.git","html_url":"https://github.com/acme/skills"}}`)
	mac := hmac.New(sha256.New, []byte("s3cret"))
	mac.Write(body)
	assert.NoError(t, integrations.Verify("s3cret", "sha256="+hex.EncodeToString(mac.Sum(nil)), "", body))
	assert.ErrorIs(t, integrations.Verify("s3cret", "sha256=00", "", body), integrations.ErrSignature)
	assert.NoError(t, integrations.Verify("s3cret", "", "s3cret", body))
	assert.ErrorIs(t, integrations.Verify("s3cret", "", "", body), integrations.ErrUnsigned)
	assert.ErrorIs(t, integrations.Verify("", "x", "", body), integrations.ErrSecret)
	push, ok, err := integrations.ParsePush(body)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "main", push.Branch)
	assert.True(t, push.Repos["github.com/acme/skills"])
	_, ok, err = integrations.ParsePush([]byte(`{"ref":"refs/heads/main","after":"0000000000000000000000000000000000000000","deleted":true}`))
	assert.NoError(t, err)
	assert.False(t, ok, "deleted branches are ignored")
	_, ok, _ = integrations.ParsePush([]byte(`{"ref":"refs/tags/v1","after":"abc"}`))
	assert.False(t, ok, "tags are ignored")
	_, _, err = integrations.ParsePush([]byte("not json"))
	assert.Error(t, err)
}

type issuer struct {
	server *httptest.Server
	key    *rsa.PrivateKey
}

func newIssuer(t *testing.T) *issuer {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	p := &issuer{key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": p.server.URL, "jwks_uri": p.server.URL + "/keys", "authorization_endpoint": p.server.URL + "/authorize",
			"token_endpoint": p.server.URL + "/token", "id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	p.server = httptest.NewServer(mux)
	t.Cleanup(p.server.Close)
	return p
}

func (p *issuer) token(t *testing.T, claims map[string]any) string {
	base := map[string]any{"iss": p.server.URL, "aud": "ingest", "sub": "u1", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix()}
	for k, v := range claims {
		base[k] = v
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: p.key, KeyID: "k1"}}, (&jose.SignerOptions{}).WithType("JWT"))
	require.NoError(t, err)
	payload, _ := json.Marshal(base)
	signed, err := signer.Sign(payload)
	require.NoError(t, err)
	raw, err := signed.CompactSerialize()
	require.NoError(t, err)
	return raw
}

func TestIdentityMapsGroups(t *testing.T) {
	p := newIssuer(t)
	ctx := context.Background()
	v, err := integrations.NewVerifier(ctx, integrations.Identity{Issuer: p.server.URL, Audience: "ingest", Roles: map[string][]string{
		"acme-billing":    {"team:acme/billing"},
		"platform-review": {"reviewer", "org:platform"},
		"operators":       {"admin:*"},
	}})
	require.NoError(t, err)
	caller, err := v.Verify(ctx, p.token(t, map[string]any{"preferred_username": "alice", "groups": []string{"acme-billing", "platform-review", "unknown"}}))
	require.NoError(t, err)
	assert.Equal(t, "alice", caller.User)
	assert.True(t, caller.Reviewer)
	assert.Equal(t, []string{"acme/billing"}, caller.Teams)
	assert.Equal(t, []string{"acme", "platform"}, caller.Orgs)
	assert.Empty(t, caller.Admins)
	root, err := v.Verify(ctx, p.token(t, map[string]any{"preferred_username": "ops", "groups": "operators"}))
	require.NoError(t, err)
	assert.Equal(t, []string{"*"}, root.Admins)
	for name, claims := range map[string]map[string]any{
		"audience": {"preferred_username": "alice", "aud": "other"},
		"expired":  {"preferred_username": "alice", "exp": time.Now().Add(-time.Hour).Unix()},
		"no user":  nil,
	} {
		_, err := v.Verify(ctx, p.token(t, claims))
		assert.Error(t, err, name)
	}
	_, err = v.Verify(ctx, "not-a-token")
	assert.Error(t, err)
	_, err = integrations.NewVerifier(ctx, integrations.Identity{Issuer: p.server.URL, Roles: map[string][]string{"g": {"owner:acme"}}})
	assert.Error(t, err, "unknown roles are rejected")
	_, err = integrations.NewVerifier(ctx, integrations.Identity{})
	assert.Error(t, err, "an issuer is required")
}
