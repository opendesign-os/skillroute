package services

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/message/catalog"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

//go:embed scripts.schema.json
var ScriptsSchema []byte

var (
	scriptsValidator = compile()
	printer          = message.NewPrinter(language.Chinese, message.Catalog(translations()))
)

func compile() *jsonschema.Schema {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(ScriptsSchema))
	if err != nil {
		panic(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("scripts.schema.json", document); err != nil {
		panic(err)
	}
	return compiler.MustCompile("scripts.schema.json")
}

func translations() catalog.Catalog {
	builder := catalog.NewBuilder()
	for key, text := range map[string]string{
		"missing property %s":                  "缺少 %s",
		"missing properties %s":                "缺少 %s",
		"additional properties %s not allowed": "不支持字段 %s",
		"got %s, want %s":                      "类型是 %s，应为 %s",
		"value must be %s":                     "只能是 %s",
		"value must be one of %s":              "只能是 %s 之一",
		"%s does not match pattern %s":         "%s 不符合格式 %s",
		"minLength: got %d, want %d":           "长度 %d，至少 %d",
		"maxLength: got %d, want %d":           "长度 %d，最多 %d",
		"minimum: got %v, want %v":             "%v 小于下限 %v",
		"maximum: got %v, want %v":             "%v 超过上限 %v",
		"invalid propertyName %s":              "名称 %s 无效",
		"jsonschema validation failed with %s": "不符合 %s",
	} {
		if err := builder.SetString(language.Chinese, key, text); err != nil {
			panic(err)
		}
	}
	return builder
}

func malformed(message string) []value_objects.Finding {
	return []value_objects.Finding{{Severity: value_objects.Error, Field: value_objects.ScriptsFile, Message: message}}
}

func ParseScripts(data []byte, exists func(string) bool) (value_objects.Scripts, []value_objects.Finding) {
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, malformed("scripts.yaml 格式错误：" + err.Error())
	}
	if raw == nil {
		raw = map[string]any{}
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, malformed("scripts.yaml 只能包含字符串键和 JSON 能表示的值")
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
	if err != nil {
		return nil, malformed("scripts.yaml 格式错误：" + err.Error())
	}
	if err := scriptsValidator.Validate(value); err != nil {
		var invalid *jsonschema.ValidationError
		if !errors.As(err, &invalid) {
			return nil, malformed(err.Error())
		}
		return nil, violations(invalid)
	}
	var file struct {
		Scripts value_objects.Scripts `yaml:"scripts"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, malformed("scripts.yaml 格式错误：" + err.Error())
	}
	var findings []value_objects.Finding
	for _, name := range slices.Sorted(maps.Keys(file.Scripts)) {
		script := file.Scripts[name]
		findings = append(findings, reference(name, "path", script.Path, exists)...)
		if script.Lock != "" {
			findings = append(findings, reference(name, "lock", script.Lock, exists)...)
		}
	}
	return file.Scripts, findings
}

func violations(e *jsonschema.ValidationError) []value_objects.Finding {
	if len(e.Causes) == 0 {
		where := ""
		if len(e.InstanceLocation) > 0 {
			where = strings.Join(e.InstanceLocation, ".") + "："
		}
		return malformed("scripts.yaml 的 " + where + e.ErrorKind.LocalizedString(printer))
	}
	var findings []value_objects.Finding
	for _, cause := range e.Causes {
		findings = append(findings, violations(cause)...)
	}
	return findings
}

func reference(name, field, value string, exists func(string) bool) []value_objects.Finding {
	path, err := value_objects.CheckPath(value, map[string]struct{}{})
	switch {
	case err != nil:
		return malformed(fmt.Sprintf("脚本 %s 的 %s：%v", name, field, err))
	case !exists(path):
		return malformed(fmt.Sprintf("脚本 %s 的 %s 指向不存在的文件 %q", name, field, value))
	}
	return nil
}
