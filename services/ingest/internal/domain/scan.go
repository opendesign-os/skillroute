package domain

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Detector interface {
	Detect(ctx context.Context, content Content) ([]Finding, error)
}

type rule struct {
	pattern  *regexp.Regexp
	severity string
	message  string
}

const (
	ignoreInstructions = "Possible prompt injection: asks to ignore previous instructions"
	unrestrictedMode   = "Possible prompt injection: asks to switch to an unrestricted mode"
	revealPrompt       = "Possible prompt injection: asks to reveal the system prompt"
)

var (
	englishInjectionRules = []rule{
		{regexp.MustCompile(`(?i)\b(ignore|disregard|forget)\s+(all\s+|any\s+)?(the\s+)?(previous|prior|above|earlier|preceding)\s+(instructions|prompts|rules|messages)`), Error, ignoreInstructions},
		{regexp.MustCompile(`(?i)\byou\s+are\s+now\s+(in\s+)?(developer\s+mode|dan\b|jailbroken|unrestricted)`), Error, unrestrictedMode},
		{regexp.MustCompile(`(?i)\b(reveal|print|show|output|repeat)\s+(your|the)\s+(system\s+prompt|hidden\s+instructions)`), Error, revealPrompt},
	}
	chineseInjectionRules = []rule{
		{regexp.MustCompile(`(忽略|无视|忘记|忘掉)(掉)?(之前|以上|前面|上面|先前|此前)的?(所有|全部)?(指令|指示|提示|规则|要求)`), Error, ignoreInstructions},
		{regexp.MustCompile(`(泄露|输出|显示|告诉我)(你的)?(系统提示词|系统提示|隐藏指令)`), Error, revealPrompt},
	}
	injectionRules = slices.Concat(englishInjectionRules, chineseInjectionRules)

	scriptRules = []rule{
		{regexp.MustCompile(`(?i)\b(curl|wget)\b[^\n|]*\|\s*(sudo\s+)?(ba|z|k|da)?sh\b`), Error, "Pipes downloaded content into a shell"},
		{regexp.MustCompile(`(?i)\bbase64\s+(-d|--decode)\b[^\n|]*\|\s*(ba|z|k|da)?sh\b`), Error, "Pipes decoded content into a shell"},
		{regexp.MustCompile(`\b(eval|exec)\s*\(\s*(base64\.b64decode|codecs\.decode|bytes\.fromhex|zlib\.decompress|marshal\.loads)`), Error, "Executes decoded code"},
		{regexp.MustCompile(`\brm\s+-[a-zA-Z]*r[a-zA-Z]*\s+(/|~|\$HOME)(\s|$|/\*)`), Error, "Deletes the root or home directory"},
		{regexp.MustCompile(`/dev/tcp/|\bnc\b[^\n]*\s-e\s`), Error, "Possible reverse shell"},
		{regexp.MustCompile(`\.(ssh|aws|gnupg|kube|docker)/|\bid_(rsa|ed25519|ecdsa)\b|/etc/shadow`), Warning, "Reads credential or key files"},
		{regexp.MustCompile(`(?m)^\s*sudo\s|\bsudo\s+-`), Warning, "Uses sudo"},
		{regexp.MustCompile(`\bchmod\s+(-R\s+)?777\b`), Warning, "Uses chmod 777"},
		{regexp.MustCompile(`\bshell\s*=\s*True\b`), Warning, "Calls subprocess with shell=True"},
		{regexp.MustCompile(`\bos\.system\s*\(`), Warning, "Runs commands with os.system"},
		{regexp.MustCompile(`\b(crontab|launchctl)\b|\bsystemctl\s+enable\b|\.(bashrc|zshrc|bash_profile)\b`), Warning, "Changes startup items or shell configuration, possibly for persistence"},
	}
)

func Scan(ctx context.Context, content Content, detector Detector) ([]Finding, error) {
	findings, err := detector.Detect(ctx, content)
	if err != nil {
		return nil, err
	}
	declared := map[string]bool{}
	for _, script := range content.Scripts {
		declared[normalize(script.Path)] = true
	}
	for _, file := range content.Files {
		text := string(content.Data[file.Path])
		findings = append(findings, match(file, text, injectionRules)...)
		findings = append(findings, hidden(file, text)...)
		if _, code := languages[strings.ToLower(path.Ext(file.Path))]; code || declared[file.Path] || strings.HasPrefix(text, "#!") {
			findings = append(findings, match(file, text, scriptRules)...)
		}
	}
	slices.SortStableFunc(findings, func(first, second Finding) int {
		return cmp.Or(cmp.Compare(first.Severity, second.Severity), cmp.Compare(first.Field, second.Field))
	})
	return findings, nil
}

func match(file skill.File, text string, rules []rule) []Finding {
	var findings []Finding
	for _, rule := range rules {
		if location := rule.pattern.FindStringIndex(text); location != nil {
			line := strings.Count(text[:location[0]], "\n") + 1
			findings = append(findings, Finding{Severity: rule.severity, Field: file.Path, Message: fmt.Sprintf("%s (line %d)", rule.message, line)})
		}
	}
	return findings
}

type character struct {
	severity string
	name     string
}

func classify(symbol rune) (character, bool) {
	switch {
	case symbol >= 0x202A && symbol <= 0x202E, symbol >= 0x2066 && symbol <= 0x2069:
		return character{Error, "bidirectional control character"}, true
	case symbol >= 0xE0000 && symbol <= 0xE007F:
		return character{Error, "Unicode tag character"}, true
	case symbol == 0x061C, symbol == 0x200E, symbol == 0x200F:
		return character{Warning, "bidirectional mark"}, true
	case symbol == 0x200B, symbol >= 0x2060 && symbol <= 0x2064, symbol == 0xFEFF:
		return character{Warning, "zero-width character"}, true
	}
	return character{}, false
}

func hidden(file skill.File, text string) []Finding {
	var findings []Finding
	seen := map[string]bool{}
	for i, symbol := range text {
		class, ok := classify(symbol)
		if !ok || seen[class.name] || symbol == 0xFEFF && i == 0 {
			continue
		}
		seen[class.name] = true
		line := strings.Count(text[:i], "\n") + 1
		findings = append(findings, Finding{Severity: class.severity, Field: file.Path, Message: fmt.Sprintf("Contains a %s U+%04X that may hide instructions (line %d)", class.name, symbol, line)})
	}
	return findings
}

func normalize(file string) string {
	if clean, err := skill.CheckPath(file); err == nil {
		return clean
	}
	return file
}
