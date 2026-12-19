package policy

import (
	"encoding/json"

	"github.com/opendesign-os/skillroute/packages/go/iam"
)

const (
	Read    = "skills.skills.read"
	Inspect = "skills.versions.read"
	Write   = "skills.versions.write"
	Source  = "skills.sources.write"
	Approve = "skills.versions.review"
	Manage  = "skills.skills.manage"
	Enable  = "skills.availability.write"
	Certify = "skills.public.review"
	Stats   = "skills.stats.read"
	Calls   = "skills.calls.read"
	Evals   = "skills.evals.read"
	Rebuild = "skills.derived.rebuild"

	Skill   = "skill"
	Reader  = "reader"
	Request = "skills.enable"

	Console = "skillroute-console"
	Edge    = "skillroute-edge"

	Use    = "skills:use"
	Writer = "skills:write"
	Admin  = "skills:admin"

	Review  = "skills.review"
	Sharing = "skills.sharing"
	Space   = "skills.personal"
	Keep    = "skills.calls"
)

func Registry() iam.Registry {
	resources := []string{iam.KindNode, Skill, iam.KindSelf}
	permissions := []iam.Permission{
		{Name: Read, Scopes: resources, Deniable: true, Shared: true},
		{Name: Inspect, Scopes: resources, Deniable: true},
		{Name: Write, Scopes: resources, Deniable: true},
		{Name: Source, Scopes: []string{iam.KindNode, iam.KindSelf}, Deniable: true},
		{Name: Approve, Scopes: resources, Deniable: true},
		{Name: Manage, Scopes: resources, Deniable: true},
		{Name: Enable, Scopes: []string{iam.KindTenant, iam.KindSelf}, Deniable: true},
		{Name: Certify, Scopes: []string{iam.KindPlatform}, Deniable: true},
		{Name: Stats, Scopes: []string{iam.KindNode}, Deniable: true},
		{Name: Calls, Scopes: []string{iam.KindNode, iam.KindSelf}, Deniable: true},
		{Name: Evals, Scopes: []string{iam.KindPlatform}, Deniable: true},
		{Name: Rebuild, Scopes: []string{iam.KindPlatform}, Deniable: true},
	}
	all := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		all = append(all, permission.Name)
	}
	maintainer := []string{Read, Inspect, Write, Source, Stats}
	admin := append(append([]string{}, maintainer...), Approve, Manage, Enable, Calls, iam.BindingsRead, iam.BindingsWrite, iam.SettingsRead, iam.SettingsWrite)
	return iam.Registry{
		Permissions: permissions,
		Roles: []iam.Role{
			{Slug: Reader, Permissions: []string{Read}},
			{Slug: "maintainer", Permissions: maintainer},
			{Slug: "admin", Permissions: admin, Admin: true},
			{Slug: "analyst", Permissions: []string{Stats, Calls}},
			{Slug: "reviewer", Permissions: []string{Certify}},
		},
		Scopes: []iam.OAuthScope{
			{Name: Use, Permissions: []string{Read, Inspect}},
			{Name: Writer, Permissions: []string{Read, Inspect, Write}},
			{Name: Admin, Permissions: all},
		},
		Settings: []iam.Setting{
			{Name: Review, Default: json.RawMessage(`"manual"`), Personal: json.RawMessage(`"auto"`), Nodes: []string{iam.KindTenant, iam.KindNode}, Schema: json.RawMessage(`{"type":"string","enum":["manual","auto"]}`)},
			{Name: Sharing, Default: json.RawMessage(`"tenant"`), Nodes: []string{iam.KindTenant}, Schema: json.RawMessage(`{"type":"string","enum":["tenant","external"]}`)},
			{Name: Space, Default: json.RawMessage(`true`), Nodes: []string{iam.KindTenant}, Schema: json.RawMessage(`{"type":"boolean"}`)},
			{Name: Keep, Default: json.RawMessage(`90`), Nodes: []string{iam.KindTenant}, Schema: json.RawMessage(`{"type":"integer","minimum":30,"maximum":365}`)},
		},
		Requests:  []iam.RequestType{{Name: Request, Object: Skill, Permission: Enable}},
		Resources: []iam.Resource{{Type: Skill, Sharing: &iam.Sharing{Setting: Sharing, Value: json.RawMessage(`"external"`)}}},
		Clients:   []iam.Client{{ID: Console, Public: true, Scopes: []string{iam.Admin, Admin}}, {ID: Edge, Public: true, Scopes: []string{Use, Writer}}},
		Member:    []string{Read, Inspect, Write, Source, Approve, Manage, Enable, Calls},
	}
}
