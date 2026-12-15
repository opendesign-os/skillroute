package domain

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	descriptionLimit   = 1024
	descriptionShort   = 50
	compatibilityLimit = 500
	bodyLines          = 500
	bodyTokens         = 5000
)

func document(data []byte, directory string) (Document, []Finding) {
	var findings []Finding
	frontmatter, body, err := skill.Frontmatter(data)
	switch {
	case errors.Is(err, skill.ErrFrontmatter):
		findings = append(findings, Finding{Severity: Error, Field: "frontmatter", Message: "SKILL.md must start with YAML frontmatter (--- … ---) that declares at least name and description"})
	case err != nil:
		findings = append(findings, Finding{Severity: Error, Field: "frontmatter", Message: err.Error()})
	}
	parsed := Document{Frontmatter: frontmatter, Body: body, tree: markdown([]byte(body))}
	parsed.Name, findings = checkName(frontmatter["name"], directory, findings)
	parsed.Description, findings = checkDescription(frontmatter["description"], findings)
	findings = checkCompatibility(frontmatter["compatibility"], findings)
	parsed.Label, findings = checkMetadata(frontmatter["metadata"], findings)
	findings = checkAllowedTools(frontmatter["allowed-tools"], findings)
	findings = checkBody(parsed, findings)
	return parsed, findings
}

func checkName(value any, directory string, findings []Finding) (string, []Finding) {
	text, ok := value.(string)
	if value == nil || ok && strings.TrimSpace(text) == "" {
		return "", append(findings, Finding{Severity: Error, Field: "name", Message: "name is missing"})
	}
	if !ok {
		return "", append(findings, Finding{Severity: Error, Field: "name", Message: fmt.Sprintf("name must be a string, not %s", kind(value))})
	}
	name := strings.TrimSpace(text)
	if err := skill.CheckName(name); err != nil {
		findings = append(findings, Finding{Severity: Error, Field: "name", Message: err.Error()})
	}
	if directory != "" && name != directory {
		findings = append(findings, Finding{Severity: Error, Field: "name", Message: fmt.Sprintf("name %q must match the directory name %q", name, directory)})
	}
	return name, findings
}

func checkDescription(value any, findings []Finding) (string, []Finding) {
	text, ok := value.(string)
	if value == nil || ok && strings.TrimSpace(text) == "" {
		return "", append(findings, Finding{Severity: Error, Field: "description", Message: "description is missing"})
	}
	if !ok {
		return "", append(findings, Finding{Severity: Error, Field: "description", Message: fmt.Sprintf("description must be a string, not %s", kind(value))})
	}
	description := strings.TrimSpace(text)
	length := utf8.RuneCountInString(description)
	if length > descriptionLimit {
		findings = append(findings, Finding{Severity: Error, Field: "description", Message: fmt.Sprintf("description has %d characters; the limit is %d", length, descriptionLimit)})
	}
	if length < descriptionShort {
		findings = append(findings, Finding{Severity: Warning, Field: "description", Message: "description is short: the specification recommends saying what the skill does and when to use it, with keywords that help matching"})
	}
	return description, findings
}

func checkCompatibility(value any, findings []Finding) []Finding {
	if value == nil {
		return findings
	}
	text, ok := value.(string)
	if !ok {
		return append(findings, Finding{Severity: Error, Field: "compatibility", Message: fmt.Sprintf("compatibility must be a string, not %s", kind(value))})
	}
	if length := utf8.RuneCountInString(strings.TrimSpace(text)); length > compatibilityLimit {
		return append(findings, Finding{Severity: Error, Field: "compatibility", Message: fmt.Sprintf("compatibility has %d characters; the limit is %d", length, compatibilityLimit)})
	}
	return findings
}

func checkMetadata(value any, findings []Finding) (string, []Finding) {
	if value == nil {
		return "", findings
	}
	items, ok := value.(map[string]any)
	if !ok {
		return "", append(findings, Finding{Severity: Error, Field: "metadata", Message: fmt.Sprintf("metadata must be a mapping, not %s", kind(value))})
	}
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		if _, ok := items[key].(string); !ok {
			findings = append(findings, Finding{Severity: Error, Field: "metadata", Message: fmt.Sprintf("metadata.%s must be a string; quote the value", key)})
		}
	}
	label, _ := items["version"].(string)
	return strings.TrimSpace(label), findings
}

func checkAllowedTools(value any, findings []Finding) []Finding {
	if value == nil {
		return findings
	}
	if _, ok := value.(string); !ok {
		return append(findings, Finding{Severity: Error, Field: "allowed-tools", Message: "allowed-tools must be a space-separated string such as 'Bash(git:*) Read', not a YAML list"})
	}
	return findings
}

func checkBody(document Document, findings []Finding) []Finding {
	if lines := len(strings.Split(strings.TrimRight(document.Body, "\r\n"), "\n")); lines > bodyLines {
		findings = append(findings, Finding{Severity: Warning, Field: "body", Message: fmt.Sprintf("SKILL.md body has %d lines; the specification recommends at most %d, so move details into referenced files", lines, bodyLines)})
	}
	if tokens := utf8.RuneCountInString(document.Body) / 4; tokens > bodyTokens {
		findings = append(findings, Finding{Severity: Warning, Field: "body", Message: fmt.Sprintf("SKILL.md body has about %d tokens (estimated); the specification recommends at most %d once loaded", tokens, bodyTokens)})
	}
	var messages []string
	for _, destination := range destinations(document.tree) {
		target, _, _ := strings.Cut(destination, "#")
		target = strings.TrimSpace(target)
		var message string
		switch {
		case target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:"):
			continue
		case strings.HasPrefix(target, "/") || strings.HasPrefix(target, ".."):
			message = fmt.Sprintf("Reference %q points outside the skill directory", target)
		case strings.Count(path.Clean(target), "/") > 1:
			message = fmt.Sprintf("Reference %q is more than one directory deep; the specification recommends keeping referenced files one level from SKILL.md", target)
		default:
			continue
		}
		if !slices.Contains(messages, message) {
			messages = append(messages, message)
		}
	}
	slices.Sort(messages)
	for _, message := range messages {
		findings = append(findings, Finding{Severity: Warning, Field: "references", Message: message})
	}
	return findings
}

func destinations(tree ast.Node) []string {
	var out []string
	_ = ast.Walk(tree, func(visited ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := visited.(type) {
		case *ast.Link:
			out = append(out, string(node.Destination))
		case *ast.Image:
			out = append(out, string(node.Destination))
		}
		return ast.WalkContinue, nil
	})
	return out
}

func kind(value any) string {
	switch value.(type) {
	case bool:
		return "a boolean"
	case int, int64, uint64, float64:
		return "a number"
	case []any:
		return "a list"
	case map[string]any:
		return "a mapping"
	}
	return fmt.Sprintf("%T", value)
}
