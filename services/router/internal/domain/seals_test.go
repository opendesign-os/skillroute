package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSeal(t *testing.T) {
	seal := NewSeal("secret")
	id := uuid.Must(uuid.NewV7()).String()
	handle := seal.Sign(id, "member:1")
	opened, issued, ok := seal.Open(handle, "member:1")
	if !ok || opened != id || time.Since(issued) > time.Minute {
		t.Fatalf("Open(%q) = %q, %v, %v", handle, opened, issued, ok)
	}
	forged := map[string]string{
		"another caller":  seal.Sign(id, "member:2"),
		"changed handle":  handle + "x",
		"another secret":  NewSeal("other").Sign(id, "member:1"),
		"bare id":         id,
		"not a UUIDv7 id": seal.Sign(uuid.NewString(), "member:1"),
	}
	for name, handle := range forged {
		if _, _, ok := seal.Open(handle, "member:1"); ok {
			t.Errorf("%s: Open accepted %q", name, handle)
		}
	}
}
