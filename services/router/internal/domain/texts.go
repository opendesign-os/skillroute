package domain

import (
	"regexp"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	RequestLimit     = 2000
	descriptionLimit = 500
	bodyLimit        = 2000
	evidenceLimit    = 200
	fenceLimit       = 20
	fenceHead        = 10
	fenceTail        = 5
	punctuation      = ",.;:!?，。；：！？、"
)

var (
	fencePattern       = regexp.MustCompile("(?s)```[^\n]*\n.*?```")
	referencePattern   = regexp.MustCompile(`skill://[a-z0-9][a-z0-9._/~-]*`)
	conjunctionPattern = regexp.MustCompile(`(?i)并且|然后|再|\band\b|\bthen\b`)
	sentencePattern    = regexp.MustCompile(`[\n。；;！？!?]+`)
)

func Normalize(request string) string {
	request = fencePattern.ReplaceAllStringFunc(request, shorten)
	return strings.TrimSpace(cut(request, RequestLimit))
}

func shorten(block string) string {
	lines := strings.Split(block, "\n")
	if len(lines) <= fenceLimit {
		return block
	}
	kept := append(slices.Clone(lines[:fenceHead]), "…")
	return strings.Join(append(kept, lines[len(lines)-fenceTail:]...), "\n")
}

func Names(request string) []string {
	var names []string
	for _, field := range strings.Fields(request) {
		name, ok := strings.CutPrefix(field, "/")
		name = strings.TrimRight(name, punctuation)
		if ok && skill.CheckName(name) == nil && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func References(request string) []string {
	var uris []string
	for _, match := range referencePattern.FindAllString(request, -1) {
		uri := strings.TrimRight(match, "./-_")
		if _, _, err := skill.Split(uri); err == nil && !slices.Contains(uris, uri) {
			uris = append(uris, uri)
		}
	}
	return uris
}

func Compound(request string) bool {
	return conjunctionPattern.MatchString(request)
}

type Passage struct {
	URI         string
	Description string
	Headings    string
	Triggers    string
	Summary     string
	Body        string
}

func (p Passage) Document() string {
	return skill.Name(p.URI) + " | " + cut(p.Description, descriptionLimit) + " | " + cut(p.Body, bodyLimit)
}

func (p Passage) Evidence(terms []string, tokenize func(string) []string) string {
	best, most := "", 0
	for _, excerpt := range []string{p.Description, p.Triggers, p.Headings, p.Summary} {
		for _, piece := range sentencePattern.Split(excerpt, -1) {
			piece = strings.TrimSpace(piece)
			matched := map[string]bool{}
			for _, term := range tokenize(piece) {
				if slices.Contains(terms, term) {
					matched[term] = true
				}
			}
			if len(matched) > most {
				best, most = piece, len(matched)
			}
		}
	}
	return cut(best, evidenceLimit)
}

func cut(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}
