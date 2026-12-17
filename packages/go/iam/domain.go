package iam

import (
	"context"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/services"
)

type (
	Caller       = domain.Caller
	Member       = domain.Member
	Key          = domain.Key
	Node         = domain.Node
	Tree         = domain.Tree
	Reference    = domain.Reference
	Target       = domain.Target
	Coverage     = domain.Coverage
	Item         = domain.Item
	Decision     = domain.Decision
	Registry     = domain.Registry
	Permission   = domain.Permission
	Role         = domain.Role
	OAuthScope   = domain.OAuthScope
	Setting      = domain.Setting
	RequestType  = domain.RequestType
	Resource     = domain.Resource
	Sharing      = domain.Sharing
	Client       = domain.Client
	Hooks        = services.Hooks
	Record       = services.Record
	Request      = models.Request
	Group        = models.Group
	Audit        = models.Audit
	Audits       = models.Audits
	HistoryQuery = models.HistoryQuery
)

const (
	TypeMember   = domain.TypeMember
	TypeGroup    = domain.TypeGroup
	TypeKey      = domain.TypeKey
	TypeNode     = domain.TypeNode
	TypeRelative = domain.TypeRelative
	TypePreset   = domain.TypePreset
	TypeRole     = domain.TypeRole
	TypeSystem   = domain.TypeSystem
	Self         = domain.Self
	Allow        = domain.Allow
	Deny         = domain.Deny
	Root         = domain.Root
	Everyone     = domain.Everyone

	KindPlatform = domain.KindPlatform
	KindTenant   = domain.KindTenant
	KindNode     = domain.KindNode
	KindSelf     = domain.KindSelf
	KindRelative = domain.KindRelative
	KindResource = domain.KindResource

	Personal = domain.Personal
	Active   = domain.Active
	Archived = domain.Archived
	Inactive = domain.Inactive
	Invited  = domain.Invited
	Guest    = domain.Guest

	SystemKey = domain.SystemKey
	TenantKey = domain.TenantKey
	UserKey   = domain.UserKey

	PlatformAdmin = domain.PlatformAdmin
	Access        = domain.Access
	Admin         = domain.Admin

	NodesRead     = domain.NodesRead
	NodesWrite    = domain.NodesWrite
	MembersRead   = domain.MembersRead
	MembersWrite  = domain.MembersWrite
	GroupsRead    = domain.GroupsRead
	GroupsWrite   = domain.GroupsWrite
	KeysRead      = domain.KeysRead
	KeysWrite     = domain.KeysWrite
	RolesRead     = domain.RolesRead
	RolesWrite    = domain.RolesWrite
	BindingsRead  = domain.BindingsRead
	BindingsWrite = domain.BindingsWrite
	SettingsRead  = domain.SettingsRead
	SettingsWrite = domain.SettingsWrite
	AuditsRead    = domain.AuditsRead
	PlatformWrite = domain.PlatformWrite
	Impersonate   = domain.Impersonate

	Success = services.Success
	Denied  = services.Denied
)

func NewContext(ctx context.Context, caller Caller) context.Context {
	return domain.NewContext(ctx, caller)
}

func FromContext(ctx context.Context) Caller {
	return domain.FromContext(ctx)
}

func Build(products ...Registry) Registry {
	return domain.Build(products...)
}

func Parse(text string) (Reference, error) {
	return domain.Parse(text)
}

func Below(path, ancestor string) bool {
	return domain.Below(path, ancestor)
}

func Depth(path string) int {
	return domain.Depth(path)
}

func Head(path string, depth int) string {
	return domain.Head(path, depth)
}

func Last(path string) string {
	return domain.Last(path)
}
