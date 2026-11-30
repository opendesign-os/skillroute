package integrations

import (
	"context"
	"fmt"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

type Identity struct {
	Issuer   string              `yaml:"issuer"`
	Audience string              `yaml:"audience"`
	User     string              `yaml:"user"`
	Groups   string              `yaml:"groups"`
	Roles    map[string][]string `yaml:"roles"`
}

type Verifier struct {
	verifier *oidc.IDTokenVerifier
	identity Identity
}

func NewVerifier(ctx context.Context, identity Identity) (*Verifier, error) {
	if identity.Issuer == "" {
		return nil, fmt.Errorf("身份提供方缺少 issuer")
	}
	if identity.User == "" {
		identity.User = "preferred_username"
	}
	if identity.Groups == "" {
		identity.Groups = "groups"
	}
	for group, roles := range identity.Roles {
		for _, role := range roles {
			if err := assign(&entities.Caller{}, role); err != nil {
				return nil, fmt.Errorf("分组 %s：%w", group, err)
			}
		}
	}
	provider, err := oidc.NewProvider(ctx, identity.Issuer)
	if err != nil {
		return nil, fmt.Errorf("读取身份提供方配置失败：%w", err)
	}
	verifier := provider.Verifier(&oidc.Config{ClientID: identity.Audience, SkipClientIDCheck: identity.Audience == ""})
	return &Verifier{verifier: verifier, identity: identity}, nil
}

func (v *Verifier) Verify(ctx context.Context, raw string) (entities.Caller, error) {
	token, err := v.verifier.Verify(ctx, raw)
	if err != nil {
		return entities.Caller{}, fmt.Errorf("令牌无效：%w", err)
	}
	var claims map[string]any
	if err := token.Claims(&claims); err != nil {
		return entities.Caller{}, err
	}
	user, _ := claims[v.identity.User].(string)
	if user == "" {
		return entities.Caller{}, fmt.Errorf("令牌里没有用户名（%s）", v.identity.User)
	}
	caller := entities.Caller{User: user}
	for _, group := range groups(claims[v.identity.Groups]) {
		for _, role := range v.identity.Roles[group] {
			_ = assign(&caller, role)
		}
	}
	return caller, nil
}

func groups(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []any:
		var names []string
		for _, item := range v {
			if name, ok := item.(string); ok {
				names = append(names, name)
			}
		}
		return names
	}
	return nil
}

func assign(c *entities.Caller, role string) error {
	kind, value, _ := strings.Cut(role, ":")
	switch {
	case role == "reviewer":
		c.Reviewer = true
	case kind == "org" && value_objects.CheckOwner(value) == nil:
		c.Orgs = append(c.Orgs, value)
	case kind == "team" && domain.CheckPrincipal(role) == nil:
		c.Teams = append(c.Teams, value)
		c.Orgs = append(c.Orgs, value_objects.Owner(value))
	case kind == "admin" && (value == value_objects.Everything || value_objects.CheckNamespace(value) == nil):
		c.Admins = append(c.Admins, value)
	default:
		return fmt.Errorf("角色 %q 无效：写作 org:<组织>、team:<组织>/<团队>、admin:<命名空间前缀或 *> 或 reviewer", role)
	}
	return nil
}
