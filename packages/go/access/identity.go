package access

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/packages/go/locale"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Options struct {
	Identity  config.Identity
	Resources []string
}

type Verifier struct {
	verifier  *oidc.IDTokenVerifier
	identity  config.Identity
	resources []string
}

func NewVerifier(ctx context.Context, options Options) (*Verifier, error) {
	identity := options.Identity
	if identity.Issuer == "" {
		return nil, errors.New("identity provider issuer is required")
	}
	if identity.Audience == "" {
		return nil, errors.New("identity provider audience is required: tokens must name this service in aud")
	}
	if identity.User == "" {
		identity.User = "preferred_username"
	}
	if identity.Groups == "" {
		identity.Groups = "groups"
	}
	for group, roles := range identity.Roles {
		for _, role := range roles {
			if err := assign(&Caller{}, role); err != nil {
				return nil, fmt.Errorf("group %s: %w", group, err)
			}
		}
	}
	provider, err := oidc.NewProvider(ctx, identity.Issuer)
	if err != nil {
		return nil, fmt.Errorf("read identity provider configuration: %w", err)
	}
	verifier := provider.Verifier(&oidc.Config{SkipClientIDCheck: true})
	return &Verifier{verifier: verifier, identity: identity, resources: options.Resources}, nil
}

func (v *Verifier) Verify(ctx context.Context, raw string) (Caller, error) {
	token, err := v.verifier.Verify(ctx, raw)
	if err != nil {
		return Caller{}, err
	}
	if !v.accepts(token.Audience) {
		return Caller{}, locale.Errorf("token audience %q names neither %q nor a resource URL of this service", token.Audience, v.identity.Audience)
	}
	var claims map[string]any
	if err := token.Claims(&claims); err != nil {
		return Caller{}, err
	}
	user, _ := claims[v.identity.User].(string)
	if user == "" {
		return Caller{}, locale.Errorf("token has no %s claim", v.identity.User)
	}
	caller := Caller{User: user}
	for _, group := range groups(claims[v.identity.Groups]) {
		for _, role := range v.identity.Roles[group] {
			_ = assign(&caller, role)
		}
	}
	return caller, nil
}

func (v *Verifier) accepts(audience []string) bool {
	return slices.Contains(audience, v.identity.Audience) || slices.ContainsFunc(v.resources, func(resource string) bool {
		return oauthex.MatchesResource(audience, resource)
	})
}

func groups(value any) []string {
	switch value := value.(type) {
	case string:
		return []string{value}
	case []any:
		var names []string
		for _, item := range value {
			if name, ok := item.(string); ok {
				names = append(names, name)
			}
		}
		return names
	}
	return nil
}

func assign(caller *Caller, role string) error {
	kind, value, _ := strings.Cut(role, ":")
	switch {
	case role == "reviewer":
		caller.Reviewer = true
	case kind == "org" && skill.CheckOwner(value) == nil:
		caller.Orgs = append(caller.Orgs, value)
	case kind == "team" && skill.CheckPrincipal(role) == nil:
		caller.Teams = append(caller.Teams, value)
		caller.Orgs = append(caller.Orgs, skill.Owner(value))
	case kind == "admin" && (value == skill.Everything || skill.CheckNamespace(value) == nil):
		caller.Admins = append(caller.Admins, value)
	default:
		return fmt.Errorf("invalid role %q: use org:<org>, team:<org>/<team>, admin:<namespace prefix or *> or reviewer", role)
	}
	return nil
}
