package domain

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Rules []rule

type rule struct {
	match  *regexp.Regexp
	skills []string
}

func ParseRules(data []byte) (Rules, error) {
	var file struct {
		Rules []struct {
			Match  string   `yaml:"match"`
			Skills []string `yaml:"skills"`
		} `yaml:"rules"`
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("invalid project rules: %w", err)
	}
	rules := make(Rules, 0, len(file.Rules))
	for i, entry := range file.Rules {
		match, err := regexp.Compile("(?i)" + entry.Match)
		if err != nil {
			return nil, fmt.Errorf("rule %d: match is not a valid regular expression: %w", i+1, err)
		}
		if len(entry.Skills) == 0 {
			return nil, fmt.Errorf("rule %d: skills is required", i+1)
		}
		for _, uri := range entry.Skills {
			if _, _, err := skill.Split(uri); err != nil {
				return nil, fmt.Errorf("rule %d: %w", i+1, err)
			}
		}
		rules = append(rules, rule{match: match, skills: entry.Skills})
	}
	return rules, nil
}

func (r Rules) Explicit(request string) []string {
	var hits []string
	for _, item := range r {
		if !item.match.MatchString(request) {
			continue
		}
		for _, uri := range item.skills {
			if !slices.Contains(hits, uri) {
				hits = append(hits, uri)
			}
		}
	}
	return hits
}
