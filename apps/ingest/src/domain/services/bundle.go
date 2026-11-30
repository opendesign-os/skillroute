package services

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

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

func Discover(entries []value_objects.Entry, root string) []value_objects.Bundle {
	if Rooted(entries) {
		return []value_objects.Bundle{{Dir: root, Entries: entries}}
	}
	groups := map[string][]value_objects.Entry{}
	for _, e := range entries {
		if dir, rest, ok := strings.Cut(e.Path, "/"); ok {
			groups[dir] = append(groups[dir], value_objects.Entry{Path: rest, Data: e.Data})
		}
	}
	var bundles []value_objects.Bundle
	for _, dir := range slices.Sorted(maps.Keys(groups)) {
		if Rooted(groups[dir]) {
			bundles = append(bundles, value_objects.Bundle{Dir: dir, Entries: groups[dir]})
		}
	}
	return bundles
}

func Rooted(entries []value_objects.Entry) bool {
	return slices.ContainsFunc(entries, func(e value_objects.Entry) bool { return e.Path == value_objects.SkillFile })
}

func problem(field, message string) value_objects.Finding {
	return value_objects.Finding{Severity: value_objects.Error, Field: field, Message: message}
}

func Inspect(b value_objects.Bundle) (value_objects.Content, error) {
	var findings []value_objects.Finding
	if len(b.Entries) > value_objects.FileLimit {
		findings = append(findings, problem("files", fmt.Sprintf("技能有 %d 个文件，最多 %d 个", len(b.Entries), value_objects.FileLimit)))
	}
	seen := map[string]struct{}{}
	content := value_objects.Content{Data: map[string][]byte{}}
	var total int64
	for _, e := range b.Entries {
		p, err := value_objects.CheckPath(e.Path, seen)
		if err != nil {
			findings = append(findings, problem("path", err.Error()))
			continue
		}
		if p != value_objects.SkillFile && value_objects.Fold(path.Base(p)) == value_objects.Fold(value_objects.SkillFile) {
			findings = append(findings, problem("path", fmt.Sprintf("不支持嵌套技能：%s", p)))
		}
		total += int64(len(e.Data))
		content.Files = append(content.Files, value_objects.File{Path: p, Digest: value_objects.Digest(e.Data), Size: int64(len(e.Data))})
		content.Data[p] = e.Data
	}
	if total > value_objects.SizeLimit {
		findings = append(findings, problem("files", fmt.Sprintf("技能共 %d 字节，最多 %d 字节（16 MiB）", total, value_objects.SizeLimit)))
	}
	document, ok := content.Data[value_objects.SkillFile]
	switch {
	case !ok:
		findings = append(findings, problem(value_objects.SkillFile, "缺少 SKILL.md"))
	case !utf8.Valid(document):
		findings = append(findings, problem(value_objects.SkillFile, "SKILL.md 必须是 UTF-8 编码"))
	default:
		doc, more := Parse(document, b.Dir)
		findings = append(findings, more...)
		content.Document = doc
	}
	if raw, ok := content.Data[value_objects.ScriptsFile]; ok {
		scripts, more := ParseScripts(raw, func(p string) bool { _, ok := content.Data[p]; return ok })
		findings = append(findings, more...)
		content.Scripts = scripts
	}
	if value_objects.Severe(findings) {
		return value_objects.Content{}, &value_objects.Invalid{Findings: findings}
	}
	content.Warnings = findings
	content.Manifest = value_objects.Canonical(content.Files)
	content.Version = value_objects.Digest(content.Manifest)
	return content, nil
}

func Unzip(data []byte) ([]value_objects.Entry, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, fmt.Errorf("不是有效的 zip：%v", err)
	}
	var entries []value_objects.Entry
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
		case len(entries) == value_objects.ArchiveEntries:
			return nil, fmt.Errorf("zip 最多 %d 个文件", value_objects.ArchiveEntries)
		}
		body, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("读取 %s 失败：%v", name, err)
		}
		content, err := io.ReadAll(io.LimitReader(body, value_objects.ArchiveLimit-total+1))
		_ = body.Close()
		if err != nil {
			return nil, fmt.Errorf("读取 %s 失败：%v", name, err)
		}
		total += int64(len(content))
		if total > value_objects.ArchiveLimit {
			return nil, fmt.Errorf("zip 解压后超过 %d MiB", value_objects.ArchiveLimit>>20)
		}
		entries = append(entries, value_objects.Entry{Path: name, Data: content})
	}
	return entries, nil
}

func Zip(entries []value_objects.Entry) ([]byte, error) {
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
