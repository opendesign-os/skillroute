package skill

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"go.yaml.in/yaml/v3"
)

const Filename = "SKILL.md"

var (
	ErrFrontmatter = errors.New("SKILL.md 必须以 YAML frontmatter（--- … ---）开头")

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
	var meta map[string]any
	if err := yaml.Unmarshal([]byte(text[match[2]:match[3]]), &meta); err != nil {
		return nil, body, fmt.Errorf("frontmatter 不是合法的 YAML 映射：%w", err)
	}
	if meta == nil {
		meta = map[string]any{}
	}
	if _, err := json.Marshal(meta); err != nil {
		return nil, body, fmt.Errorf("frontmatter 只能包含字符串键和 JSON 能表示的值：%w", err)
	}
	return meta, body, nil
}
