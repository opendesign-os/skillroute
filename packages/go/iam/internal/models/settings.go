package models

import (
	"encoding/json"
)

type Setting struct {
	Name   string          `json:"name" doc:"Setting name from the registry, such as iam.keys.lifetime"`
	Value  json.RawMessage `json:"value" doc:"Effective value as JSON: the personal-space value, the value set on the node or its nearest ancestor, or the registry default"`
	NodeID *int64          `json:"node_id" doc:"Node the effective value is set on; null when the default or the personal-space value applies"`
}

type Settings struct {
	Settings []Setting `json:"settings" doc:"Every setting of the registry with its effective value on the node"`
}

type SettingPath struct {
	NodePath
	Name string `path:"name" doc:"Setting name, such as iam.keys.lifetime"`
}

type SettingValue struct {
	Value json.RawMessage `json:"value" doc:"Value matching the JSON Schema the registry declares for the setting"`
}

type PutSettingInput struct {
	SettingPath
	Body SettingValue
}
