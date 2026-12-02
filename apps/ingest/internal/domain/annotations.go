package domain

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	Author = "author"
	Rule   = "rule"
	Model  = "model"
)

var Fields = []string{"domain", "tags", "requires", "questions"}

type Requirement struct {
	Ref  string `json:"ref" doc:"技能名或 URI"`
	URI  string `json:"uri,omitempty" doc:"解析出的唯一技能 URI；解析不出时为空，留给人工确认"`
	From string `json:"from" enum:"author,rule,model" doc:"来源：作者声明、规则推断或模型生成"`
}

type Annotation struct {
	Domain    string        `json:"domain"`
	Tags      []string      `json:"tags"`
	Requires  []Requirement `json:"requires"`
	Questions []string      `json:"questions"`
	Model     string        `json:"model" doc:"生成用的模型；没有调用模型时为空"`
}

type Effective struct {
	Domain    string   `json:"domain"`
	Tags      []string `json:"tags"`
	Requires  []string `json:"requires"`
	Questions []string `json:"questions"`
}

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

func Combine(domains []string, description string, sources ...Annotation) Annotation {
	var out Annotation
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

func Normalize(a Annotation, domains []string, description string) Annotation {
	if !slices.Contains(domains, a.Domain) {
		a.Domain = ""
	}
	a.Tags = distinct(lower(a.Tags), tagLimit, tagLength)
	description = Fold(strings.TrimSpace(description))
	a.Questions = distinct(slices.DeleteFunc(slices.Clone(a.Questions), func(q string) bool {
		return Fold(strings.TrimSpace(q)) == description
	}), questionLimit, questionLength)
	requires := []Requirement{}
	seen := map[string]bool{}
	for _, r := range a.Requires {
		r.Ref = strings.Join(strings.Fields(r.Ref), " ")
		key := Fold(Path(r.Ref))
		if r.Ref == "" || seen[key] || utf8.RuneCountInString(r.Ref) > 200 || len(requires) == requireLimit {
			continue
		}
		seen[key] = true
		requires = append(requires, r)
	}
	a.Requires = requires
	return a
}

func Declare(doc Document) Annotation {
	a := Annotation{Domain: doc.Metadata("domain"), Tags: split(doc.Metadata("tags"), false)}
	for _, ref := range split(doc.Metadata("requires"), true) {
		a.Requires = append(a.Requires, Requirement{Ref: ref, From: Author})
	}
	return a
}

func Infer(c Content) Annotation {
	var a Annotation
	for _, f := range c.Files {
		if language, ok := languages[strings.ToLower(path.Ext(f.Path))]; ok && !slices.Contains(a.Tags, language) {
			a.Tags = append(a.Tags, language)
		}
	}
	slices.Sort(a.Tags)
	for _, ref := range referencePattern.FindAllString(c.Document.Body, -1) {
		a.Requires = append(a.Requires, Requirement{Ref: ref, From: Rule})
	}
	return a
}

func split(text string, spaces bool) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '，' || r == '、' || r == ';' || r == '；' || spaces && unicode.IsSpace(r)
	})
}

func Effect(a Annotation, overrides map[string]json.RawMessage) Effective {
	e := Effective{Domain: a.Domain, Tags: a.Tags, Questions: a.Questions, Requires: []string{}}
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

func Conflicts(a Annotation, overrides map[string]json.RawMessage) []string {
	generated := Effect(a, nil)
	values := map[string]any{"domain": generated.Domain, "tags": generated.Tags, "requires": generated.Requires, "questions": generated.Questions}
	fields := []string{}
	for _, field := range Fields {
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
				if !strings.HasPrefix(uri, Scheme) {
					return nil, fmt.Errorf("requires 只能填技能 URI（skill://…）：%q", uri)
				}
				if _, _, err := Split(uri); err != nil {
					return nil, err
				}
			}
		}
		normalized = clean
	default:
		return nil, fmt.Errorf("只能修正 %s", strings.Join(Fields, "、"))
	}
	return json.Marshal(normalized)
}

func CheckPrincipal(principal string) error {
	kind, name, _ := strings.Cut(principal, ":")
	switch {
	case kind == "user" && CheckOwner(name) == nil:
		return nil
	case kind == "team" && strings.Contains(name, "/") && CheckNamespace(name) == nil:
		return nil
	}
	return fmt.Errorf("授权对象 %q 无效：写作 user:<用户名> 或 team:<组织>/<团队>", principal)
}

func distinct(items []string, limit, length int) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, item := range items {
		item = strings.Join(strings.Fields(item), " ")
		key := Fold(item)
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
