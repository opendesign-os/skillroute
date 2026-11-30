package tests

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/storage"
)

const digest = "sha256:3fa1e9c1b2d4000000000000000000000000000000000000000000000000e9"

func write(t *testing.T, root string, files map[string]string) {
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	}
}

func TestContentLayer(t *testing.T) {
	assert.Equal(t, "o/acme/blobs/sha256/3f/3fa1e9c1b2d4000000000000000000000000000000000000000000000000e9", storage.Blob("acme", digest))
	assert.Equal(t, "o/acme/manifests/sha256/3f/3fa1e9c1b2d4000000000000000000000000000000000000000000000000e9", storage.Manifest("acme", digest))
	ctx := context.Background()
	for _, location := range []string{"mem://", folder(t.TempDir())} {
		content, err := storage.Open(ctx, location)
		require.NoError(t, err, location)
		data := []byte(skillMD("notes", "# notes\n"))
		file := value_objects.File{Path: value_objects.SkillFile, Digest: value_objects.Digest(data), Size: int64(len(data))}
		key := storage.Blob("acme", file.Digest)
		require.NoError(t, content.Put(ctx, key, data))
		require.NoError(t, content.Ensure(ctx, key, data))
		loaded, err := content.Load(ctx, "skill://acme/notes", []value_objects.File{file})
		require.NoError(t, err)
		assert.Equal(t, "notes", loaded.Document.Name)
		require.NoError(t, content.Put(ctx, key, []byte("tampered")))
		_, err = content.Load(ctx, "skill://acme/notes", []value_objects.File{file})
		assert.ErrorIs(t, err, storage.ErrBroken)
		require.NoError(t, content.Delete(ctx, key))
		require.NoError(t, content.Delete(ctx, key), "deleting twice is fine")
		_, err = content.Load(ctx, "skill://acme/notes", []value_objects.File{file})
		assert.ErrorIs(t, err, storage.ErrBroken)
		require.NoError(t, content.Close())
	}
}

func folder(dir string) string {
	return address(dir) + "?create_dir=true&no_tmp_dir=true&metadata=skip"
}

func TestPackLocalDirectories(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"notes/SKILL.md": "x", "notes/scripts/run.py": "y", ".git/HEAD": "ref", "notes/.DS_Store": "junk"})
	entries, err := storage.Read(root)
	require.NoError(t, err)
	var got []string
	for _, e := range entries {
		got = append(got, e.Path)
	}
	assert.Equal(t, []string{"notes/SKILL.md", "notes/scripts/run.py"}, got)
	single := filepath.Join(root, "notes")
	archive, err := storage.Pack(single)
	require.NoError(t, err)
	unpacked, err := domain.Unzip(archive)
	require.NoError(t, err)
	assert.Equal(t, "notes/SKILL.md", unpacked[0].Path, "a single skill keeps its directory name")
}

func TestReadRejectsLinks(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"notes/SKILL.md": "x"})
	outside := filepath.Join(t.TempDir(), "secret")
	write(t, filepath.Dir(outside), map[string]string{"secret": "token"})
	if err := os.Link(outside, filepath.Join(root, "notes", "secret")); err != nil {
		t.Skipf("不能创建硬链接：%v", err)
	}
	_, err := storage.Read(root)
	assert.ErrorContains(t, err, "硬链接")
	require.NoError(t, os.Remove(filepath.Join(root, "notes", "secret")))
	if err := os.Symlink(outside, filepath.Join(root, "notes", "link")); err != nil {
		t.Skipf("不能创建软链接：%v", err)
	}
	_, err = storage.Read(root)
	assert.ErrorContains(t, err, "软链接")
}

func TestWatch(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"notes/SKILL.md": "x"})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var changes atomic.Int32
	done := make(chan error, 1)
	go func() { done <- storage.Watch(ctx, root, 300*time.Millisecond, func() { changes.Add(1) }) }()
	time.Sleep(100 * time.Millisecond)
	write(t, root, map[string]string{"notes/SKILL.md": "changed content", "notes/references/new.md": "added"})
	require.Eventually(t, func() bool { return changes.Load() >= 1 }, 5*time.Second, 10*time.Millisecond)
	time.Sleep(time.Second)
	assert.Equal(t, int32(1), changes.Load(), "a burst of changes settles into one")
	cancel()
	assert.NoError(t, <-done)
}
