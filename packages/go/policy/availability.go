package policy

import (
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/iam"
)

const (
	Blocked  = "blocked"
	Optional = "optional"
	Enabled  = "enabled"
	Required = "required"

	Tenant   = "tenant"
	External = "external"
	Public   = "public"
	Shared   = "shared"
	Personal = "personal"

	TypeSource = "source"
)

var tiers = []string{Blocked, Optional, Enabled, Required}

type Rule struct {
	ID        int64         `json:"id"`
	Principal iam.Reference `json:"principal"`
	Target    iam.Reference `json:"target"`
	Path      string        `json:"path,omitempty" doc:"Slug path of the skill or namespace the rule targets"`
	Source    string        `json:"source,omitempty" doc:"Source of the targeted skill for the caller: tenant, public, shared or personal"`
	Tier      string        `json:"tier" enum:"blocked,optional,enabled,required"`
}

type Audience struct {
	Member   string
	Groups   []string
	Personal bool
}

type Item struct {
	Path   string
	Source string
}

type Verdict struct {
	Tier   string `json:"tier" enum:"blocked,optional,enabled,required"`
	On     bool   `json:"on"`
	Rule   *Rule  `json:"rule,omitempty" doc:"Rule that set the tier; absent when the default applies"`
	Choice *Rule  `json:"choice,omitempty" doc:"The member's own choice when it decides"`
}

type Availability struct {
	On       []string        `json:"on"`
	Off      []string        `json:"off"`
	Defaults map[string]bool `json:"defaults"`
}

func CheckTier(tier string) bool {
	return slices.Contains(tiers, tier)
}

func Widest(first, second string) string {
	if slices.Index(tiers, second) > slices.Index(tiers, first) {
		return second
	}
	return first
}

func (a Audience) applies(rule Rule) bool {
	switch rule.Principal.Type {
	case iam.TypeNode:
		return true
	case iam.TypeGroup:
		return slices.Contains(a.Groups, rule.Principal.ID)
	}
	return false
}

func level(rule Rule, item Item) int {
	switch rule.Target.Type {
	case Skill:
		if rule.Path == item.Path {
			return 1 << 10
		}
	case iam.TypeNode:
		if strings.HasPrefix(item.Path, rule.Path+"/") {
			return strings.Count(rule.Path, "/") + 1
		}
	case TypeSource:
		if rule.Target.ID == item.Source {
			return 0
		}
	}
	return -1
}

func Decide(rules []Rule, audience Audience, item Item) Verdict {
	if item.Source == Personal {
		verdict := Verdict{Tier: Enabled, On: true}
		if !audience.Personal {
			return Verdict{Tier: Blocked}
		}
		return choose(verdict, rules, audience, item)
	}
	best := -1
	var chosen []Rule
	for _, rule := range rules {
		if !audience.applies(rule) {
			continue
		}
		switch depth := level(rule, item); {
		case depth > best:
			best, chosen = depth, []Rule{rule}
		case depth == best && depth >= 0:
			chosen = append(chosen, rule)
		}
	}
	verdict := Verdict{Tier: fallback(item.Source)}
	if len(chosen) > 0 {
		groups := slices.ContainsFunc(chosen, func(rule Rule) bool { return rule.Principal.Type == iam.TypeGroup })
		verdict.Tier = ""
		for _, rule := range chosen {
			if groups && rule.Principal.Type != iam.TypeGroup {
				continue
			}
			if verdict.Tier == "" || Widest(verdict.Tier, rule.Tier) != verdict.Tier {
				verdict.Tier, verdict.Rule = rule.Tier, &rule
			}
		}
	}
	verdict.On = verdict.Tier == Enabled || verdict.Tier == Required
	return choose(verdict, rules, audience, item)
}

func choose(verdict Verdict, rules []Rule, audience Audience, item Item) Verdict {
	if audience.Member == "" || verdict.Tier == Blocked || verdict.Tier == Required {
		return verdict
	}
	for _, rule := range rules {
		if rule.Principal.Type == iam.TypeMember && rule.Principal.ID == audience.Member && rule.Target.Type == Skill && rule.Path == item.Path {
			verdict.On, verdict.Choice = rule.Tier == Enabled, &rule
		}
	}
	return verdict
}

func fallback(source string) string {
	switch source {
	case Public:
		return Enabled
	case Shared:
		return Blocked
	}
	return Required
}

func Filter(rules []Rule, audience Audience, space string) Availability {
	availability := Availability{Defaults: map[string]bool{}}
	for _, source := range []string{Public, Shared} {
		availability.Defaults[source] = Decide(rules, audience, Item{Source: source}).On
	}
	if !audience.Personal && space != "" {
		availability.Off = append(availability.Off, space)
	}
	seen := map[string]bool{}
	for _, rule := range rules {
		if rule.Path == "" || seen[rule.Path] || rule.Principal.Type != iam.TypeMember && !audience.applies(rule) {
			continue
		}
		if rule.Principal.Type == iam.TypeMember && rule.Principal.ID != audience.Member {
			continue
		}
		seen[rule.Path] = true
		item := Item{Path: rule.Path, Source: rule.Source}
		if rule.Target.Type == iam.TypeNode {
			item.Path += "/"
		}
		if Decide(rules, audience, item).On {
			availability.On = append(availability.On, rule.Path)
		} else {
			availability.Off = append(availability.Off, rule.Path)
		}
	}
	return availability
}
