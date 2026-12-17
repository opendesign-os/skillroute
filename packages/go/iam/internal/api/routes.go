package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func register(session, secured huma.API, handler *handlers) {
	caller := "Caller"
	huma.Register(secured, huma.Operation{OperationID: "get-me", Method: http.MethodGet, Path: "/me", Summary: "Caller: account, tenant, member, groups, key, impersonation and the permissions in effect with their scopes", Tags: []string{caller}, Errors: []int{401}}, handler.GetMe)
	huma.Register(secured, huma.Operation{OperationID: "get-registry", Method: http.MethodGet, Path: "/registry", Summary: "Registry of permissions, preset roles, OAuth scopes, settings, request types, resource types and clients", Tags: []string{caller}, Errors: []int{401}}, handler.GetRegistry)

	nodes := "Nodes"
	huma.Register(secured, huma.Operation{OperationID: "list-nodes", Method: http.MethodGet, Path: "/nodes", Summary: "Nodes the caller can read, sorted by slug path (iam.nodes.read)", Tags: []string{nodes}, Errors: []int{401}}, handler.ListNodes)
	huma.Register(secured, huma.Operation{OperationID: "create-node", Method: http.MethodPost, Path: "/nodes", Summary: "Create a node below a parent; below the platform it is a tenant (iam.nodes.write on the parent)", Tags: []string{nodes}, Errors: []int{401, 403, 409, 415}, DefaultStatus: http.StatusCreated}, handler.CreateNode)
	huma.Register(secured, huma.Operation{OperationID: "update-node", Method: http.MethodPatch, Path: "/nodes/{node}", Summary: "Rename, move inside the tenant, retype or archive a node; old slug paths stay as aliases (iam.nodes.write on the node and the new parent)", Tags: []string{nodes}, Errors: []int{401, 403, 404, 409, 415}}, handler.UpdateNode)
	huma.Register(secured, huma.Operation{OperationID: "delete-node", Method: http.MethodDelete, Path: "/nodes/{node}", Summary: "Delete a node without child nodes, members, groups, custom roles, active keys or product contents (iam.nodes.write)", Tags: []string{nodes}, Errors: []int{401, 403, 404, 409}}, handler.DeleteNode)

	members := "Members"
	huma.Register(secured, huma.Operation{OperationID: "list-members", Method: http.MethodGet, Path: "/members", Summary: "Search and filter the members the caller can read (iam.members.read)", Tags: []string{members}, Errors: []int{401}}, handler.ListMembers)
	huma.Register(secured, huma.Operation{OperationID: "get-member", Method: http.MethodGet, Path: "/members/{member}", Summary: "Member detail (iam.members.read)", Tags: []string{members}, Errors: []int{401, 404}}, handler.GetMember)
	huma.Register(secured, huma.Operation{OperationID: "invite-member", Method: http.MethodPost, Path: "/members", Summary: "Invite a person by email; the login service emails the invitation, which expires after 7 days (iam.members.write)", Tags: []string{members}, Errors: []int{401, 403, 409, 415}, DefaultStatus: http.StatusCreated}, handler.InviteMember)
	huma.Register(secured, huma.Operation{OperationID: "update-member", Method: http.MethodPatch, Path: "/members/{member}", Summary: "Change the type, status, node or manager of a member; deactivation revokes their user keys (iam.members.write)", Tags: []string{members}, Errors: []int{401, 403, 404, 409, 415}}, handler.UpdateMember)
	huma.Register(secured, huma.Operation{OperationID: "delete-member", Method: http.MethodDelete, Path: "/members/{member}", Summary: "Withdraw an invitation; other members are deactivated instead (iam.members.write)", Tags: []string{members}, Errors: []int{401, 403, 404, 409}}, handler.DeleteMember)

	groups := "Groups"
	huma.Register(secured, huma.Operation{OperationID: "list-groups", Method: http.MethodGet, Path: "/groups", Summary: "Groups of a tenant (iam.groups.read)", Tags: []string{groups}, Errors: []int{401, 403}}, handler.ListGroups)
	huma.Register(secured, huma.Operation{OperationID: "create-group", Method: http.MethodPost, Path: "/groups", Summary: "Create a group (iam.groups.write)", Tags: []string{groups}, Errors: []int{401, 403, 409, 415}, DefaultStatus: http.StatusCreated}, handler.CreateGroup)
	huma.Register(secured, huma.Operation{OperationID: "update-group", Method: http.MethodPatch, Path: "/groups/{group}", Summary: "Rename a group (iam.groups.write)", Tags: []string{groups}, Errors: []int{401, 403, 404, 415}}, handler.UpdateGroup)
	huma.Register(secured, huma.Operation{OperationID: "delete-group", Method: http.MethodDelete, Path: "/groups/{group}", Summary: "Delete a group and its bindings (iam.groups.write, and the right to remove every binding of the group)", Tags: []string{groups}, Errors: []int{401, 403, 404}}, handler.DeleteGroup)
	huma.Register(secured, huma.Operation{OperationID: "list-group-members", Method: http.MethodGet, Path: "/groups/{group}/members", Summary: "Members of a group (iam.groups.read)", Tags: []string{groups}, Errors: []int{401, 404}}, handler.ListMemberships)
	huma.Register(secured, huma.Operation{OperationID: "add-group-member", Method: http.MethodPut, Path: "/groups/{group}/members/{member}", Summary: "Add a member of the tenant to a group (iam.groups.write, and the right to grant every binding of the group)", Tags: []string{groups}, Errors: []int{401, 403, 404}}, handler.AddMembership)
	huma.Register(secured, huma.Operation{OperationID: "remove-group-member", Method: http.MethodDelete, Path: "/groups/{group}/members/{member}", Summary: "Remove a member from a group (iam.groups.write, and the right to grant every binding of the group)", Tags: []string{groups}, Errors: []int{401, 403, 404}}, handler.RemoveMembership)

	keys := "Keys"
	huma.Register(secured, huma.Operation{OperationID: "list-keys", Method: http.MethodGet, Path: "/keys", Summary: "Keys of a tenant or the platform (iam.keys.read); without it, the caller's own user keys", Tags: []string{keys}, Errors: []int{401, 403}}, handler.ListKeys)
	huma.Register(secured, huma.Operation{OperationID: "create-key", Method: http.MethodPost, Path: "/keys", Summary: "Create a key; the full key is returned only now (system: iam.platform.write; tenant: iam.keys.write, people and system keys; user: the member signed in)", Tags: []string{keys}, Errors: []int{401, 403, 404, 409, 415}, DefaultStatus: http.StatusCreated}, handler.CreateKey)
	huma.Register(secured, huma.Operation{OperationID: "rotate-key", Method: http.MethodPost, Path: "/keys/{key}/rotate", Summary: "Replace the value and expiry of a key, keeping its ID, grants and the keys it issued; the old value stops working at once", Tags: []string{keys}, Errors: []int{401, 403, 404, 409}}, handler.RotateKey)
	huma.Register(secured, huma.Operation{OperationID: "revoke-key", Method: http.MethodPost, Path: "/keys/{key}/revoke", Summary: "Revoke a key and the keys it issued (iam.keys.write, iam.platform.write for system keys; owners revoke their user keys)", Tags: []string{keys}, Errors: []int{401, 403, 404, 409}}, handler.RevokeKey)

	roles := "Roles"
	huma.Register(secured, huma.Operation{OperationID: "list-roles", Method: http.MethodGet, Path: "/roles", Summary: "Custom roles of a tenant; preset roles are in the registry (iam.roles.read)", Tags: []string{roles}, Errors: []int{401, 403}}, handler.ListRoles)
	huma.Register(secured, huma.Operation{OperationID: "create-role", Method: http.MethodPost, Path: "/roles", Summary: "Create a custom role from permissions the caller holds on the tenant (iam.roles.write)", Tags: []string{roles}, Errors: []int{401, 403, 409, 415}, DefaultStatus: http.StatusCreated}, handler.CreateRole)
	huma.Register(secured, huma.Operation{OperationID: "update-role", Method: http.MethodPatch, Path: "/roles/{role}", Summary: "Rename a custom role or replace its permissions, which changes every binding of it (iam.roles.write)", Tags: []string{roles}, Errors: []int{401, 403, 404, 415}}, handler.UpdateRole)
	huma.Register(secured, huma.Operation{OperationID: "delete-role", Method: http.MethodDelete, Path: "/roles/{role}", Summary: "Delete a custom role no binding uses (iam.roles.write)", Tags: []string{roles}, Errors: []int{401, 403, 404, 409}}, handler.DeleteRole)

	bindings := "Bindings"
	huma.Register(secured, huma.Operation{OperationID: "list-bindings", Method: http.MethodGet, Path: "/bindings", Summary: "Bindings and deny rules the caller can read, or every binding in effect on one scope (iam.bindings.read)", Tags: []string{bindings}, Errors: []int{401, 403, 404}}, handler.ListBindings)
	huma.Register(secured, huma.Operation{OperationID: "create-binding", Method: http.MethodPost, Path: "/bindings", Summary: "Grant a role on a scope, or add a deny rule; an existing binding with the same principal, role, scope and effect is replaced (iam.bindings.write on the scope, iam.platform.write for the platform and for everyone, plus every granted permission)", Tags: []string{bindings}, Errors: []int{401, 403, 404, 409, 415}, DefaultStatus: http.StatusCreated}, handler.CreateBinding)
	huma.Register(secured, huma.Operation{OperationID: "delete-binding", Method: http.MethodDelete, Path: "/bindings/{binding}", Summary: "Remove a binding or deny rule (iam.bindings.write on the scope, iam.platform.write for the platform and for everyone)", Tags: []string{bindings}, Errors: []int{401, 403, 404}}, handler.DeleteBinding)

	settings := "Settings"
	huma.Register(secured, huma.Operation{OperationID: "list-settings", Method: http.MethodGet, Path: "/nodes/{node}/settings", Summary: "Effective value of every setting on a node and the node it is set on (iam.settings.read)", Tags: []string{settings}, Errors: []int{401, 403, 404}}, handler.ListSettings)
	huma.Register(secured, huma.Operation{OperationID: "put-setting", Method: http.MethodPut, Path: "/nodes/{node}/settings/{name}", Summary: "Set a setting on a node (iam.settings.write; iam.platform.write on the platform)", Tags: []string{settings}, Errors: []int{401, 403, 404, 409, 415}}, handler.PutSetting)
	huma.Register(secured, huma.Operation{OperationID: "delete-setting", Method: http.MethodDelete, Path: "/nodes/{node}/settings/{name}", Summary: "Remove a setting from a node so that it inherits again (iam.settings.write; iam.platform.write on the platform)", Tags: []string{settings}, Errors: []int{401, 403, 404, 409}}, handler.DeleteSetting)

	requests := "Requests"
	huma.Register(secured, huma.Operation{OperationID: "list-requests", Method: http.MethodGet, Path: "/requests", Summary: "Requests the caller made or can decide, newest first", Tags: []string{requests}, Errors: []int{401}}, handler.ListRequests)
	huma.Register(secured, huma.Operation{OperationID: "create-request", Method: http.MethodPost, Path: "/requests", Summary: "Request a change the caller cannot make, such as access to a role for a while; it expires after 7 days", Tags: []string{requests}, Errors: []int{401, 403, 404, 409, 415}, DefaultStatus: http.StatusCreated}, handler.CreateRequest)
	huma.Register(secured, huma.Operation{OperationID: "approve-request", Method: http.MethodPost, Path: "/requests/{request}/approve", Summary: "Approve and carry out a request; approvers decide with their own account, never while impersonating, and grant only what they can grant (the permission of the request type)", Tags: []string{requests}, Errors: []int{401, 403, 404, 409, 415}}, handler.ApproveRequest)
	huma.Register(secured, huma.Operation{OperationID: "reject-request", Method: http.MethodPost, Path: "/requests/{request}/reject", Summary: "Reject a request (the permission of the request type)", Tags: []string{requests}, Errors: []int{401, 403, 404, 409, 415}}, handler.RejectRequest)
	huma.Register(secured, huma.Operation{OperationID: "cancel-request", Method: http.MethodPost, Path: "/requests/{request}/cancel", Summary: "Withdraw the caller's own pending request", Tags: []string{requests}, Errors: []int{401, 403, 404, 409, 415}}, handler.CancelRequest)

	audits := "Audits"
	huma.Register(secured, huma.Operation{OperationID: "list-audits", Method: http.MethodGet, Path: "/audits", Summary: "Audit records the caller can read, filtered by field; newest first, or in commit order with order=asc and after for incremental pulls (iam.audits.read)", Tags: []string{audits}, Errors: []int{401}}, handler.ListAudits)
	huma.Register(secured, huma.Operation{OperationID: "get-audit-facets", Method: http.MethodGet, Path: "/audits/facets", Summary: "Counts by field value and a histogram over time for the same filters (iam.audits.read)", Tags: []string{audits}, Errors: []int{401}}, handler.FacetAudits)
	huma.Register(secured, huma.Operation{OperationID: "export-audits", Method: http.MethodGet, Path: "/audits/export", Summary: "Export audit records as CSV, JSON or OCSF 1.3 API Activity; exports by people are audited themselves (iam.audits.read)", Tags: []string{audits}, Errors: []int{401}, Responses: map[string]*huma.Response{"200": {Content: map[string]*huma.MediaType{
		"text/csv":         {Schema: &huma.Schema{Type: huma.TypeString}},
		"application/json": {Schema: &huma.Schema{Type: huma.TypeArray, Items: &huma.Schema{Type: huma.TypeObject, Description: "An audit record, or an OCSF API Activity event with format=ocsf"}}},
	}}}}, handler.ExportAudits)

	huma.Register(secured, huma.Operation{OperationID: "check-access", Method: http.MethodPost, Path: "/checks", Summary: "Explain whether a member or key has a permission on an object: the bindings that allow it, the deny rules that block it and the caps that limit it (iam.bindings.read on the object)", Tags: []string{"Checks"}, Errors: []int{401, 403, 404, 415}}, handler.Check)

	impersonations := "Impersonations"
	huma.Register(secured, huma.Operation{OperationID: "create-impersonation", Method: http.MethodPost, Path: "/impersonations", Summary: "Start impersonating a member: a single-use grant valid for one minute; send the browser to the returned url (iam.members.impersonate on the platform)", Tags: []string{impersonations}, Errors: []int{401, 403, 404, 409, 415}, DefaultStatus: http.StatusCreated}, handler.Impersonate)
	huma.Register(secured, huma.Operation{OperationID: "end-impersonation", Method: http.MethodPost, Path: "/impersonations/{impersonation}/end", Summary: "Record the end of an impersonation before the console returns to the system admin's own session", Tags: []string{impersonations}, Errors: []int{401, 404}}, handler.EndImpersonation)

	tenants := "Tenants"
	huma.Register(session, huma.Operation{OperationID: "list-tenants", Method: http.MethodGet, Path: "/tenants", Summary: "Tenants the signed-in account can enter, with pending invitations, before a tenant is chosen", Tags: []string{tenants}, Errors: []int{401, 403}}, handler.ListTenants)
	huma.Register(session, huma.Operation{OperationID: "create-tenant", Method: http.MethodPost, Path: "/tenants", Summary: "Create a tenant and become its admin; the first tenant needs the installation token and becomes the system tenant", Tags: []string{tenants}, Errors: []int{401, 403, 409, 415}, DefaultStatus: http.StatusCreated}, handler.CreateTenant)
	huma.Register(session, huma.Operation{OperationID: "select-tenant", Method: http.MethodPost, Path: "/tenants/{tenant}/select", Summary: "Choose a tenant for the session: accepts a pending invitation or links a member created ahead for this email", Tags: []string{tenants}, Errors: []int{401, 403, 404}}, handler.SelectTenant)
}
