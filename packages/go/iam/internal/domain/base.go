package domain

import (
	"encoding/json"
	"slices"
	"strings"
)

const (
	PlatformAdmin = "platform-admin"
	Access        = "iam.access"
	Admin         = "iam:admin"
	Lifetime      = "iam.keys.lifetime"
	Clients       = "iam.clients"

	NodesRead     = "iam.nodes.read"
	NodesWrite    = "iam.nodes.write"
	MembersRead   = "iam.members.read"
	MembersWrite  = "iam.members.write"
	GroupsRead    = "iam.groups.read"
	GroupsWrite   = "iam.groups.write"
	KeysRead      = "iam.keys.read"
	KeysWrite     = "iam.keys.write"
	RolesRead     = "iam.roles.read"
	RolesWrite    = "iam.roles.write"
	BindingsRead  = "iam.bindings.read"
	BindingsWrite = "iam.bindings.write"
	SettingsRead  = "iam.settings.read"
	SettingsWrite = "iam.settings.write"
	AuditsRead    = "iam.audits.read"
	PlatformWrite = "iam.platform.write"
	Impersonate   = "iam.members.impersonate"
)

var platform = []string{PlatformWrite, "iam.accounts.write", Impersonate, "iam.events.read", "iam.registry.write"}

func Base() Registry {
	nodes := []string{KindNode}
	tenants := []string{KindTenant}
	resources := []string{KindNode, KindResource}
	permissions := []Permission{
		{Name: NodesRead, Scopes: nodes},
		{Name: NodesWrite, Scopes: nodes},
		{Name: MembersRead, Scopes: []string{KindNode, KindRelative, KindSelf}},
		{Name: MembersWrite, Scopes: nodes},
		{Name: GroupsRead, Scopes: tenants},
		{Name: GroupsWrite, Scopes: tenants},
		{Name: KeysRead, Scopes: tenants},
		{Name: KeysWrite, Scopes: tenants},
		{Name: RolesRead, Scopes: tenants},
		{Name: RolesWrite, Scopes: tenants},
		{Name: BindingsRead, Scopes: resources},
		{Name: BindingsWrite, Scopes: resources},
		{Name: SettingsRead, Scopes: nodes},
		{Name: SettingsWrite, Scopes: nodes},
		{Name: AuditsRead, Scopes: []string{KindNode, KindSelf}},
		{Name: "iam.providers.read", Scopes: tenants},
		{Name: "iam.providers.write", Scopes: tenants},
		{Name: "iam.scim.write", Scopes: tenants},
		{Name: "iam.accounts.create", Scopes: []string{KindPlatform}},
		{Name: PlatformWrite, Scopes: []string{KindPlatform}, Human: true},
		{Name: "iam.accounts.write", Scopes: []string{KindPlatform}, Human: true},
		{Name: Impersonate, Scopes: []string{KindPlatform}, Human: true},
		{Name: "iam.events.read", Scopes: []string{KindPlatform}},
		{Name: "iam.registry.write", Scopes: []string{KindPlatform}},
	}
	var admin, auditor []string
	for _, permission := range permissions {
		if slices.Contains(platform, permission.Name) {
			continue
		}
		admin = append(admin, permission.Name)
		if strings.HasSuffix(permission.Name, ".read") {
			auditor = append(auditor, permission.Name)
		}
	}
	return Registry{
		Permissions: permissions,
		Roles: []Role{
			{Slug: "iam-admin", Permissions: admin, Admin: true},
			{Slug: "iam-auditor", Permissions: auditor},
			{Slug: PlatformAdmin},
			{Slug: "iam-sync", Permissions: []string{"iam.events.read", "iam.registry.write"}},
		},
		Settings: []Setting{
			{Name: Lifetime, Default: json.RawMessage(`365`), Nodes: []string{KindPlatform, KindTenant}, Schema: json.RawMessage(`{"type":"integer","minimum":1,"maximum":365}`)},
			{Name: Clients, Default: json.RawMessage(`["*"]`), Nodes: []string{KindPlatform, KindTenant}, Schema: json.RawMessage(`{"type":"array","items":{"type":"string","minLength":1},"minItems":1}`)},
		},
		Requests: []RequestType{{Name: Access, Object: TypeNode, Permission: BindingsWrite}},
		Member:   []string{MembersRead, AuditsRead},
	}
}

func Build(products ...Registry) Registry {
	registry := Base()
	for _, product := range products {
		registry.Merge(product)
	}
	var all []string
	for index, permission := range registry.Permissions {
		all = append(all, permission.Name)
		if slices.Contains(permission.Scopes, KindResource) {
			for _, resource := range registry.Resources {
				registry.Permissions[index].Scopes = append(registry.Permissions[index].Scopes, resource.Type)
			}
		}
	}
	for index, role := range registry.Roles {
		if role.Slug == PlatformAdmin {
			registry.Roles[index].Permissions = all
		}
	}
	registry.Scopes = append(registry.Scopes, OAuthScope{Name: Admin, Permissions: registry.Domain("iam")})
	return registry
}
