package skill

import (
	"bytes"
	"encoding/json"
	"regexp"

	"go.yaml.in/yaml/v3"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

const Filename = "SKILL.md"

var (
	ErrFrontmatter = locale.Errorf("SKILL.md must start with YAML frontmatter (--- … ---)")

	bom                = []byte{0xEF, 0xBB, 0xBF}
	frontmatterPattern = regexp.MustCompile(`(?s)\A---[ \t]*\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|\z)`)
)

func Frontmatter(data []byte) (map[string]any, string, error) {
	text := string(bytes.TrimPrefix(data, bom))
	match := frontmatterPattern.FindStringSubmatchIndex(text)
	if match == nil {
		return nil, text, ErrFrontmatter
	}
	body := text[match[1]:]
	var metadata map[string]any
	if err := yaml.Unmarshal([]byte(text[match[2]:match[3]]), &metadata); err != nil {
		return nil, body, locale.Errorf("Frontmatter is not a valid YAML mapping: %v", err)
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	if _, err := json.Marshal(metadata); err != nil {
		return nil, body, locale.Errorf("Frontmatter may contain only string keys and JSON-compatible values: %v", err)
	}
	return metadata, body, nil
}
