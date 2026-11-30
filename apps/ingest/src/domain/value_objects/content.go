package value_objects

import (
	"slices"
	"strings"
)

const (
	SkillFile      = "SKILL.md"
	ScriptsFile    = "scripts.yaml"
	FileLimit      = 512
	SizeLimit      = 16 << 20
	ArchiveLimit   = 64 << 20
	ArchiveEntries = 4096
)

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
}

func (d Document) Metadata(key string) string {
	items, _ := d.Frontmatter["metadata"].(map[string]any)
	value, _ := items[key].(string)
	return strings.TrimSpace(value)
}

type Script struct {
	Path     string   `yaml:"path"`
	Lock     string   `yaml:"lock"`
	OS       []string `yaml:"os"`
	Commands []string `yaml:"commands"`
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
	Files    []File
	Data     map[string][]byte
	Manifest []byte
	Version  string
	Warnings []Finding
}

type Excerpt struct {
	Description string
	Headings    string
	Triggers    string
	Summary     string
}

type Origin struct {
	Kind    string `json:"kind" enum:"upload,git"`
	Source  int64  `json:"source,omitempty"`
	Repo    string `json:"repo,omitempty"`
	Ref     string `json:"ref,omitempty"`
	Commit  string `json:"commit,omitempty"`
	Path    string `json:"path,omitempty"`
	Channel string `json:"channel"`
}
