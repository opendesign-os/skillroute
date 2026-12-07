package repositories

import (
	"context"
	"fmt"
	"slices"
	"testing"
)

func open(t *testing.T) *Index {
	t.Helper()
	x, err := OpenIndex()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = x.Close() })
	return x
}

func all(Document) bool { return true }

func TestTokenization(t *testing.T) {
	x := open(t)
	pdf := Document{URI: "skill://acme/data/pdf-tables", Version: "v1", Owner: "acme", Visibility: "public", Description: "从PDF文件中提取表格数据并导出为Excel"}
	if err := x.Apply([]Document{pdf}, nil); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cases := []struct {
		query   string
		lexicon bool
		grams   bool
	}{
		{"表格", true, false},
		{"表格数", true, true},
		{"提取表格", true, true},
		{"PDF", true, false},
		{"Excel", true, false},
		{"帮我从PDF里提取表格数据", true, true},
	}
	for _, c := range cases {
		lexicon, err := x.Lexicon(ctx, c.query, all, 50)
		if err != nil {
			t.Fatal(err)
		}
		grams, err := x.Grams(ctx, c.query, all, 50)
		if err != nil {
			t.Fatal(err)
		}
		if (len(lexicon) == 1) != c.lexicon || (len(grams) == 1) != c.grams {
			t.Errorf("%q: lexicon %v grams %v, want %v %v", c.query, lexicon, grams, c.lexicon, c.grams)
		}
	}
}

func TestAccept(t *testing.T) {
	x := open(t)
	docs := []Document{
		{URI: "skill://acme/billing/refunds", Owner: "acme", Visibility: "internal", Description: "给客户退款"},
		{URI: "skill://platform/finance/refunds", Owner: "platform", Visibility: "public", Description: "处理退款申请"},
	}
	if err := x.Apply(docs, nil); err != nil {
		t.Fatal(err)
	}
	public := func(d Document) bool { return d.Visibility == "public" }
	got, err := x.Lexicon(context.Background(), "退款", public, 50)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"skill://platform/finance/refunds"}) {
		t.Fatalf("Lexicon with filter = %v", got)
	}
	if err := x.Apply(nil, []string{"skill://platform/finance/refunds"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := x.Lexicon(context.Background(), "退款", all, 50); !slices.Equal(got, []string{"skill://acme/billing/refunds"}) {
		t.Fatalf("after remove = %v", got)
	}
	if x.Size() != 1 {
		t.Fatalf("Size = %d", x.Size())
	}
}

func TestFrequent(t *testing.T) {
	x := open(t)
	var docs []Document
	for i := range floor * 3 {
		docs = append(docs, Document{URI: fmt.Sprintf("skill://acme/tools/tool-%d", i), Owner: "acme", Visibility: "public", Description: "数据工具"})
	}
	docs = append(docs, Document{URI: "skill://acme/tools/invoice", Owner: "acme", Visibility: "public", Description: "数据工具 发票识别"})
	if err := x.Apply(docs, nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := x.common["数据"]; !ok {
		t.Fatalf("common terms = %v", x.common)
	}
	got, err := x.Lexicon(context.Background(), "识别数据里的发票", all, 50)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"skill://acme/tools/invoice"}) {
		t.Fatalf("Lexicon skips common terms, got %v", got)
	}
	if got, _ := x.Lexicon(context.Background(), "数据", all, 5); len(got) != 5 {
		t.Fatalf("all-common query keeps the rarest term, got %d hits", len(got))
	}
}

func TestExpansion(t *testing.T) {
	x := open(t)
	docs := []Document{
		{URI: "skill://acme/docs/pdf", Owner: "acme", Visibility: "public", Description: "Extract text and tables from PDF files",
			Tags: []string{"pdf", "表格提取", "table extraction"}, Questions: []string{"怎么把多个PDF合并成一个", "How do I split a PDF into pages?"}},
		{URI: "skill://acme/dev/review", Owner: "acme", Visibility: "public", Description: "Review code changes before merging",
			Tags: []string{"代码评审", "code review"}, Questions: []string{"帮我看看这段代码有没有问题"}},
	}
	if err := x.Apply(docs, nil); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for query, want := range map[string]string{
		"合并几个PDF文件":                 "skill://acme/docs/pdf",
		"表格提取":                      "skill://acme/docs/pdf",
		"splitting pdfs into pages": "skill://acme/docs/pdf",
		"评审我的代码":                    "skill://acme/dev/review",
		"ＰＤＦ":                       "skill://acme/docs/pdf",
	} {
		got, err := x.Lexicon(ctx, query, all, 50)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 || got[0] != want {
			t.Errorf("Lexicon(%q) = %v, want %s first", query, got, want)
		}
	}
	if got, _ := x.Grams(ctx, "多个PDF合并成一个", all, 50); !slices.Contains(got, "skill://acme/docs/pdf") {
		t.Errorf("Grams on a Chinese question = %v", got)
	}
	if got, _ := x.Lexicon(ctx, "how can I do this", all, 50); len(got) != 0 {
		t.Errorf("stop words only should match nothing, got %v", got)
	}
	if got := x.join("PDF pdf Pdf merging merge"); got != "pdf merg" {
		t.Errorf("join folds repeated terms after stemming, got %q", got)
	}
}
