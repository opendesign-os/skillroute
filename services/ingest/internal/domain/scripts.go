package domain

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

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

//go:embed scripts.schema.json
var scriptsSchema []byte

var (
	scriptsValidator = compile()
	printer          = message.NewPrinter(language.English)
)

func compile() *jsonschema.Schema {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(scriptsSchema))
	if err != nil {
		panic(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("scripts.schema.json", document); err != nil {
		panic(err)
	}
	return compiler.MustCompile("scripts.schema.json")
}

func malformed(message string) []Finding {
	return []Finding{{Severity: Error, Field: ScriptsFile, Message: message}}
}

func scripts(data []byte, listed func(string) bool) (Scripts, []Finding) {
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, malformed("scripts.yaml is not valid YAML: " + err.Error())
	}
	if raw == nil {
		raw = map[string]any{}
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, malformed("scripts.yaml may contain only string keys and JSON-compatible values")
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
	if err != nil {
		return nil, malformed("scripts.yaml is not valid: " + err.Error())
	}
	if err := scriptsValidator.Validate(value); err != nil {
		var invalid *jsonschema.ValidationError
		if !errors.As(err, &invalid) {
			return nil, malformed(err.Error())
		}
		return nil, violations(invalid)
	}
	var file struct {
		Scripts Scripts `json:"scripts"`
	}
	if err := json.Unmarshal(encoded, &file); err != nil {
		return nil, malformed("scripts.yaml is not valid: " + err.Error())
	}
	var findings []Finding
	for _, name := range slices.Sorted(maps.Keys(file.Scripts)) {
		findings = append(findings, reference(name, file.Scripts[name], listed)...)
	}
	return file.Scripts, findings
}

func violations(invalid *jsonschema.ValidationError) []Finding {
	if len(invalid.Causes) == 0 {
		where := ""
		if len(invalid.InstanceLocation) > 0 {
			where = " at " + strings.Join(invalid.InstanceLocation, ".")
		}
		return malformed("scripts.yaml" + where + ": " + invalid.ErrorKind.LocalizedString(printer))
	}
	var findings []Finding
	for _, cause := range invalid.Causes {
		findings = append(findings, violations(cause)...)
	}
	return findings
}

func reference(name string, script Script, listed func(string) bool) []Finding {
	path, err := skill.CheckPath(script.Path)
	switch {
	case err != nil:
		return malformed(fmt.Sprintf("Path of script %s: %v", name, err))
	case !listed(path):
		return malformed(fmt.Sprintf("Path of script %s points to a missing file %q", name, script.Path))
	}
	return nil
}
