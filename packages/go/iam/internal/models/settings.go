package models

import (
	"encoding/json"
)

type Setting struct {
	Name   string          `json:"name"`
	Value  json.RawMessage `json:"value" doc:"Effective value"`
	NodeID *int64          `json:"node_id" doc:"Node the effective value is set on; null when the default or the personal-space value applies"`
}

type Settings struct {
	Settings []Setting `json:"settings"`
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
