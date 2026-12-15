package repositories

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const manifests = ".manifests"

type Cache struct {
	root string
}

func NewCache(dir, server string) (*Cache, error) {
	u, err := url.Parse(server)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("路由服务地址无效：%q", server)
	}
	root := filepath.Join(dir, strings.ReplaceAll(u.Host, ":", "_"))
	return &Cache{root: root}, os.MkdirAll(root, 0o700)
}

func (c *Cache) File(uri, version, name, digest string) (string, []byte, bool) {
	target, err := c.target(uri, version, name)
	if err != nil {
		return "", nil, false
	}
	data, err := os.ReadFile(target)
	if err != nil || skill.Digest(data) != digest {
		return target, nil, false
	}
	return target, data, true
}

func (c *Cache) Put(uri, version, name, digest string, data []byte) (string, error) {
	if skill.Digest(data) != digest {
		return "", fmt.Errorf("%s/%s 的 sha256 和清单不符", uri, name)
	}
	target, err := c.target(uri, version, name)
	if err != nil {
		return "", err
	}
	return target, write(target, data)
}

func (c *Cache) Manifest(uri, version string) ([]byte, bool) {
	file, err := c.manifest(uri, version)
	if err != nil {
		return nil, false
	}
	data, err := os.ReadFile(file)
	return data, err == nil
}

func (c *Cache) PutManifest(uri, version string, data []byte) error {
	file, err := c.manifest(uri, version)
	if err != nil {
		return err
	}
	return write(file, data)
}

func (c *Cache) Manifests() ([][]byte, error) {
	type found struct {
		at   time.Time
		data []byte
	}
	var all []found
	err := filepath.WalkDir(filepath.Join(c.root, manifests), func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".json" {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(file)
		all = append(all, found{at: info.ModTime(), data: data})
		return err
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	slices.SortStableFunc(all, func(a, b found) int { return a.at.Compare(b.at) })
	out := make([][]byte, len(all))
	for i, f := range all {
		out[i] = f.data
	}
	return out, err
}

func (c *Cache) Drop(uri, version string) error {
	dir, err := c.folder(uri, version)
	if err != nil {
		return err
	}
	file, _ := c.manifest(uri, version)
	_ = os.Remove(file)
	return os.RemoveAll(dir)
}

func (c *Cache) folder(uri, version string) (string, error) {
	path, err := skill.CheckPath(skill.Path(uri), map[string]struct{}{})
	if err != nil {
		return "", err
	}
	id := strings.TrimPrefix(version, "sha256:")
	if _, err := skill.CheckPath(id, map[string]struct{}{}); err != nil || strings.Contains(id, "/") {
		return "", fmt.Errorf("版本号无效：%q", version)
	}
	return filepath.Join(c.root, filepath.FromSlash(path), id), nil
}

func (c *Cache) target(uri, version, name string) (string, error) {
	dir, err := c.folder(uri, version)
	if err != nil {
		return "", err
	}
	clean, err := skill.CheckPath(name, map[string]struct{}{})
	if err != nil {
		return "", err
	}
	target := filepath.Join(dir, filepath.FromSlash(clean))
	if rel, err := filepath.Rel(dir, target); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("文件路径越出技能目录：%q", name)
	}
	return target, nil
}

func (c *Cache) manifest(uri, version string) (string, error) {
	dir, err := c.folder(uri, version)
	if err != nil {
		return "", err
	}
	rel, _ := filepath.Rel(c.root, dir)
	return filepath.Join(c.root, manifests, rel+".json"), nil
}

func write(target string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(target), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = temp.Write(data)
	if closed := temp.Close(); err == nil {
		err = closed
	}
	if err == nil {
		err = os.Rename(temp.Name(), target)
	}
	if err != nil {
		_ = os.Remove(temp.Name())
	}
	return err
}
