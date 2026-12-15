package repositories

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/flock"

	"github.com/opendesign-os/skillroute/packages/go/disk"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	manifests = ".manifests"
	readable  = 0o444
	sealed    = 0o555
	writable  = 0o700
)

type Key struct {
	URI     string
	Version string
}

type CacheOptions struct {
	Directory string
	Server    string
}

type Cache struct {
	root string
	lock string
}

func NewCache(options CacheOptions) (*Cache, error) {
	address, err := url.Parse(options.Server)
	if err != nil || address.Host == "" {
		return nil, fmt.Errorf("invalid server URL %q", options.Server)
	}
	root := filepath.Join(options.Directory, strings.ReplaceAll(address.Host, ":", "_"))
	return &Cache{root: root, lock: root + ".lock"}, os.MkdirAll(root, writable)
}

func (c *Cache) File(key Key, file skill.File) (string, []byte, bool) {
	directory, err := c.folder(key)
	if err != nil {
		return "", nil, false
	}
	target, err := place(directory, file)
	if err != nil {
		return "", nil, false
	}
	data, err := os.ReadFile(target)
	if err != nil || skill.Digest(data) != file.Digest {
		return target, nil, false
	}
	return target, data, true
}

func (c *Cache) Put(ctx context.Context, key Key, file skill.File, data []byte) (string, error) {
	if skill.Digest(data) != file.Digest {
		return "", fmt.Errorf("sha256 of %s/%s does not match the manifest", key.URI, file.Path)
	}
	directory, err := c.folder(key)
	if err != nil {
		return "", err
	}
	target, err := place(directory, file)
	if err != nil {
		return "", err
	}
	unlock, err := acquire(ctx, c.lock)
	if err != nil {
		return "", err
	}
	defer unlock()
	if err := os.MkdirAll(filepath.Dir(directory), writable); err != nil {
		return "", err
	}
	if err := chmod(directory, writable); err != nil {
		return "", err
	}
	err = os.MkdirAll(filepath.Dir(target), writable)
	if err == nil {
		err = disk.Write(target, data, readable)
	}
	return target, errors.Join(err, chmod(directory, sealed))
}

func (c *Cache) Manifest(key Key) ([]byte, bool) {
	file, err := c.manifest(key)
	if err != nil {
		return nil, false
	}
	data, err := os.ReadFile(file)
	return data, err == nil
}

func (c *Cache) PutManifest(ctx context.Context, key Key, data []byte) error {
	file, err := c.manifest(key)
	if err != nil {
		return err
	}
	unlock, err := acquire(ctx, c.lock)
	if err != nil {
		return err
	}
	defer unlock()
	if err := os.MkdirAll(filepath.Dir(file), writable); err != nil {
		return err
	}
	return disk.Write(file, data, readable)
}

func (c *Cache) Manifests() ([][]byte, error) {
	type found struct {
		at   time.Time
		data []byte
	}
	root, err := os.OpenRoot(filepath.Join(c.root, manifests))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	files := root.FS()
	var all []found
	err = fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(name) != ".json" {
			return err
		}
		metadata, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := fs.ReadFile(files, name)
		all = append(all, found{at: metadata.ModTime(), data: data})
		return err
	})
	slices.SortStableFunc(all, func(first, second found) int { return first.at.Compare(second.at) })
	out := make([][]byte, len(all))
	for i, item := range all {
		out[i] = item.data
	}
	return out, err
}

func (c *Cache) Drop(ctx context.Context, key Key) error {
	directory, err := c.folder(key)
	if err != nil {
		return err
	}
	file, err := c.manifest(key)
	if err != nil {
		return err
	}
	unlock, err := acquire(ctx, c.lock)
	if err != nil {
		return err
	}
	defer unlock()
	if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return purge(directory)
}

func (c *Cache) Purge(ctx context.Context) error {
	unlock, err := acquire(ctx, c.lock)
	if err != nil {
		return err
	}
	err = purge(c.root)
	unlock()
	if err != nil {
		return err
	}
	if err := os.Remove(c.lock); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (c *Cache) folder(key Key) (string, error) {
	if _, _, err := skill.Split(key.URI); err != nil {
		return "", err
	}
	name := strings.TrimPrefix(key.Version, "sha256:")
	if _, err := skill.CheckPath(name); err != nil || strings.Contains(name, "/") {
		return "", fmt.Errorf("invalid version %q", key.Version)
	}
	return filepath.Join(c.root, filepath.FromSlash(skill.Path(key.URI)), name), nil
}

func (c *Cache) manifest(key Key) (string, error) {
	directory, err := c.folder(key)
	if err != nil {
		return "", err
	}
	relative, _ := filepath.Rel(c.root, directory)
	return filepath.Join(c.root, manifests, relative+".json"), nil
}

func place(directory string, file skill.File) (string, error) {
	clean, err := skill.CheckPath(file.Path)
	if err != nil {
		return "", err
	}
	target := filepath.Join(directory, filepath.FromSlash(clean))
	if relative, err := filepath.Rel(directory, target); err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file path escapes the skill directory: %q", file.Path)
	}
	return target, nil
}

func acquire(ctx context.Context, name string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(name), writable); err != nil {
		return nil, err
	}
	lock := flock.New(name)
	if _, err := lock.TryLockContext(ctx, 50*time.Millisecond); err != nil {
		return nil, fmt.Errorf("wait for lock %s: %w", name, err)
	}
	return func() { _ = lock.Unlock() }, nil
}

func chmod(directory string, mode fs.FileMode) error {
	root, err := os.OpenRoot(directory)
	if err == nil {
		err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return err
			}
			return root.Chmod(filepath.FromSlash(name), mode)
		})
		err = errors.Join(err, root.Close())
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func purge(directory string) error {
	if err := chmod(directory, writable); err != nil {
		return err
	}
	return os.RemoveAll(directory)
}
