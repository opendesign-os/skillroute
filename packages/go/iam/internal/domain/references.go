package domain

import (
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

const (
	TypeMember   = "member"
	TypeGroup    = "group"
	TypeKey      = "key"
	TypeNode     = "node"
	TypeRelative = "relative"
	TypePreset   = "preset"
	TypeRole     = "role"
	TypeSystem   = "system"
	Self         = "self"
	Allow        = "allow"
	Deny         = "deny"
	Root         = "1"
	Everyone     = "*"
)

type Reference struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

func (r Reference) String() string {
	return r.Type + ":" + r.ID
}

func Parse(text string) (Reference, error) {
	kind, id, ok := strings.Cut(text, ":")
	if !ok || kind == "" || id == "" {
		return Reference{}, locale.Errorf("%q is not written as <type>:<id>", text)
	}
	return Reference{Type: kind, ID: id}, nil
}

func Below(path, ancestor string) bool {
	return path == ancestor || strings.HasPrefix(path, ancestor+".")
}

func Depth(path string) int {
	if path == "" {
		return 0
	}
	return strings.Count(path, ".") + 1
}

func Head(path string, depth int) string {
	labels := strings.Split(path, ".")
	return strings.Join(labels[:min(depth, len(labels))], ".")
}

func Last(path string) string {
	return path[strings.LastIndexByte(path, '.')+1:]
}
