package domain

import (
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	ScriptsFile    = "scripts.yaml"
	fileLimit      = 512
	sizeLimit      = 16 << 20
	ArchiveLimit   = 64 << 20
	ArchiveEntries = 4096
)

var ignored = []string{".git", "__MACOSX", ".DS_Store", "Thumbs.db", "desktop.ini"}

func Ignored(path string) bool {
	return slices.ContainsFunc(strings.Split(path, "/"), func(segment string) bool { return slices.Contains(ignored, segment) })
}

type Entry struct {
	Path string
	Data []byte
}

type Bundle struct {
	Dir     string
	Entries []Entry
}

type Document struct {
	Name        string
	Description string
	Label       string
	Frontmatter map[string]any
	Body        string
	tree        ast.Node
}

func (d Document) Metadata(key string) string {
	items, _ := d.Frontmatter["metadata"].(map[string]any)
	value, _ := items[key].(string)
	return strings.TrimSpace(value)
}

type Script struct {
	Path     string   `json:"path"`
	OS       []string `json:"os"`
	Commands []string `json:"commands"`
}

type Scripts map[string]Script

func (s Scripts) Environment() ([]string, []string) {
	platforms, commands := []string{}, []string{}
	anywhere := len(s) == 0
	for _, script := range s {
		anywhere = anywhere || len(script.OS) == 0
		platforms = append(platforms, script.OS...)
		commands = append(commands, script.Commands...)
	}
	if anywhere {
		platforms = []string{}
	}
	slices.Sort(platforms)
	slices.Sort(commands)
	return slices.Compact(platforms), slices.Compact(commands)
}

type Content struct {
	Document Document
	Scripts  Scripts
	Files    []skill.File
	Data     map[string][]byte
	Manifest []byte
	Version  string
	Warnings []Finding
}

func (c Content) listed(path string) bool {
	return slices.ContainsFunc(c.Files, func(file skill.File) bool { return file.Path == path })
}

type Excerpt struct {
	Description string
	Headings    string
	Triggers    string
	Summary     string
}
