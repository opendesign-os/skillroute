package value_objects

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const (
	PathInvalid   = "invalid"
	PathControl   = "control"
	PathCollision = "collision"
)

type PathError struct {
	Kind string
	Path string
}

func (e *PathError) Error() string {
	switch e.Kind {
	case PathControl:
		return fmt.Sprintf("路径包含控制字符：%q", e.Path)
	case PathCollision:
		return fmt.Sprintf("路径大小写折叠后与其他文件冲突：%q", e.Path)
	}
	return fmt.Sprintf("路径无效：%q", e.Path)
}

func CheckPath(path string, seen map[string]struct{}) (string, error) {
	if !utf8.ValidString(path) {
		return "", &PathError{PathInvalid, path}
	}
	path = norm.NFC.String(path)
	if strings.HasPrefix(path, "/") || strings.Contains(path, `\`) || slices.ContainsFunc(strings.Split(path, "/"), dot) {
		return "", &PathError{PathInvalid, path}
	}
	if strings.ContainsFunc(path, func(r rune) bool { return r < 32 || r == 0x7f }) {
		return "", &PathError{PathControl, path}
	}
	key := Fold(path)
	if _, ok := seen[key]; ok {
		return "", &PathError{PathCollision, path}
	}
	seen[key] = struct{}{}
	return path, nil
}

func dot(part string) bool {
	return part == "" || part == "." || part == ".."
}

func Fold(s string) string {
	folder := cases.Fold()
	if !strings.ContainsFunc(s, cherokee) {
		return folder.String(s)
	}
	var b strings.Builder
	for _, r := range s {
		if cherokee(r) {
			b.WriteRune(r)
		} else {
			b.WriteString(folder.String(string(r)))
		}
	}
	return b.String()
}

func cherokee(r rune) bool {
	return r >= 0x13A0 && r <= 0x13F5
}
