package domain

import (
	"slices"
	"time"
)

type Subject struct {
	Member string
	Chain  string
	Node   string
	Tenant string
	Guest  bool
	Groups []string
}

type Binding struct {
	ID          int64     `json:"id"`
	Principal   Reference `json:"principal"`
	Role        Reference `json:"role"`
	Scope       Reference `json:"scope"`
	Path        string    `json:"path"`
	Effect      string    `json:"effect"`
	Exceptions  []string  `json:"exceptions"`
	Expires     time.Time `json:"expires_at"`
	Permissions []string  `json:"-"`
}

type Decision struct {
	Allow    Coverage `json:"allow"`
	Deny     Coverage `json:"deny"`
	Platform bool     `json:"platform"`
	Capped   bool     `json:"capped" doc:"A cap removed the permission entirely: the token's OAuth scopes, the iam.clients setting, or the grants of the key or of a key in its issuance chain"`
}

func (d Decision) Covers(target Target) bool {
	if target.Personal {
		return d.Allow.Covers(target)
	}
	return d.Platform || d.Allow.Covers(target) && !d.Deny.Covers(target)
}

func (d Decision) Empty() bool {
	return !d.Platform && d.Allow.Empty()
}

func (d Decision) Expires() time.Time {
	return earliest(d.Allow.Expires, d.Deny.Expires)
}

func (r *Registry) Effective(permission Permission, binding Binding) bool {
	kinds := permission.Scopes
	switch binding.Scope.Type {
	case TypeNode:
		depth := Depth(binding.Path)
		return slices.Contains(kinds, KindNode) || depth <= 2 && slices.Contains(kinds, KindTenant) || depth == 1 && slices.Contains(kinds, KindPlatform)
	case TypeRelative:
		if binding.Scope.ID == Self {
			return slices.Contains(kinds, KindSelf)
		}
		return slices.Contains(kinds, KindRelative)
	}
	return r.Resource(binding.Scope.Type) && slices.Contains(kinds, binding.Scope.Type)
}

func (r *Registry) Applies(permission Permission, binding Binding) bool {
	if !r.Effective(permission, binding) || permission.Human && binding.Principal.Type == TypeKey {
		return false
	}
	return binding.Effect != Deny || permission.Deniable
}

func (r *Registry) Evaluate(subject Subject, bindings []Binding, name string, now time.Time) Decision {
	var decision Decision
	r.each(subject, bindings, name, now, func(binding Binding) {
		switch {
		case binding.Effect == Deny:
			decision.Deny.Merge(cover(subject, binding))
		case binding.Scope.Type == TypeNode && binding.Path == Root:
			decision.Platform = true
			decision.Allow.Expires = earliest(decision.Allow.Expires, binding.Expires)
		default:
			decision.Allow.Merge(cover(subject, binding))
		}
	})
	if subject.Member != "" && !subject.Guest && slices.Contains(r.Member, name) {
		decision.Allow.Self = subject.Member
	}
	return decision
}

func (r *Registry) Explain(subject Subject, bindings []Binding, name string, now time.Time, target Target) (allows, denies []Binding) {
	r.each(subject, bindings, name, now, func(binding Binding) {
		switch {
		case binding.Effect == Deny:
			if !target.Personal && cover(subject, binding).Covers(target) {
				denies = append(denies, binding)
			}
		case binding.Scope.Type == TypeNode && binding.Path == Root:
			if !target.Personal {
				allows = append(allows, binding)
			}
		case cover(subject, binding).Covers(target):
			allows = append(allows, binding)
		}
	})
	return allows, denies
}

func (r *Registry) each(subject Subject, bindings []Binding, name string, now time.Time, visit func(Binding)) {
	permission, ok := r.Permission(name)
	if !ok {
		return
	}
	exceptions := []string{TypeMember + ":" + subject.Member}
	for _, group := range subject.Groups {
		exceptions = append(exceptions, TypeGroup+":"+group)
	}
	for _, binding := range bindings {
		if !binding.Expires.IsZero() && !binding.Expires.After(now) || !slices.Contains(binding.Permissions, name) || !r.Applies(permission, binding) {
			continue
		}
		if binding.Effect == Deny && slices.ContainsFunc(binding.Exceptions, func(exception string) bool { return slices.Contains(exceptions, exception) }) {
			continue
		}
		visit(binding)
	}
}

func cover(subject Subject, binding Binding) Coverage {
	coverage := Coverage{Expires: binding.Expires}
	switch {
	case binding.Scope.Type == TypeNode:
		coverage.Nodes = []string{binding.Path}
	case binding.Scope.Type == TypeRelative && binding.Scope.ID == Self:
		coverage.Self = subject.Member
	case binding.Scope.Type == TypeRelative && binding.Scope.ID == TypeNode:
		if subject.Node != "" && subject.Node != subject.Tenant {
			coverage.Nodes = []string{subject.Node}
		}
	case binding.Scope.Type == TypeRelative && binding.Scope.ID == TypeMember:
		if subject.Chain != "" {
			coverage.Chains = []string{subject.Chain}
		}
	default:
		coverage.Resources = []Item{{Type: binding.Scope.Type, ID: binding.Scope.ID, Path: binding.Path}}
	}
	return coverage
}
