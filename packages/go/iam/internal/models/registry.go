package models

import (
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
)

type Permission domain.Permission

type Preset domain.Role

type OAuthScope domain.OAuthScope

type SettingType domain.Setting

type RequestType domain.RequestType

type ResourceType domain.Resource

type Client domain.Client

type Registry struct {
	Permissions []Permission   `json:"permissions"`
	Roles       []Preset       `json:"roles" doc:"Preset roles, bound with role_type preset"`
	Scopes      []OAuthScope   `json:"scopes"`
	Settings    []SettingType  `json:"settings"`
	Requests    []RequestType  `json:"requests"`
	Resources   []ResourceType `json:"resources"`
	Clients     []Client       `json:"clients"`
	Member      []string       `json:"member" doc:"Permissions of the implicit member role on relative:self"`
}
