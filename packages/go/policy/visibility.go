package policy

import (
	"strconv"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

func Visible(decision iam.Decision, caller iam.Caller, target iam.Target, visibility string) bool {
	switch {
	case decision.Capped:
		return false
	case decision.Covers(target):
		return true
	case target.Personal || decision.Deny.Covers(target):
		return false
	case visibility == skill.Public:
		return true
	}
	return visibility == skill.Internal && Insider(caller, target.Path)
}

func Insider(caller iam.Caller, path string) bool {
	if caller.Member != nil && caller.Member.Type == iam.Guest {
		return false
	}
	return caller.Tenant > 1 && iam.Head(path, 2) == iam.Root+"."+strconv.FormatInt(caller.Tenant, 10)
}
