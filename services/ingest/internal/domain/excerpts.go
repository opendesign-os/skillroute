package domain

import (
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var (
	englishTriggers = []string{"when to use", "use when", "trigger", "routing"}
	chineseTriggers = []string{"何时使用", "什么时候用", "使用场景", "适用场景", "触发"}
	triggerPhrases  = slices.Concat(englishTriggers, chineseTriggers)
)

func markdown(source []byte) ast.Node {
	return goldmark.DefaultParser().Parse(text.NewReader(source))
}

func Extract(document Document) Excerpt {
	source := []byte(document.Body)
	tree := document.tree
	if tree == nil {
		tree = markdown(source)
	}
	var titles, triggers []string
	summary := ""
	state := "before"
	for node := tree.FirstChild(); node != nil; node = node.NextSibling() {
		if heading, ok := node.(*ast.Heading); ok {
			title := strings.Join(lines(heading, source), " ")
			if heading.Level <= 4 {
				titles = append(titles, title)
			}
			switch {
			case state == "inside":
				state = "after"
			case state == "before" && trigger(strings.ToLower(title)):
				state = "inside"
			}
			continue
		}
		content := lines(node, source)
		if state == "inside" {
			triggers = append(triggers, content...)
		}
		if _, ok := node.(*ast.Paragraph); ok && summary == "" {
			summary = strings.Join(content, " ")
		}
	}
	if len(titles) > 12 {
		titles = titles[:12]
	}
	if len(triggers) > 8 {
		triggers = triggers[:8]
	}
	summary = truncate(summary, 500)
	if summary == strings.TrimSpace(document.Description) {
		summary = ""
	}
	return Excerpt{
		Description: truncate(document.Description, 600),
		Headings:    truncate(strings.Join(titles, "; "), 600),
		Triggers:    truncate(strings.Join(triggers, " "), 700),
		Summary:     summary,
	}
}

func lines(node ast.Node, source []byte) []string {
	var out []string
	_ = ast.Walk(node, func(visited ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch visited.Kind() {
		case ast.KindFencedCodeBlock, ast.KindCodeBlock, ast.KindHTMLBlock:
			return ast.WalkSkipChildren, nil
		}
		if visited.Type() != ast.TypeBlock || visited.Lines().Len() == 0 {
			return ast.WalkContinue, nil
		}
		for i := 0; i < visited.Lines().Len(); i++ {
			segment := visited.Lines().At(i)
			if line := strings.TrimSpace(string(segment.Value(source))); line != "" {
				out = append(out, line)
			}
		}
		return ast.WalkSkipChildren, nil
	})
	return out
}

func trigger(heading string) bool {
	for _, phrase := range triggerPhrases {
		if strings.Contains(heading, phrase) {
			return true
		}
	}
	return false
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}
