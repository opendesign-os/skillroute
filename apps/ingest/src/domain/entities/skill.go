package entities

import (
	"fmt"
	"slices"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

const (
	System = "system"
	Stable = "stable"

	Public   = "public"
	Internal = "internal"
	Private  = "private"

	Active     = "active"
	Deprecated = "deprecated"

	Draft     = "draft"
	Review    = "review"
	Published = "published"
	Rejected  = "rejected"
	Yanked    = "yanked"
	Revoked   = "revoked"
)

func CheckVisibility(visibility string) error {
	if !slices.Contains([]string{Public, Internal, Private}, visibility) {
		return fmt.Errorf("可见性只能是 public、internal、private，不能是 %q", visibility)
	}
	return nil
}

func Readable(state string, role value_objects.Role, inspector bool) bool {
	return state == Published || state == Yanked || role >= value_objects.Write || inspector
}
