package tests

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

const goodDescription = "Extract tables from PDF files into Excel when the user asks to convert PDF tables."

func skillText(frontmatter, body string) []byte {
	return []byte("---\n" + frontmatter + "\n---\n" + body)
}

func skillFile(name string) value_objects.Entry {
	return value_objects.Entry{Path: value_objects.SkillFile, Data: skillText("name: "+name+"\ndescription: "+goodDescription, "# "+name+"\n")}
}

func errorsOf(findings []value_objects.Finding) string {
	var out []string
	for _, f := range findings {
		if f.Severity == value_objects.Error {
			out = append(out, f.Field+": "+f.Message)
		}
	}
	return strings.Join(out, "\n")
}

type conventions struct {
	Paths []struct {
		Input  []string `json:"input"`
		Output []string `json:"output"`
		Error  string   `json:"error"`
		At     int      `json:"at"`
	} `json:"paths"`
	Versions []struct {
		Files []struct {
			Path    string `json:"path"`
			Content string `json:"content"`
			Size    int64  `json:"size"`
			Digest  string `json:"digest"`
		} `json:"files"`
		Canonical string `json:"canonical"`
		Version   string `json:"version"`
	} `json:"versions"`
}

func loadConventions(t *testing.T) conventions {
	raw, err := os.ReadFile("testdata/conventions.json")
	require.NoError(t, err)
	var c conventions
	require.NoError(t, json.Unmarshal(raw, &c))
	return c
}

func TestPathConventions(t *testing.T) {
	for _, tc := range loadConventions(t).Paths {
		seen := map[string]struct{}{}
		var output []string
		for i, input := range tc.Input {
			path, err := value_objects.CheckPath(input, seen)
			if err != nil {
				var pathError *value_objects.PathError
				assert.True(t, errors.As(err, &pathError) && pathError.Kind == tc.Error && i == tc.At, "%q: got %v at %d, want %s at %d", tc.Input, err, i, tc.Error, tc.At)
				break
			}
			output = append(output, path)
		}
		if tc.Error == "" {
			assert.Equal(t, tc.Output, output, "%q", tc.Input)
		} else {
			assert.Less(t, len(output), len(tc.Input), "%q accepted, want %s", tc.Input, tc.Error)
		}
	}
}

func TestVersionConventions(t *testing.T) {
	for _, tc := range loadConventions(t).Versions {
		var files []value_objects.File
		for _, f := range tc.Files {
			data := []byte(f.Content)
			assert.Equal(t, f.Digest, value_objects.Digest(data), f.Path)
			assert.Equal(t, f.Size, int64(len(data)), f.Path)
			files = append(files, value_objects.File{Path: f.Path, Digest: value_objects.Digest(data), Size: int64(len(data))})
		}
		manifest := value_objects.Canonical(files)
		assert.Equal(t, tc.Canonical, string(manifest))
		assert.Equal(t, tc.Version, value_objects.Digest(manifest))
	}
}

func TestURIRules(t *testing.T) {
	namespace, name, err := value_objects.Split("skill://acme/billing/refunds")
	require.NoError(t, err)
	assert.Equal(t, "acme/billing", namespace)
	assert.Equal(t, "refunds", name)
	_, _, err = value_objects.Split("acme/billing/refunds")
	assert.NoError(t, err, "paths without the scheme are accepted")
	for _, bad := range []string{"skill://acme", "skill://Acme/x", "skill://acme//x", "skill://acme/x_y", "skill://acme/-x"} {
		_, _, err := value_objects.Split(bad)
		assert.Error(t, err, bad)
	}
	assert.Equal(t, "acme", value_objects.Owner("skill://acme/billing/refunds"))
	assert.Equal(t, "acme", value_objects.Owner("acme/billing"))
	assert.True(t, value_objects.Covers("acme/billing", "acme/billing/refunds"))
	assert.False(t, value_objects.Covers("acme/billing", "acme/billing2"), "covers matches whole segments")
	assert.True(t, value_objects.Covers("acme", "acme"))
	assert.True(t, value_objects.Covers(value_objects.Everything, "zeta/x"), "* covers every path")
	assert.NoError(t, value_objects.CheckChannel("stable"))
	assert.Error(t, value_objects.CheckChannel("Stable"))
	assert.Equal(t, "skill://acme/x", value_objects.URI("acme/x"))
	assert.Equal(t, "skill://acme/x", value_objects.URI("skill://acme/x"))
}

func TestParseAcceptsSpecFields(t *testing.T) {
	doc, findings := domain.Parse(skillText(`name: extract
description: "`+goodDescription+`"
license: MIT
compatibility: python3
allowed-tools: Bash(git:*) Read
metadata:
  version: "1.2.0"
  author: acme`, "# Extract\n\nBody.\n"), "extract")
	assert.Empty(t, findings)
	assert.Equal(t, "extract", doc.Name)
	assert.Equal(t, "1.2.0", doc.Label)
	assert.Equal(t, goodDescription, doc.Description)
	assert.Equal(t, "# Extract\n\nBody.\n", doc.Body)
	assert.Equal(t, "MIT", doc.Frontmatter["license"])
	assert.Equal(t, "acme", doc.Metadata("author"))
}

func TestParseReportsSpecErrors(t *testing.T) {
	cases := map[string]struct {
		frontmatter string
		want        string
	}{
		"missing name":        {`description: x`, "缺少 name"},
		"name not string":     {"name: 12\ndescription: x", "name 必须是字符串"},
		"uppercase":           {"name: Extract\ndescription: x", "只能包含小写字母"},
		"edge hyphen":         {"name: -extract\ndescription: x", "不能以连字符开头或结尾"},
		"double hyphen":       {"name: a--b\ndescription: x", "连续的连字符"},
		"too long":            {"name: " + strings.Repeat("a", 65) + "\ndescription: x", "最多 64 个"},
		"directory":           {"name: other\ndescription: x", "必须与目录名"},
		"missing description": {"name: extract", "缺少 description"},
		"long description":    {"name: extract\ndescription: " + strings.Repeat("a", 1025), "最多 1024 个"},
		"compatibility":       {"name: extract\ndescription: x\ncompatibility: " + strings.Repeat("a", 501), "compatibility 有 501"},
		"metadata list":       {"name: extract\ndescription: x\nmetadata: [a]", "metadata 必须是键值映射"},
		"metadata number":     {"name: extract\ndescription: x\nmetadata:\n  version: 1.0", "metadata.version 的值必须是字符串"},
		"allowed-tools list":  {"name: extract\ndescription: x\nallowed-tools: [Read]", "allowed-tools 必须是空格分隔的字符串"},
		"bad yaml":            {"name: extract\ndescription: use when: x", "不是合法的 YAML"},
		"not mapping":         {"- a\n- b", "不是合法的 YAML"},
	}
	for name, tc := range cases {
		_, findings := domain.Parse(skillText(tc.frontmatter, ""), "extract")
		assert.Contains(t, errorsOf(findings), tc.want, name)
	}
	_, findings := domain.Parse([]byte("# Title\n"), "extract")
	assert.Contains(t, errorsOf(findings), "frontmatter")
}

func TestParseAcceptsBOMAndCRLF(t *testing.T) {
	data := append([]byte{0xEF, 0xBB, 0xBF}, "---\r\nname: extract\r\ndescription: "+goodDescription+"\r\n---\r\nBody\r\n"...)
	doc, findings := domain.Parse(data, "extract")
	assert.Empty(t, findings)
	assert.Equal(t, "extract", doc.Name)
	assert.Equal(t, "Body\r\n", doc.Body)
}

func TestParseWarnings(t *testing.T) {
	body := strings.Repeat("line\n", 501) + "[deep](references/legal/a.md) [out](../x.md) [ok](references/a.md) [web](https://x.y/a/b/c)"
	_, findings := domain.Parse(skillText("name: extract\ndescription: short", body), "extract")
	var fields []string
	for _, f := range findings {
		require.Equal(t, value_objects.Warning, f.Severity, f.Message)
		fields = append(fields, f.Field)
	}
	assert.Equal(t, []string{"description", "body", "references", "references"}, fields)
}

func TestDiscoverRootOrChildren(t *testing.T) {
	root := domain.Discover([]value_objects.Entry{skillFile("extract"), {Path: "scripts/run.py", Data: []byte("x")}}, "extract")
	require.Len(t, root, 1)
	assert.Equal(t, "extract", root[0].Dir)
	assert.Len(t, root[0].Entries, 2)
	children := domain.Discover([]value_objects.Entry{
		{Path: "README.md", Data: []byte("repo")},
		{Path: "b/SKILL.md", Data: skillFile("b").Data},
		{Path: "a/SKILL.md", Data: skillFile("a").Data},
		{Path: "a/scripts/run.py", Data: []byte("x")},
		{Path: "docs/guide.md", Data: []byte("not a skill")},
	}, "repo")
	require.Len(t, children, 2)
	assert.Equal(t, "a", children[0].Dir)
	assert.Equal(t, "b", children[1].Dir)
	assert.Equal(t, "scripts/run.py", children[0].Entries[1].Path, "paths are relative to the skill")
}

func TestInspectBuildsVersion(t *testing.T) {
	content, err := domain.Inspect(value_objects.Bundle{Dir: "extract", Entries: []value_objects.Entry{skillFile("extract"), {Path: "Cafe\u0301.md", Data: []byte("x")}}})
	require.NoError(t, err)
	assert.Equal(t, "extract", content.Document.Name)
	assert.Len(t, content.Files, 2)
	assert.NotNil(t, content.Data["Café.md"], "paths are normalized to NFC")
	assert.Equal(t, value_objects.Digest(value_objects.Canonical(content.Files)), content.Version)
	root, err := domain.Inspect(value_objects.Bundle{Entries: []value_objects.Entry{skillFile("notes")}})
	require.NoError(t, err)
	assert.Equal(t, "notes", root.Document.Name, "a skill at the archive root takes its name from the frontmatter")
}

func TestInspectRejects(t *testing.T) {
	many := []value_objects.Entry{skillFile("extract")}
	for i := range value_objects.FileLimit {
		many = append(many, value_objects.Entry{Path: "f/" + strings.Repeat("x", i%7+1) + string(rune('a'+i%26)) + "/" + string(rune('a'+i/26))})
	}
	cases := map[string]struct {
		entries []value_objects.Entry
		want    string
	}{
		"missing":   {[]value_objects.Entry{{Path: "README.md", Data: []byte("x")}}, "缺少 SKILL.md"},
		"utf8":      {[]value_objects.Entry{{Path: value_objects.SkillFile, Data: []byte{0xff, 0xfe}}}, "UTF-8"},
		"nested":    {[]value_objects.Entry{skillFile("extract"), {Path: "sub/skill.md", Data: []byte("x")}}, "不支持嵌套技能"},
		"traversal": {[]value_objects.Entry{skillFile("extract"), {Path: "../x", Data: []byte("x")}}, "路径无效"},
		"collision": {[]value_objects.Entry{skillFile("extract"), {Path: "skill.MD", Data: []byte("x")}}, "冲突"},
		"size":      {[]value_objects.Entry{skillFile("extract"), {Path: "big.bin", Data: make([]byte, value_objects.SizeLimit)}}, "最多 16777216 字节"},
		"count":     {many, "最多 512 个"},
		"directory": {[]value_objects.Entry{skillFile("other")}, "必须与目录名"},
		"scripts":   {[]value_objects.Entry{skillFile("extract"), {Path: value_objects.ScriptsFile, Data: []byte("scripts:\n  run:\n    path: missing.py\n")}}, "不存在的文件"},
	}
	for name, tc := range cases {
		_, err := domain.Inspect(value_objects.Bundle{Dir: "extract", Entries: tc.entries})
		var invalid *value_objects.Invalid
		require.ErrorAs(t, err, &invalid, name)
		assert.Contains(t, invalid.Error(), tc.want, name)
	}
	content, err := domain.Inspect(value_objects.Bundle{Dir: "notes", Entries: []value_objects.Entry{{Path: value_objects.SkillFile, Data: skillText("name: notes\ndescription: short", "")}}})
	require.NoError(t, err)
	require.Len(t, content.Warnings, 1)
	assert.Equal(t, "description", content.Warnings[0].Field)
}

func TestScriptsEnvironment(t *testing.T) {
	data := map[string]bool{"a.py": true, "b.sh": true, "req.lock": true}
	exists := func(p string) bool { return data[p] }
	scripts, findings := domain.ParseScripts([]byte(`scripts:
  extract:
    path: a.py
    runtime: python3.12
    lock: req.lock
    args: {type: object, properties: {file: {type: string}}}
    placement: [local, remote]
    workspace: read
    network: ["*.example.com"]
    secrets: [API_KEY]
    os: [linux, macos]
    commands: [python3]
    assets:
      - url: https://example.com/model.onnx
        sha256: `+strings.Repeat("a", 64)+`
    timeout: 60
  deploy:
    path: b.sh
    os: [linux]
    commands: [bash, python3]
`), exists)
	require.Empty(t, findings)
	platforms, commands := scripts.Environment()
	assert.Equal(t, []string{"linux", "macos"}, platforms)
	assert.Equal(t, []string{"bash", "python3"}, commands)
	anywhere, _ := domain.ParseScripts([]byte("scripts:\n  a:\n    path: a.py\n  b:\n    path: b.sh\n    os: [linux]\n"), exists)
	platforms, _ = anywhere.Environment()
	assert.Empty(t, platforms, "a script without os runs anywhere")
	empty, findings := domain.ParseScripts([]byte(""), exists)
	assert.Empty(t, findings)
	assert.Empty(t, empty)
}

func TestScriptsValidation(t *testing.T) {
	exists := func(p string) bool { return p == "a.py" }
	cases := map[string]string{
		"scripts:\n  a:\n    path: a.py\n    unknown: 1\n":                             "不支持字段 'unknown'",
		"scripts:\n  Bad:\n    path: a.py\n":                                           "'Bad' 不符合格式",
		"scripts:\n  a:\n    runtime: x\n":                                             "缺少 'path'",
		"scripts:\n  a:\n    path: ../a.py\n":                                          "路径无效",
		"scripts:\n  a:\n    path: a.py\n    placement: [cloud]\n":                     "scripts.a.placement.0：只能是",
		"scripts:\n  a:\n    path: a.py\n    workspace: all\n":                         "scripts.a.workspace：只能是",
		"scripts:\n  a:\n    path: a.py\n    network: [http://x]\n":                    "scripts.a.network.0：'http://x' 不符合格式",
		"scripts:\n  a:\n    path: a.py\n    os: [beos]\n":                             "scripts.a.os.0：只能是",
		"scripts:\n  a:\n    path: a.py\n    commands: [/bin/sh]\n":                    "scripts.a.commands.0",
		"scripts:\n  a:\n    path: a.py\n    timeout: -1\n":                            "小于下限 0",
		"scripts:\n  a:\n    path: a.py\n    assets: [{url: http://x, sha256: abc}]\n": "scripts.a.assets.0.url",
		"scripts: [a]\n":       "类型是 array，应为 object",
		"scripts:\n  a: : :\n": "格式错误",
	}
	for text, want := range cases {
		_, findings := domain.ParseScripts([]byte(text), exists)
		assert.Contains(t, errorsOf(findings), want, text)
	}
}

func zipWithLink(t *testing.T, files map[string]string, link string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, text := range files {
		f, err := w.Create(name)
		require.NoError(t, err)
		_, _ = f.Write([]byte(text))
	}
	if link != "" {
		header := &zip.FileHeader{Name: link}
		header.SetMode(fs.ModeSymlink | 0o777)
		f, err := w.CreateHeader(header)
		require.NoError(t, err)
		_, _ = f.Write([]byte("/etc/passwd"))
	}
	require.NoError(t, w.Close())
	return buf.Bytes()
}

func TestArchives(t *testing.T) {
	archive, err := domain.Zip([]value_objects.Entry{
		{Path: "notes/SKILL.md", Data: []byte("x")}, {Path: "notes/a.md", Data: []byte("y")},
		{Path: "__MACOSX/notes/._SKILL.md", Data: []byte("z")}, {Path: "notes/.DS_Store", Data: []byte("z")},
	})
	require.NoError(t, err)
	entries, err := domain.Unzip(archive)
	require.NoError(t, err)
	require.Len(t, entries, 2)
	assert.Equal(t, "notes/SKILL.md", entries[0].Path)
	_, err = domain.Unzip(zipWithLink(t, map[string]string{"SKILL.md": "x"}, "link"))
	assert.ErrorContains(t, err, "软链接")
	_, err = domain.Unzip([]byte("not a zip"))
	assert.Error(t, err)
	bomb := zipWithLink(t, map[string]string{"a": strings.Repeat("0", value_objects.ArchiveLimit/2+1), "b": strings.Repeat("0", value_objects.ArchiveLimit/2+1)}, "")
	_, err = domain.Unzip(bomb)
	assert.ErrorContains(t, err, "解压后超过")
	traversal, err := domain.Unzip(zipWithLink(t, map[string]string{"../evil": "x"}, ""))
	require.NoError(t, err, "paths are checked later by CheckPath")
	assert.Equal(t, "../evil", traversal[0].Path)
}
