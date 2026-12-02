package app

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
)

const (
	entryLimit = 10000
	sizeLimit  = 256 << 20
)

var skipped = []string{".git", ".DS_Store", "Thumbs.db", "desktop.ini"}

func Pack(dir string) ([]byte, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	entries, err := read(root)
	if err != nil {
		return nil, err
	}
	if domain.Rooted(entries) {
		for i := range entries {
			entries[i].Path = filepath.Base(root) + "/" + entries[i].Path
		}
	}
	return domain.Zip(entries)
}

func read(dir string) ([]domain.Entry, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var entries []domain.Entry
	var total int64
	err = fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || rel == "." {
			return err
		}
		if slices.Contains(skipped, d.Name()) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		info, err := root.Lstat(rel)
		if err != nil {
			return err
		}
		mode := info.Mode()
		switch {
		case mode&fs.ModeSymlink != 0:
			return fmt.Errorf("不支持软链接：%s", rel)
		case mode.IsDir():
			return nil
		case !mode.IsRegular():
			return fmt.Errorf("不支持特殊文件：%s", rel)
		}
		shared, err := linked(filepath.Join(dir, rel), info)
		if err != nil {
			return err
		}
		if shared {
			return fmt.Errorf("不支持硬链接：%s", rel)
		}
		if len(entries) == entryLimit {
			return fmt.Errorf("目录下超过 %d 个文件", entryLimit)
		}
		data, err := root.ReadFile(rel)
		if err != nil {
			return err
		}
		if total += int64(len(data)); total > sizeLimit {
			return fmt.Errorf("目录下的文件超过 %d MiB", sizeLimit>>20)
		}
		entries = append(entries, domain.Entry{Path: rel, Data: data})
		return nil
	})
	return entries, err
}

func Watch(ctx context.Context, dir string, quiet time.Duration, change func()) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	add := func(root string) error {
		return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case !d.IsDir():
				return nil
			case path != root && slices.Contains(skipped, d.Name()):
				return filepath.SkipDir
			}
			return watcher.Add(path)
		})
	}
	if err := add(dir); err != nil {
		return err
	}
	settled := time.NewTimer(quiet)
	settled.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if info, err := os.Stat(event.Name); err == nil && info.IsDir() && event.Has(fsnotify.Create) {
				_ = add(event.Name)
			}
			settled.Reset(quiet)
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			return err
		case <-settled.C:
			change()
		}
	}
}
