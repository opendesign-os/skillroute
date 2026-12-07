package domain

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalize(t *testing.T) {
	long := strings.Repeat("退款", RequestLimit)
	if got := utf8.RuneCountInString(Normalize(long)); got != RequestLimit {
		t.Fatalf("Normalize keeps %d runes, want %d", got, RequestLimit)
	}
	var log strings.Builder
	log.WriteString("看下这个报错\n```text\n")
	for i := range 40 {
		log.WriteString("line " + string(rune('a'+i%26)) + "\n")
	}
	log.WriteString("```")
	got := Normalize(log.String())
	if lines := strings.Count(got, "\n"); lines > fenceHead+fenceTail+2 {
		t.Fatalf("fenced block kept %d lines", lines)
	}
	if !strings.Contains(got, "…") || !strings.HasSuffix(got, "```") {
		t.Fatalf("fenced block not shortened: %q", got)
	}
}

func TestReferences(t *testing.T) {
	request := "用 /refunds 处理，参考 skill://acme/billing/refunds。不要动 /usr/bin，也别用 /Bad_Name"
	if got := Names(request); !slices.Equal(got, []string{"refunds"}) {
		t.Fatalf("Names = %v", got)
	}
	if got := References(request); !slices.Equal(got, []string{"skill://acme/billing/refunds"}) {
		t.Fatalf("References = %v", got)
	}
}

func TestCompound(t *testing.T) {
	for request, want := range map[string]bool{"导出表格然后发邮件": true, "extract tables and email them": true, "提取表格": false, "android build": false} {
		if got := Compound(request); got != want {
			t.Errorf("Compound(%q) = %v, want %v", request, got, want)
		}
	}
}

func TestPassage(t *testing.T) {
	got := Passage("skill://acme/billing/refunds", strings.Repeat("d", 600), strings.Repeat("b", 3000))
	parts := strings.Split(got, " | ")
	if len(parts) != 3 || parts[0] != "refunds" || len(parts[1]) != descriptionLimit || len(parts[2]) != bodyLimit {
		t.Fatalf("Passage = %d parts, lengths %d %d", len(parts), len(parts[1]), len(parts[2]))
	}
}

func TestEvidence(t *testing.T) {
	tokenize := func(s string) []string { return strings.Fields(strings.ToLower(s)) }
	got := Evidence([]string{"refund", "order"}, []string{"Handle billing questions.\nRefund an order for a customer", "order history"}, tokenize)
	if got != "Refund an order for a customer" {
		t.Fatalf("Evidence = %q", got)
	}
}
