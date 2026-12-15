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
	Prefix    string `json:"prefix" doc:"Namespace prefix, matched by whole segments"`
	Principal string `json:"principal" doc:"user:<name> or team:<org>/<team>"`
	Role      string `json:"role" enum:"read,write,admin"`
}

func Readable(state string, role Role) bool {
	return state == skill.Published || state == skill.Yanked || role >= Write
}
