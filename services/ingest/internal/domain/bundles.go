package domain

import (
	"archive/zip"
	"bytes"
	"fmt"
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
	for _, entry := range entries {
		if directory, rest, ok := strings.Cut(entry.Path, "/"); ok {
			groups[directory] = append(groups[directory], Entry{Path: rest, Data: entry.Data})
		}
	}
	var bundles []Bundle
	for _, directory := range slices.Sorted(maps.Keys(groups)) {
		if Rooted(groups[directory]) {
			bundles = append(bundles, Bundle{Dir: directory, Entries: groups[directory]})
		}
	}
	return bundles
}

func Rooted(entries []Entry) bool {
	return slices.ContainsFunc(entries, func(entry Entry) bool { return entry.Path == skill.Filename })
}

func Inspect(bundle Bundle) (Content, error) {
	var findings []Finding
	if len(bundle.Entries) > fileLimit {
		findings = append(findings, Finding{Severity: Error, Field: "files", Message: fmt.Sprintf("The skill has %d files; the limit is %d", len(bundle.Entries), fileLimit)})
	}
	paths := skill.Paths{}
	content := Content{Data: map[string][]byte{}}
	var total int64
	for _, entry := range bundle.Entries {
		normalized, err := skill.CheckPath(entry.Path)
		if err == nil {
			err = paths.Add(normalized)
		}
		if err != nil {
			findings = append(findings, Finding{Severity: Error, Field: "path", Message: err.Error()})
			continue
		}
		if normalized != skill.Filename && skill.Fold(path.Base(normalized)) == skill.Fold(skill.Filename) {
			findings = append(findings, Finding{Severity: Error, Field: "path", Message: fmt.Sprintf("Nested skills are not supported: %s", normalized)})
		}
		total += int64(len(entry.Data))
		content.Files = append(content.Files, skill.File{Path: normalized, Digest: skill.Digest(entry.Data), Size: int64(len(entry.Data))})
		content.Data[normalized] = entry.Data
	}
	if total > sizeLimit {
		findings = append(findings, Finding{Severity: Error, Field: "files", Message: fmt.Sprintf("The skill has %d bytes; the limit is %d (16 MiB)", total, sizeLimit)})
	}
	content, more := Parse(content, bundle.Dir)
	findings = append(findings, more...)
	if Severe(findings) {
		return Content{}, &Invalid{Findings: findings}
	}
	content.Warnings = findings
	content.Manifest = skill.Canonical(content.Files)
	content.Version = skill.Digest(content.Manifest)
	return content, nil
}

func Parse(content Content, directory string) (Content, []Finding) {
	var findings []Finding
	data, ok := content.Data[skill.Filename]
	switch {
	case !ok:
		findings = append(findings, Finding{Severity: Error, Field: skill.Filename, Message: "SKILL.md is missing"})
	case !utf8.Valid(data):
		findings = append(findings, Finding{Severity: Error, Field: skill.Filename, Message: "SKILL.md must be UTF-8"})
	default:
		var more []Finding
		content.Document, more = document(data, directory)
		findings = append(findings, more...)
	}
	if data, ok := content.Data[ScriptsFile]; ok {
		var more []Finding
		content.Scripts, more = scripts(data, content.listed)
		findings = append(findings, more...)
	}
	return content, findings
}

func Zip(entries []Entry) ([]byte, error) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		file, err := writer.Create(entry.Path)
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(entry.Data); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
