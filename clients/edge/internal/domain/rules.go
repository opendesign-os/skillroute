package domain

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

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
		return nil, fmt.Errorf("项目规则格式错误：%w", err)
	}
	rules := make(Rules, 0, len(file.Rules))
	for i, r := range file.Rules {
		match, err := regexp.Compile("(?i)" + r.Match)
		if err != nil {
			return nil, fmt.Errorf("第 %d 条规则的 match 不是有效的正则表达式：%w", i+1, err)
		}
		if len(r.Skills) == 0 {
			return nil, fmt.Errorf("第 %d 条规则缺少 skills", i+1)
		}
		for _, uri := range r.Skills {
			if !strings.HasPrefix(uri, skill.Scheme) {
				return nil, fmt.Errorf("第 %d 条规则的 %q 不是技能 URI", i+1, uri)
			}
		}
		rules = append(rules, rule{match: match, skills: r.Skills})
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
