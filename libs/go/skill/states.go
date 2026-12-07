package skill

import (
	"fmt"
	"slices"
)

const (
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
