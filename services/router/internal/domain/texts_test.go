package domain

import (
	"slices"
	"testing"
)

func TestReferences(t *testing.T) {
	got := References("follow skill://acme/billing/refunds/SKILL.md and skill://acme/billing/refunds.")
	if !slices.Equal(got, []string{"skill://acme/billing/refunds"}) {
		t.Errorf("References = %v", got)
	}
}
