package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const (
	KindPlatform = "platform"
	KindTenant   = "tenant"
	KindNode     = "node"
	KindSelf     = "self"
	KindRelative = "relative"
	KindResource = "resource"
)

type Permission struct {
	Name     string   `json:"name" doc:"Permission name in the form domain.resource.action, such as skills.skills.read; the iam domain belongs to IAM and each product uses its own"`
	Scopes   []string `json:"scopes" doc:"Scope kinds the permission takes effect on: platform, tenant, node, self, relative or a resource type"`
	Deniable bool     `json:"deniable" doc:"Whether deny bindings can withhold the permission; a deny binding has no effect on a permission that is not deniable, such as any iam permission"`
	Shared   bool     `json:"shared" doc:"Grantable to nodes of other tenants"`
	Human    bool     `json:"human" doc:"Grantable to members and groups only, never to keys"`
}

func (p Permission) Domain() string {
	domain, _, _ := strings.Cut(p.Name, ".")
	return domain
}

type Role struct {
	Slug        string   `json:"slug" doc:"Preset role identifier, unique across the registry, such as owner or reader; bindings use it as role_id with role_type preset"`
	Permissions []string `json:"permissions" doc:"Names of the permissions the role grants; superadmin holds every permission in the registry"`
	Admin       bool     `json:"admin" doc:"Granted to the creator of a new tenant"`
}

type OAuthScope struct {
	Name        string   `json:"name" doc:"Scope name a client requests, such as skills:use or iam:admin"`
	Permissions []string `json:"permissions" doc:"Permissions a token with the scope may use; a token can use only permissions listed by one of its scopes, and only where the caller holds them"`
}

type Setting struct {
	Name     string          `json:"name" doc:"Setting name, such as iam.keys.lifetime or skills.review"`
	Default  json.RawMessage `json:"default" doc:"Default value as JSON, in effect when neither the node nor any node above it sets the setting"`
	Personal json.RawMessage `json:"personal,omitempty" doc:"Value in personal spaces, which do not inherit"`
	Nodes    []string        `json:"nodes" doc:"Node kinds the setting can be set on: platform, tenant or node"`
	Schema   json.RawMessage `json:"schema" doc:"JSON Schema of the value"`
}

type RequestType struct {
	Name       string `json:"name" doc:"Request type name, such as iam.access or skills.enable"`
	Object     string `json:"object" doc:"Object type the request is about"`
	Permission string `json:"permission" doc:"Permission the approver needs on the object"`
}

type Sharing struct {
	Setting string          `json:"setting" doc:"Setting that decides whether the resource can be granted to nodes of other tenants"`
	Value   json.RawMessage `json:"value" doc:"Value of the setting that allows it"`
}

type Resource struct {
	Type    string   `json:"type" doc:"Resource type name, such as skill: the scope_type of bindings on a resource of this type, and a scope kind of the permissions that take effect on resources"`
	Sharing *Sharing `json:"sharing,omitempty" doc:"Absent when the resource is never granted to nodes of other tenants"`
}

type Client struct {
	ID     string   `json:"id" doc:"OAuth client ID under which the login service registers the client, such as skillroute-console or skillroute-edge"`
	Public bool     `json:"public" doc:"true for a public client, which has no client secret, such as the console and Edge; false for a confidential client"`
	Scopes []string `json:"scopes" doc:"OAuth scopes the first-party client requests; the login service adds openid, profile, email and offline_access itself"`
}

type Registry struct {
	Permissions []Permission  `json:"permissions"`
	Roles       []Role        `json:"roles"`
	Scopes      []OAuthScope  `json:"scopes"`
	Settings    []Setting     `json:"settings"`
	Requests    []RequestType `json:"requests"`
	Resources   []Resource    `json:"resources"`
	Clients     []Client      `json:"clients"`
	Member      []string      `json:"member" doc:"Permissions of the implicit member role on relative:self"`
}

func (r *Registry) Merge(other Registry) {
	r.Permissions = append(r.Permissions, other.Permissions...)
	r.Roles = append(r.Roles, other.Roles...)
	r.Scopes = append(r.Scopes, other.Scopes...)
	r.Settings = append(r.Settings, other.Settings...)
	r.Requests = append(r.Requests, other.Requests...)
	r.Resources = append(r.Resources, other.Resources...)
	r.Clients = append(r.Clients, other.Clients...)
	r.Member = append(r.Member, other.Member...)
}

func (r *Registry) Permission(name string) (Permission, bool) {
	index := slices.IndexFunc(r.Permissions, func(permission Permission) bool { return permission.Name == name })
	if index < 0 {
		return Permission{}, false
	}
	return r.Permissions[index], true
}

func (r *Registry) Validate() error {
	seen := map[string]bool{}
	for _, role := range r.Roles {
		if seen[role.Slug] {
			return fmt.Errorf("role %s is declared more than once", role.Slug)
		}
		seen[role.Slug] = true
	}
	return nil
}

func (r *Registry) Role(slug string) (Role, bool) {
	index := slices.IndexFunc(r.Roles, func(role Role) bool { return role.Slug == slug })
	if index < 0 {
		return Role{}, false
	}
	return r.Roles[index], true
}

func (r *Registry) Setting(name string) (Setting, bool) {
	index := slices.IndexFunc(r.Settings, func(setting Setting) bool { return setting.Name == name })
	if index < 0 {
		return Setting{}, false
	}
	return r.Settings[index], true
}

func (r *Registry) Request(name string) (RequestType, bool) {
	index := slices.IndexFunc(r.Requests, func(request RequestType) bool { return request.Name == name })
	if index < 0 {
		return RequestType{}, false
	}
	return r.Requests[index], true
}

func (r *Registry) Resource(kind string) bool {
	return slices.ContainsFunc(r.Resources, func(resource Resource) bool { return resource.Type == kind })
}

func (r *Registry) Sharing(kind string) *Sharing {
	index := slices.IndexFunc(r.Resources, func(resource Resource) bool { return resource.Type == kind })
	if index < 0 {
		return nil
	}
	return r.Resources[index].Sharing
}

func (r *Registry) Admins() []string {
	var slugs []string
	for _, role := range r.Roles {
		if role.Admin {
			slugs = append(slugs, role.Slug)
		}
	}
	return slugs
}

func (r *Registry) Allowed(scopes []string) map[string]bool {
	allowed := map[string]bool{}
	for _, scope := range r.Scopes {
		if slices.Contains(scopes, scope.Name) {
			for _, permission := range scope.Permissions {
				allowed[permission] = true
			}
		}
	}
	return allowed
}

func (r *Registry) Needed(permission string) []string {
	var names []string
	for _, scope := range r.Scopes {
		if slices.Contains(scope.Permissions, permission) {
			names = append(names, scope.Name)
		}
	}
	return names
}

func (r *Registry) Domain(domain string) []string {
	var names []string
	for _, permission := range r.Permissions {
		if permission.Domain() == domain {
			names = append(names, permission.Name)
		}
	}
	return names
}
