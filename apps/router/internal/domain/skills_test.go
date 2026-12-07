package domain

import (
	"slices"
	"testing"
)

func TestChildren(t *testing.T) {
	root := "skill://acme/billing/refunds"
	files := []string{root + "/SKILL.md", root + "/templates/mail.md", root + "/templates/eu/mail.md", "skill://acme/billing/refunds2/SKILL.md"}
	children, ok := Children(root, files, root)
	if !ok || len(children) != 2 || children[0] != (Child{URI: root + "/SKILL.md", Name: "SKILL.md"}) || children[1] != (Child{URI: root + "/templates", Name: "templates", Directory: true}) {
		t.Fatalf("root children = %+v %v", children, ok)
	}
	if children, ok := Children(root, files, root+"/templates"); !ok || len(children) != 2 || children[0].Name != "eu" || !children[0].Directory {
		t.Fatalf("templates children = %+v %v", children, ok)
	}
	if _, ok := Children(root, files, root+"/SKILL.md"); ok {
		t.Fatal("a file is not a directory")
	}
	if _, ok := Children(root, files, root+"/missing"); ok {
		t.Fatal("a missing directory should not be found")
	}
}

func TestPrompts(t *testing.T) {
	names := Prompts([]string{"skill://acme/billing/refunds", "skill://platform/refunds", "skill://acme/invoices"})
	if names["skill://acme/billing/refunds"] != "acme/billing/refunds" || names["skill://platform/refunds"] != "platform/refunds" || names["skill://acme/invoices"] != "invoices" {
		t.Fatalf("prompts = %v", names)
	}
}

func TestRules(t *testing.T) {
	rules, err := ParseRules([]byte("rules:\n  - match: 退款|refund\n    skills: [skill://acme/billing/refunds]\n  - skills: [skill://acme/house/style, skill://acme/billing/refunds]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if hits := rules.Explicit("Refund the order"); !slices.Equal(hits, []string{"skill://acme/billing/refunds", "skill://acme/house/style"}) {
		t.Fatalf("explicit = %v", hits)
	}
	if hits := rules.Explicit("写周报"); !slices.Equal(hits, []string{"skill://acme/house/style", "skill://acme/billing/refunds"}) {
		t.Fatalf("explicit without match = %v", hits)
	}
	if empty, err := ParseRules(nil); err != nil || len(empty) != 0 {
		t.Fatalf("no file = %v %v", empty, err)
	}
	for _, bad := range []string{"rules:\n  - match: \"(\"\n    skills: [skill://a/b]\n", "rules:\n  - match: x\n", "rules:\n  - skills: [acme/b]\n", "rules:\n  - when: x\n    skills: [skill://a/b]\n"} {
		if _, err := ParseRules([]byte(bad)); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
