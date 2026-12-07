package repositories

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opendesign-os/skillroute/libs/go/skill"
)

func TestCache(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir, "http://127.0.0.1:8300")
	if err != nil {
		t.Fatal(err)
	}
	root, version := "skill://acme/billing/refunds", "sha256:abc123"
	data := []byte("echo refund\n")
	digest := skill.Digest(data)
	path, err := cache.Put(root, version, "scripts/run.sh", digest, data)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "127.0.0.1_8300", "acme", "billing", "refunds", "abc123", "scripts", "run.sh")
	if path != want {
		t.Fatalf("path = %s, want %s", path, want)
	}
	if got, read, ok := cache.File(root, version, "scripts/run.sh", digest); !ok || got != want || string(read) != string(data) {
		t.Fatalf("File = %s %q %v", got, read, ok)
	}
	if err := os.WriteFile(want, []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := cache.File(root, version, "scripts/run.sh", digest); ok {
		t.Fatal("a file whose sha256 no longer matches must not be served")
	}
	if _, err := cache.Put(root, version, "scripts/run.sh", digest, []byte("other")); err == nil {
		t.Fatal("content that does not match the digest must be rejected")
	}
	for _, name := range []string{"../escape.sh", "/etc/passwd", `scripts\run.sh`, "a/../../b"} {
		if _, err := cache.Put(root, version, name, skill.Digest([]byte("x")), []byte("x")); err == nil {
			t.Errorf("%q should be rejected", name)
		}
	}
	if _, err := cache.Put("skill://acme/../escape", version, "SKILL.md", skill.Digest([]byte("x")), []byte("x")); err == nil {
		t.Error("a skill path with .. should be rejected")
	}
	if err := cache.PutManifest(root, version, []byte(`{"uri":"`+root+`"}`)); err != nil {
		t.Fatal(err)
	}
	if manifests, err := cache.Manifests(); err != nil || len(manifests) != 1 {
		t.Fatalf("Manifests = %d %v", len(manifests), err)
	}
	if err := cache.Drop(root, version); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(want); !os.IsNotExist(err) {
		t.Fatalf("dropped version still on disk: %v", err)
	}
	if manifests, _ := cache.Manifests(); len(manifests) != 0 {
		t.Fatal("dropped manifest still listed")
	}
}
