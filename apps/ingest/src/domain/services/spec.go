package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

const (
	nameLimit          = 64
	descriptionLimit   = 1024
	descriptionShort   = 50
	compatibilityLimit = 500
	bodyLines          = 500
	bodyTokens         = 5000
)

var (
	bom                = []byte{0xEF, 0xBB, 0xBF}
	frontmatterPattern = regexp.MustCompile(`(?s)\A---[ \t]*\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|\z)`)
	linkPattern        = regexp.MustCompile(`\[[^\]]+\]\(([^)]+)\)`)
	specNamePattern    = regexp.MustCompile(`^[a-z0-9-]+$`)
)

func Parse(data []byte, dir string) (value_objects.Document, []value_objects.Finding) {
	text := string(bytes.TrimPrefix(data, bom))
	var doc value_objects.Document
	var findings []value_objects.Finding
	match := frontmatterPattern.FindStringSubmatchIndex(text)
	if match == nil {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "frontmatter", Message: "SKILL.md 必须以 YAML frontmatter（--- … ---）开头，至少声明 name 和 description"})
		doc.Body = text
	} else {
		doc.Body = text[match[1]:]
		meta, err := frontmatter(text[match[2]:match[3]])
		if err != nil {
			findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "frontmatter", Message: err.Error()})
		}
		doc.Frontmatter = meta
	}
	meta := doc.Frontmatter
	doc.Name, findings = checkName(meta["name"], dir, findings)
	doc.Description, findings = checkDescription(meta["description"], findings)
	findings = checkCompatibility(meta["compatibility"], findings)
	doc.Label, findings = checkMetadata(meta["metadata"], findings)
	findings = checkAllowedTools(meta["allowed-tools"], findings)
	findings = checkBody(doc.Body, findings)
	return doc, findings
}

func frontmatter(raw string) (map[string]any, error) {
	var meta map[string]any
	if err := yaml.Unmarshal([]byte(raw), &meta); err != nil {
		return nil, fmt.Errorf("frontmatter 不是合法的 YAML 映射：%v", err)
	}
	if meta == nil {
		meta = map[string]any{}
	}
	if _, err := json.Marshal(meta); err != nil {
		return nil, fmt.Errorf("frontmatter 只能包含字符串键和 JSON 能表示的值：%v", err)
	}
	return meta, nil
}

func checkName(value any, dir string, findings []value_objects.Finding) (string, []value_objects.Finding) {
	text, ok := value.(string)
	if value == nil || ok && strings.TrimSpace(text) == "" {
		return "", append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "name", Message: "缺少 name"})
	}
	if !ok {
		return "", append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "name", Message: fmt.Sprintf("name 必须是字符串，实际是 %s", kind(value))})
	}
	name := strings.TrimSpace(text)
	if n := utf8.RuneCountInString(name); n > nameLimit {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "name", Message: fmt.Sprintf("name 有 %d 个字符，最多 %d 个", n, nameLimit)})
	}
	if !specNamePattern.MatchString(name) {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "name", Message: "name 只能包含小写字母、数字和连字符"})
	}
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "name", Message: "name 不能以连字符开头或结尾"})
	}
	if strings.Contains(name, "--") {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "name", Message: "name 不能包含连续的连字符"})
	}
	if dir != "" && name != dir {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "name", Message: fmt.Sprintf("name %q 必须与目录名 %q 一致", name, dir)})
	}
	return name, findings
}

func checkDescription(value any, findings []value_objects.Finding) (string, []value_objects.Finding) {
	text, ok := value.(string)
	if value == nil || ok && strings.TrimSpace(text) == "" {
		return "", append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "description", Message: "缺少 description"})
	}
	if !ok {
		return "", append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "description", Message: fmt.Sprintf("description 必须是字符串，实际是 %s", kind(value))})
	}
	description := strings.TrimSpace(text)
	n := utf8.RuneCountInString(description)
	if n > descriptionLimit {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "description", Message: fmt.Sprintf("description 有 %d 个字符，最多 %d 个", n, descriptionLimit)})
	}
	if n < descriptionShort {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Warning, Field: "description", Message: "description 偏短：规范建议写清做什么、什么时候用，并带上便于匹配的关键词"})
	}
	return description, findings
}

func checkCompatibility(value any, findings []value_objects.Finding) []value_objects.Finding {
	if value == nil {
		return findings
	}
	text, ok := value.(string)
	if !ok {
		return append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "compatibility", Message: fmt.Sprintf("compatibility 必须是字符串，实际是 %s", kind(value))})
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(text)); n > compatibilityLimit {
		return append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "compatibility", Message: fmt.Sprintf("compatibility 有 %d 个字符，最多 %d 个", n, compatibilityLimit)})
	}
	return findings
}

func checkMetadata(value any, findings []value_objects.Finding) (string, []value_objects.Finding) {
	if value == nil {
		return "", findings
	}
	items, ok := value.(map[string]any)
	if !ok {
		return "", append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "metadata", Message: fmt.Sprintf("metadata 必须是键值映射，实际是 %s", kind(value))})
	}
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		if _, ok := items[key].(string); !ok {
			findings = append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "metadata", Message: fmt.Sprintf("metadata.%s 的值必须是字符串，请加引号", key)})
		}
	}
	label, _ := items["version"].(string)
	return strings.TrimSpace(label), findings
}

func checkAllowedTools(value any, findings []value_objects.Finding) []value_objects.Finding {
	if value == nil {
		return findings
	}
	if _, ok := value.(string); !ok {
		return append(findings, value_objects.Finding{Severity: value_objects.Error, Field: "allowed-tools", Message: "allowed-tools 必须是空格分隔的字符串（如 'Bash(git:*) Read'），不能是 YAML 列表"})
	}
	return findings
}

func checkBody(body string, findings []value_objects.Finding) []value_objects.Finding {
	if lines := len(strings.Split(strings.TrimRight(body, "\r\n"), "\n")); lines > bodyLines {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Warning, Field: "body", Message: fmt.Sprintf("SKILL.md 正文有 %d 行，规范建议不超过 %d 行，细节可移到引用的文件里", lines, bodyLines)})
	}
	if tokens := utf8.RuneCountInString(body) / 4; tokens > bodyTokens {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Warning, Field: "body", Message: fmt.Sprintf("SKILL.md 正文约 %d 个 token（估算），规范建议加载后不超过 %d 个", tokens, bodyTokens)})
	}
	var messages []string
	for _, match := range linkPattern.FindAllStringSubmatch(body, -1) {
		target, _, _ := strings.Cut(match[1], "#")
		target = strings.TrimSpace(target)
		var message string
		switch {
		case target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:"):
			continue
		case strings.HasPrefix(target, "/") || strings.HasPrefix(target, ".."):
			message = fmt.Sprintf("引用 %q 指向技能目录之外", target)
		case strings.Count(path.Clean(target), "/") > 1:
			message = fmt.Sprintf("引用 %q 超过一层目录，规范建议引用的文件离 SKILL.md 只隔一层", target)
		default:
			continue
		}
		if !slices.Contains(messages, message) {
			messages = append(messages, message)
		}
	}
	slices.Sort(messages)
	for _, message := range messages {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Warning, Field: "references", Message: message})
	}
	return findings
}

func kind(value any) string {
	switch value.(type) {
	case bool:
		return "布尔值"
	case int, int64, uint64, float64:
		return "数字"
	case []any:
		return "列表"
	case map[string]any:
		return "映射"
	}
	return fmt.Sprintf("%T", value)
}
