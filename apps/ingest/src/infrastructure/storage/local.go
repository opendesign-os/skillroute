package storage

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/fsnotify/fsnotify"

	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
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
	entries, err := Read(root)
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

func Read(root string) ([]value_objects.Entry, error) {
	var entries []value_objects.Entry
	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == root {
			return err
		}
		if slices.Contains(skipped, d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		info, err := os.Lstat(path)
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
		count, err := links(path, info)
		if err != nil {
			return err
		}
		if count > 1 {
			return fmt.Errorf("不支持硬链接：%s", rel)
		}
		if len(entries) == entryLimit {
			return fmt.Errorf("目录下超过 %d 个文件", entryLimit)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if total += int64(len(data)); total > sizeLimit {
			return fmt.Errorf("目录下的文件超过 %d MiB", sizeLimit>>20)
		}
		entries = append(entries, value_objects.Entry{Path: rel, Data: data})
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
