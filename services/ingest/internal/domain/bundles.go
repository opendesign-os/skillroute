package domain

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

func Discover(entries []Entry, root string) []Bundle {
	if Rooted(entries) {
		return []Bundle{{Dir: root, Entries: entries}}
	}
	groups := map[string][]Entry{}
	for _, e := range entries {
		if dir, rest, ok := strings.Cut(e.Path, "/"); ok {
			groups[dir] = append(groups[dir], Entry{Path: rest, Data: e.Data})
		}
	}
	var bundles []Bundle
	for _, dir := range slices.Sorted(maps.Keys(groups)) {
		if Rooted(groups[dir]) {
			bundles = append(bundles, Bundle{Dir: dir, Entries: groups[dir]})
		}
	}
	return bundles
}

func Rooted(entries []Entry) bool {
	return slices.ContainsFunc(entries, func(e Entry) bool { return e.Path == skill.Filename })
}

func problem(field, message string) Finding {
	return Finding{Severity: Error, Field: field, Message: message}
}

func Inspect(b Bundle) (Content, error) {
	var findings []Finding
	if len(b.Entries) > FileLimit {
		findings = append(findings, problem("files", fmt.Sprintf("技能有 %d 个文件，最多 %d 个", len(b.Entries), FileLimit)))
	}
	seen := map[string]struct{}{}
	content := Content{Data: map[string][]byte{}}
	var total int64
	for _, e := range b.Entries {
		p, err := skill.CheckPath(e.Path, seen)
		if err != nil {
			findings = append(findings, problem("path", err.Error()))
			continue
		}
		if p != skill.Filename && skill.Fold(path.Base(p)) == skill.Fold(skill.Filename) {
			findings = append(findings, problem("path", fmt.Sprintf("不支持嵌套技能：%s", p)))
		}
		total += int64(len(e.Data))
		content.Files = append(content.Files, skill.File{Path: p, Digest: skill.Digest(e.Data), Size: int64(len(e.Data))})
		content.Data[p] = e.Data
	}
	if total > SizeLimit {
		findings = append(findings, problem("files", fmt.Sprintf("技能共 %d 字节，最多 %d 字节（16 MiB）", total, SizeLimit)))
	}
	document, ok := content.Data[skill.Filename]
	switch {
	case !ok:
		findings = append(findings, problem(skill.Filename, "缺少 SKILL.md"))
	case !utf8.Valid(document):
		findings = append(findings, problem(skill.Filename, "SKILL.md 必须是 UTF-8 编码"))
	default:
		doc, more := Parse(document, b.Dir)
		findings = append(findings, more...)
		content.Document = doc
	}
	if raw, ok := content.Data[ScriptsFile]; ok {
		scripts, more := ParseScripts(raw, func(p string) bool { _, ok := content.Data[p]; return ok })
		findings = append(findings, more...)
		content.Scripts = scripts
	}
	if Severe(findings) {
		return Content{}, &Invalid{Findings: findings}
	}
	content.Warnings = findings
	content.Manifest = skill.Canonical(content.Files)
	content.Version = skill.Digest(content.Manifest)
	return content, nil
}

func Unzip(data []byte) ([]Entry, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, fmt.Errorf("不是有效的 zip：%w", err)
	}
	var entries []Entry
	var total int64
	for _, f := range reader.File {
		name := f.Name
		mode := f.Mode()
		switch {
		case strings.HasPrefix(name, "__MACOSX/") || path.Base(name) == ".DS_Store":
			continue
		case mode.IsDir() || strings.HasSuffix(name, "/"):
			continue
		case mode&fs.ModeSymlink != 0:
			return nil, fmt.Errorf("不支持软链接：%s", name)
		case !mode.IsRegular():
			return nil, fmt.Errorf("不支持特殊文件：%s", name)
		case f.Flags&0x1 != 0:
			return nil, fmt.Errorf("不支持加密文件：%s", name)
		case len(entries) == ArchiveEntries:
			return nil, fmt.Errorf("zip 最多 %d 个文件", ArchiveEntries)
		}
		body, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("读取 %s 失败：%w", name, err)
		}
		content, err := io.ReadAll(io.LimitReader(body, ArchiveLimit-total+1))
		_ = body.Close()
		if err != nil {
			return nil, fmt.Errorf("读取 %s 失败：%w", name, err)
		}
		total += int64(len(content))
		if total > ArchiveLimit {
			return nil, fmt.Errorf("zip 解压后超过 %d MiB", ArchiveLimit>>20)
		}
		entries = append(entries, Entry{Path: name, Data: content})
	}
	return entries, nil
}

func Zip(entries []Entry) ([]byte, error) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, e := range entries {
		file, err := writer.Create(e.Path)
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(e.Data); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
