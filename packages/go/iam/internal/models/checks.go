package models

type Check struct {
	SubjectType string   `json:"subject_type" enum:"member,key"`
	SubjectID   string   `json:"subject_id" minLength:"1" doc:"Member ID or key ID"`
	Permission  string   `json:"permission" minLength:"1"`
	ObjectType  string   `json:"object_type" minLength:"1" doc:"node, member or a resource type"`
	ObjectID    string   `json:"object_id" minLength:"1" doc:"Node ID, member ID or a resource reference the product resolves, such as acme/billing/refunds"`
	Scopes      []string `json:"scopes,omitempty" doc:"OAuth scopes of a token to check with; omitted checks without a token"`
	Client      string   `json:"client,omitempty" doc:"OAuth client of the token"`
}

type CheckInput struct {
	Body Check
}

type Explanation struct {
	Allowed    bool      `json:"allowed"`
	Limit      string    `json:"limit,omitempty" enum:"inactive,scope,client,key" doc:"What blocked a permission the bindings give: an inactive member or an expired or revoked key, the token's OAuth scopes, the iam.clients setting, or the key's own grants and its issuer"`
	Scopes     []string  `json:"scopes" doc:"OAuth scopes that include the permission"`
	Principals []string  `json:"principals" doc:"Principals of the subject, written as <type>:<id>"`
	Implicit   bool      `json:"implicit" doc:"Allowed by the implicit member role on relative:self"`
	Allows     []Binding `json:"allows" doc:"Allow bindings that cover the object"`
	Denies     []Binding `json:"denies" doc:"Deny rules that cover the object and do not except the subject"`
	Product    any       `json:"product,omitempty" doc:"Product's own conclusion for its resource"`
}
