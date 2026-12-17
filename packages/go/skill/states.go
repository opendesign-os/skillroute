package skill

import (
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/locale"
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
		return locale.Errorf("Visibility must be public, internal or private, not %q", visibility)
	}
	return nil
}

func Released(state string) bool {
	return state == Published || state == Yanked
}
