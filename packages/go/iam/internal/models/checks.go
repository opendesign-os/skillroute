package models

type Check struct {
	SubjectType string   `json:"subject_type" enum:"member,key" doc:"Whether subject_id names a member or an API key"`
	SubjectID   string   `json:"subject_id" minLength:"1" doc:"Member ID or key ID; the caller needs iam.members.read on the member or iam.keys.read on the key's tenant"`
	Permission  string   `json:"permission" minLength:"1" doc:"Permission name from the registry, such as iam.keys.read"`
	ObjectType  string   `json:"object_type" minLength:"1" doc:"node, member or a product resource type such as skill"`
	ObjectID    string   `json:"object_id" minLength:"1" doc:"Node ID, member ID or a resource reference the product resolves, such as acme/billing/refunds"`
	Scopes      []string `json:"scopes,omitempty" doc:"OAuth scopes of a token to evaluate a member subject through; omit scopes and client to check without a token. Ignored for key subjects"`
	Client      string   `json:"client,omitempty" doc:"OAuth client ID of that token, checked against the iam.clients setting of the subject's tenant; ignored for key subjects"`
}

type CheckInput struct {
	Body Check
}

type Explanation struct {
	Allowed    bool      `json:"allowed" doc:"Whether the subject has the permission on the object right now, after deny rules and caps"`
	Limit      string    `json:"limit,omitempty" enum:"inactive,scope,client,key" doc:"Why a permission the bindings give is not in effect: inactive for an inactive member or an expired or revoked key, scope when the token's OAuth scopes leave it out, client when the iam.clients setting refuses the token's client, key when the grants of the key or of a key in its issuance chain cut it off. Absent when the permission is allowed or no binding gives it, except that inactive is always reported"`
	Scopes     []string  `json:"scopes" doc:"OAuth scopes that include the permission; a token needs one of them to use it"`
	Principals []string  `json:"principals" doc:"Principals whose bindings apply to the subject, written as <type>:<id>: the member, each of their groups, and their node with every ancestor (only node:1 for guests); key:<id> for a tenant or system key, while a user key shows its member's principals"`
	Implicit   bool      `json:"implicit" doc:"Whether the implicit member role gives the permission here: the subject is a member other than a guest, the permission is in the registry's member list, and the object is the member themself or their personal space"`
	Allows     []Binding `json:"allows" doc:"Allow bindings of the subject's principals that give the permission on the object, before caps"`
	Denies     []Binding `json:"denies" doc:"Deny rules for the permission that cover the object and do not except the subject"`
	Product    any       `json:"product,omitempty" doc:"Product's own explanation for a resource object, in a shape the product defines; absent for node and member objects"`
}
