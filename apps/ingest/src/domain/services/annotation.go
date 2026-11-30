package services

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

const (
	tagLimit       = 8
	questionLimit  = 10
	requireLimit   = 10
	overrideLimit  = 20
	tagLength      = 64
	questionLength = 500
)

var (
	languages = map[string]string{
		".py": "python", ".js": "javascript", ".mjs": "javascript", ".cjs": "javascript", ".ts": "typescript",
		".sh": "shell", ".bash": "shell", ".zsh": "shell", ".ps1": "powershell", ".rb": "ruby", ".pl": "perl",
		".php": "php", ".lua": "lua", ".go": "go", ".rs": "rust", ".java": "java",
	}
	referencePattern = regexp.MustCompile(`skill://[a-z0-9][a-z0-9._/-]*[a-z0-9]`)
)

func Combine(domains []string, description string, sources ...value_objects.Annotation) value_objects.Annotation {
	var out value_objects.Annotation
	for _, a := range sources {
		if out.Domain == "" && slices.Contains(domains, a.Domain) {
			out.Domain = a.Domain
		}
		out.Tags = append(out.Tags, a.Tags...)
		out.Requires = append(out.Requires, a.Requires...)
		out.Questions = append(out.Questions, a.Questions...)
		if a.Model != "" {
			out.Model = a.Model
		}
	}
	return Normalize(out, domains, description)
}

func Normalize(a value_objects.Annotation, domains []string, description string) value_objects.Annotation {
	if !slices.Contains(domains, a.Domain) {
		a.Domain = ""
	}
	a.Tags = distinct(lower(a.Tags), tagLimit, tagLength)
	description = value_objects.Fold(strings.TrimSpace(description))
	a.Questions = distinct(slices.DeleteFunc(slices.Clone(a.Questions), func(q string) bool {
		return value_objects.Fold(strings.TrimSpace(q)) == description
	}), questionLimit, questionLength)
	requires := []value_objects.Requirement{}
	seen := map[string]bool{}
	for _, r := range a.Requires {
		r.Ref = strings.Join(strings.Fields(r.Ref), " ")
		key := value_objects.Fold(value_objects.Path(r.Ref))
		if r.Ref == "" || seen[key] || utf8.RuneCountInString(r.Ref) > 200 || len(requires) == requireLimit {
			continue
		}
		seen[key] = true
		requires = append(requires, r)
	}
	a.Requires = requires
	return a
}

func Declare(doc value_objects.Document) value_objects.Annotation {
	a := value_objects.Annotation{Domain: doc.Metadata("domain"), Tags: split(doc.Metadata("tags"), false)}
	for _, ref := range split(doc.Metadata("requires"), true) {
		a.Requires = append(a.Requires, value_objects.Requirement{Ref: ref, From: value_objects.Author})
	}
	return a
}

func Infer(c value_objects.Content) value_objects.Annotation {
	var a value_objects.Annotation
	for _, f := range c.Files {
		if language, ok := languages[strings.ToLower(path.Ext(f.Path))]; ok && !slices.Contains(a.Tags, language) {
			a.Tags = append(a.Tags, language)
		}
	}
	slices.Sort(a.Tags)
	for _, ref := range referencePattern.FindAllString(c.Document.Body, -1) {
		a.Requires = append(a.Requires, value_objects.Requirement{Ref: ref, From: value_objects.Rule})
	}
	return a
}

func split(text string, spaces bool) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '，' || r == '、' || r == ';' || r == '；' || spaces && unicode.IsSpace(r)
	})
}

func Effect(a value_objects.Annotation, overrides map[string]json.RawMessage) value_objects.Effective {
	e := value_objects.Effective{Domain: a.Domain, Tags: a.Tags, Questions: a.Questions, Requires: []string{}}
	for _, r := range a.Requires {
		if r.URI != "" {
			e.Requires = append(e.Requires, r.URI)
		}
	}
	targets := map[string]any{"domain": &e.Domain, "tags": &e.Tags, "requires": &e.Requires, "questions": &e.Questions}
	for field, target := range targets {
		if raw, ok := overrides[field]; ok {
			_ = json.Unmarshal(raw, target)
		}
	}
	e.Tags, e.Requires, e.Questions = empty(e.Tags), empty(e.Requires), empty(e.Questions)
	return e
}

func Conflicts(a value_objects.Annotation, overrides map[string]json.RawMessage) []string {
	generated := Effect(a, nil)
	values := map[string]any{"domain": generated.Domain, "tags": generated.Tags, "requires": generated.Requires, "questions": generated.Questions}
	fields := []string{}
	for _, field := range value_objects.Fields {
		raw, ok := overrides[field]
		if !ok {
			continue
		}
		model, _ := json.Marshal(values[field])
		if canonical(raw) != canonical(model) {
			fields = append(fields, field)
		}
	}
	return fields
}

func CheckOverride(field string, value json.RawMessage, domains []string) (json.RawMessage, error) {
	var normalized any
	switch field {
	case "domain":
		var domain string
		if json.Unmarshal(value, &domain) != nil || !slices.Contains(domains, domain) {
			return nil, fmt.Errorf("domain 必须是领域列表中的一个：%s", strings.Join(domains, "、"))
		}
		normalized = domain
	case "tags", "requires", "questions":
		var items []string
		if json.Unmarshal(value, &items) != nil {
			return nil, fmt.Errorf("%s 必须是字符串数组", field)
		}
		limit, length := overrideLimit, questionLength
		if field == "tags" {
			items, limit, length = lower(items), tagLimit, tagLength
		}
		clean := distinct(items, limit+1, length)
		if len(clean) > limit {
			return nil, fmt.Errorf("%s 最多 %d 项", field, limit)
		}
		if field == "requires" {
			for _, uri := range clean {
				if !strings.HasPrefix(uri, value_objects.Scheme) {
					return nil, fmt.Errorf("requires 只能填技能 URI（skill://…）：%q", uri)
				}
				if _, _, err := value_objects.Split(uri); err != nil {
					return nil, err
				}
			}
		}
		normalized = clean
	default:
		return nil, fmt.Errorf("只能修正 %s", strings.Join(value_objects.Fields, "、"))
	}
	return json.Marshal(normalized)
}

func CheckPrincipal(principal string) error {
	kind, name, _ := strings.Cut(principal, ":")
	switch {
	case kind == "user" && value_objects.CheckOwner(name) == nil:
		return nil
	case kind == "team" && strings.Contains(name, "/") && value_objects.CheckNamespace(name) == nil:
		return nil
	}
	return fmt.Errorf("授权对象 %q 无效：写作 user:<用户名> 或 team:<组织>/<团队>", principal)
}

func distinct(items []string, limit, length int) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, item := range items {
		item = strings.Join(strings.Fields(item), " ")
		key := value_objects.Fold(item)
		if item == "" || seen[key] || utf8.RuneCountInString(item) > length {
			continue
		}
		seen[key] = true
		out = append(out, item)
		if len(out) == limit {
			break
		}
	}
	return out
}

func lower(items []string) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = strings.ToLower(item)
	}
	return out
}

func empty(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

func canonical(raw []byte) string {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return string(raw)
	}
	out, _ := json.Marshal(value)
	return string(out)
}
