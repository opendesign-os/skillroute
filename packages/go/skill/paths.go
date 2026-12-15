package skill

import (
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

const (
	segmentBytes = 255
	reserved     = `<>:"|?*`
)

var (
	devices = func() []string {
		names := []string{"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$"}
		for _, digit := range "123456789¹²³" {
			names = append(names, "COM"+string(digit), "LPT"+string(digit))
		}
		return names
	}()
	ignorable = []rune{0x200c, 0x200d, 0x200e, 0x200f, 0x202a, 0x202b, 0x202c, 0x202d, 0x202e, 0x206a, 0x206b, 0x206c, 0x206d, 0x206e, 0x206f, 0xfeff}
)

type Paths map[string]struct{}

func (p Paths) Add(path string) error {
	key := Fold(path)
	if _, ok := p[key]; ok {
		return locale.Errorf("Path %q collides with another file when case is folded", path)
	}
	p[key] = struct{}{}
	return nil
}

func CheckPath(path string) (string, error) {
	if !utf8.ValidString(path) {
		return "", locale.Errorf("Path %q is not valid UTF-8", path)
	}
	path = norm.NFC.String(path)
	if strings.HasPrefix(path, "/") || strings.Contains(path, `\`) {
		return "", locale.Errorf("Path %q must be relative and separated by /", path)
	}
	if strings.ContainsFunc(path, func(character rune) bool { return character < 32 || character == 0x7f }) {
		return "", locale.Errorf("Path %q contains control characters", path)
	}
	for _, segment := range strings.Split(path, "/") {
		if err := checkSegment(path, segment); err != nil {
			return "", err
		}
	}
	return path, nil
}

func checkSegment(path, segment string) error {
	switch {
	case segment == "" || segment == "." || segment == "..":
		return locale.Errorf("Path %q has an empty, . or .. segment", path)
	case len(segment) > segmentBytes:
		return locale.Errorf("Path %q has a segment longer than %d bytes", path, segmentBytes)
	case strings.ContainsAny(segment, reserved):
		return locale.Errorf("Path %q contains a character reserved on Windows: %s", path, reserved)
	case strings.HasSuffix(segment, " ") || strings.HasSuffix(segment, "."):
		return locale.Errorf("Path %q has a segment ending with a space or a dot", path)
	case device(segment):
		return locale.Errorf("Path %q has a segment named after a Windows device: %q", path, segment)
	case dotgit(segment):
		return locale.Errorf("Path %q has a segment that git treats as .git: %q", path, segment)
	}
	return nil
}

func device(segment string) bool {
	stem, _, _ := strings.Cut(segment, ".")
	return slices.Contains(devices, strings.ToUpper(strings.TrimRight(stem, " ")))
}

func dotgit(segment string) bool {
	name := Fold(strings.Map(func(character rune) rune {
		if slices.Contains(ignorable, character) {
			return -1
		}
		return character
	}, segment))
	return name == ".git" || name == "git~1"
}

func Fold(text string) string {
	folder := cases.Fold()
	if !strings.ContainsFunc(text, cherokee) {
		return folder.String(text)
	}
	var builder strings.Builder
	for _, character := range text {
		if cherokee(character) {
			builder.WriteRune(character)
		} else {
			builder.WriteString(folder.String(string(character)))
		}
	}
	return builder.String()
}

func cherokee(character rune) bool {
	return character >= 0x13A0 && character <= 0x13F5
}
