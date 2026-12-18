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
	Permissions []Permission   `json:"permissions" doc:"Every permission of IAM and the products, with the scope kinds it takes effect on"`
	Roles       []Preset       `json:"roles" doc:"Preset roles, bound with role_type preset"`
	Scopes      []OAuthScope   `json:"scopes" doc:"OAuth scopes and the permissions each one lets a token use"`
	Settings    []SettingType  `json:"settings" doc:"Settings with their default, the nodes they can be set on and the JSON Schema of their value"`
	Requests    []RequestType  `json:"requests" doc:"Request types, the object type each is about and the permission an approver needs"`
	Resources   []ResourceType `json:"resources" doc:"Product resource types that bindings, checks and requests can name"`
	Clients     []Client       `json:"clients" doc:"First-party OAuth clients, which the iam.clients setting never blocks"`
	Member      []string       `json:"member" doc:"Permissions of the implicit member role on relative:self"`
}
