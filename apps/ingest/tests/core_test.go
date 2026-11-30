package tests

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/core"
)

func TestConfigDefaults(t *testing.T) {
	c, err := core.Load("ingest.yaml")
	require.NoError(t, err, "a missing default file means defaults")
	assert.Equal(t, "127.0.0.1:8200", c.Listen)
	assert.Equal(t, "local", c.User)
	assert.Empty(t, c.Database, "the embedded Postgres is the default")
	assert.Contains(t, c.Storage, "file:///")
	assert.Contains(t, c.Domains, "finance")
	assert.Equal(t, 7*24*time.Hour, c.Grace)
	assert.Nil(t, c.Identity, "no identity provider means personal mode")
}

func TestConfigFile(t *testing.T) {
	t.Setenv("INGEST_TEST_SECRET", "s3cret")
	path := filepath.Join(t.TempDir(), "ingest.yaml")
	require.NoError(t, os.WriteFile(path, []byte(`listen: 0.0.0.0:8200
database: postgres://ingest@db/ingest
storage: s3://skills?endpoint=http://minio:9000&use_path_style=true
encoder: http://encoder:8100
model: qwen-plus
webhook: ${INGEST_TEST_SECRET}
identity:
  issuer: https://id.example.com
  roles:
    platform-review: [reviewer]
git:
  timeout: 2m
  repos:
    acme: [github.com/acme]
`), 0o644))
	c, err := core.Load(path)
	require.NoError(t, err)
	assert.Equal(t, "s3cret", c.Webhook, "environment variables are expanded")
	assert.Equal(t, 2*time.Minute, c.Git.Timeout)
	assert.Equal(t, []string{"github.com/acme"}, c.Git.Repos["acme"])
	assert.Equal(t, []string{"reviewer"}, c.Identity.Roles["platform-review"])
	require.NoError(t, os.WriteFile(path, []byte("lisen: x\n"), 0o644))
	_, err = core.Load(path)
	assert.Error(t, err, "unknown fields are typos")
	_, err = core.Load(filepath.Join(t.TempDir(), "missing.yaml"))
	assert.Error(t, err, "an explicit file must exist")
	require.NoError(t, os.WriteFile(path, []byte("user: Alice\n"), 0o644))
	_, err = core.Load(path)
	assert.Error(t, err, "the personal user must be a valid owner")
}

func TestOpenAPIMatchesTheContract(t *testing.T) {
	spec, err := core.Contract()
	require.NoError(t, err)
	stored, err := os.ReadFile("../docs/openapi.json")
	require.NoError(t, err)
	var want, got any
	require.NoError(t, json.Unmarshal(stored, &want))
	require.NoError(t, json.Unmarshal(spec, &got))
	assert.Equal(t, want, got, "docs/openapi.json 与代码不一致：运行 go run . openapi > docs/openapi.json 重新生成")
	assert.False(t, bytes.Contains(spec, []byte(`"$schema"`)))
}
