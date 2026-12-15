package clients

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

func Pack(directory string) ([]byte, error) {
	root, err := filepath.Abs(directory)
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
	archive, err := domain.Zip(entries)
	if err != nil {
		return nil, err
	}
	if len(archive) > domain.ArchiveLimit {
		return nil, fmt.Errorf("the zip of the directory exceeds %d MiB", domain.ArchiveLimit>>20)
	}
	return archive, nil
}

func read(directory string) ([]domain.Entry, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var entries []domain.Entry
	var total int64
	err = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}
		if domain.Ignored(path) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		metadata, err := root.Lstat(path)
		if err != nil {
			return err
		}
		mode := metadata.Mode()
		switch {
		case mode&fs.ModeSymlink != 0:
			return fmt.Errorf("symbolic links are not supported: %s", path)
		case mode.IsDir():
			return nil
		case !mode.IsRegular():
			return fmt.Errorf("special files are not supported: %s", path)
		}
		shared, err := linked(filepath.Join(directory, path), metadata)
		if err != nil {
			return err
		}
		if shared {
			return fmt.Errorf("hard links are not supported: %s", path)
		}
		if len(entries) == domain.ArchiveEntries {
			return fmt.Errorf("the directory has more than %d files", domain.ArchiveEntries)
		}
		data, err := root.ReadFile(path)
		if err != nil {
			return err
		}
		if total += int64(len(data)); total > domain.ArchiveLimit {
			return fmt.Errorf("files under the directory exceed %d MiB", domain.ArchiveLimit>>20)
		}
		entries = append(entries, domain.Entry{Path: path, Data: data})
		return nil
	})
	return entries, err
}

func Watch(ctx context.Context, directory string, quiet time.Duration, change func()) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	add := func(root string) error {
		return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case !entry.IsDir():
				return nil
			case path != root && domain.Ignored(entry.Name()):
				return filepath.SkipDir
			}
			return watcher.Add(path)
		})
	}
	if err := add(directory); err != nil {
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
			if metadata, err := os.Stat(event.Name); err == nil && metadata.IsDir() && event.Has(fsnotify.Create) {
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
