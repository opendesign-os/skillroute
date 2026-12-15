package access

import (
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Role int

const (
	None Role = iota
	Read
	Write
	Admin
)

var roles = []string{"none", "read", "write", "admin"}

func (r Role) String() string {
	return roles[r]
}

func ParseRole(name string) (Role, bool) {
	i := slices.Index(roles, name)
	return Role(max(i, 0)), i > 0
}

type Grant struct {
	Prefix    string `json:"prefix" doc:"命名空间前缀，按整段匹配"`
	Principal string `json:"principal" doc:"user:<用户名> 或 team:<组织>/<团队>"`
	Role      string `json:"role" enum:"read,write,admin"`
}

func Readable(state string, role Role, inspector bool) bool {
	return state == skill.Published || state == skill.Yanked || role >= Write || inspector
}
