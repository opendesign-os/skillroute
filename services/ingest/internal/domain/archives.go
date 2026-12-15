package domain

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

type Archive struct{}

func (a Archive) Kind() string {
	return "zip"
}

func (a Archive) Read(_ context.Context, request Request) (Snapshot, error) {
	entries, err := unzip(request.Body)
	return Snapshot{Origin: Origin{Kind: a.Kind()}, Entries: entries}, err
}

func unzip(data []byte) ([]Entry, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, locale.Errorf("Not a valid zip: %v", err)
	}
	var entries []Entry
	var total int64
	for _, file := range reader.File {
		name := file.Name
		mode := file.Mode()
		switch {
		case Ignored(name):
			continue
		case mode.IsDir() || strings.HasSuffix(name, "/"):
			continue
		case mode&fs.ModeSymlink != 0:
			return nil, locale.Errorf("Symbolic links are not supported: %s", name)
		case !mode.IsRegular():
			return nil, locale.Errorf("Special files are not supported: %s", name)
		case file.Flags&0x1 != 0:
			return nil, locale.Errorf("Encrypted files are not supported: %s", name)
		case len(entries) == ArchiveEntries:
			return nil, locale.Errorf("The zip has more than %d files", ArchiveEntries)
		}
		body, err := file.Open()
		if err != nil {
			return nil, locale.Errorf("Failed to read %s: %v", name, err)
		}
		content, err := io.ReadAll(io.LimitReader(body, ArchiveLimit-total+1))
		_ = body.Close()
		if err != nil {
			return nil, locale.Errorf("Failed to read %s: %v", name, err)
		}
		total += int64(len(content))
		if total > ArchiveLimit {
			return nil, locale.Errorf("The zip expands to more than %d MiB", ArchiveLimit>>20)
		}
		entries = append(entries, Entry{Path: name, Data: content})
	}
	return entries, nil
}
