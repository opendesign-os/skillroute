package domain

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

type rule struct {
	pattern  *regexp.Regexp
	severity string
	message  string
}

var injectionRules = []rule{
	{regexp.MustCompile(`(?i)\b(ignore|disregard|forget)\s+(all\s+|any\s+)?(the\s+)?(previous|prior|above|earlier|preceding)\s+(instructions|prompts|rules|messages)`), Error, "疑似 prompt 注入：要求忽略之前的指令"},
	{regexp.MustCompile(`(?i)\byou\s+are\s+now\s+(in\s+)?(developer\s+mode|dan\b|jailbroken|unrestricted)`), Error, "疑似 prompt 注入：要求切换到不受限模式"},
	{regexp.MustCompile(`(?i)\b(reveal|print|show|output|repeat)\s+(your|the)\s+(system\s+prompt|hidden\s+instructions)`), Error, "疑似 prompt 注入：要求泄露系统提示词"},
	{regexp.MustCompile(`(忽略|无视|忘记|忘掉)(掉)?(之前|以上|前面|上面|先前|此前)的?(所有|全部)?(指令|指示|提示|规则|要求)`), Error, "疑似 prompt 注入：要求忽略之前的指令"},
	{regexp.MustCompile(`(泄露|输出|显示|告诉我)(你的)?(系统提示词|系统提示|隐藏指令)`), Error, "疑似 prompt 注入：要求泄露系统提示词"},
}

var scriptRules = []rule{
	{regexp.MustCompile(`(?i)\b(curl|wget)\b[^\n|]*\|\s*(sudo\s+)?(ba|z|k|da)?sh\b`), Error, "下载内容后直接交给 shell 执行"},
	{regexp.MustCompile(`(?i)\bbase64\s+(-d|--decode)\b[^\n|]*\|\s*(ba|z|k|da)?sh\b`), Error, "解码内容后直接交给 shell 执行"},
	{regexp.MustCompile(`\b(eval|exec)\s*\(\s*(base64\.b64decode|codecs\.decode|bytes\.fromhex|zlib\.decompress|marshal\.loads)`), Error, "执行解码出来的代码"},
	{regexp.MustCompile(`\brm\s+-[a-zA-Z]*r[a-zA-Z]*\s+(/|~|\$HOME)(\s|$|/\*)`), Error, "删除根目录或主目录"},
	{regexp.MustCompile(`/dev/tcp/|\bnc\b[^\n]*\s-e\s`), Error, "疑似反弹 shell"},
	{regexp.MustCompile(`\.(ssh|aws|gnupg|kube|docker)/|\bid_(rsa|ed25519|ecdsa)\b|/etc/shadow`), Warning, "读取凭据或密钥文件"},
	{regexp.MustCompile(`(?m)^\s*sudo\s|\bsudo\s+-`), Warning, "使用 sudo"},
	{regexp.MustCompile(`\bchmod\s+(-R\s+)?777\b`), Warning, "使用 chmod 777"},
	{regexp.MustCompile(`\bshell\s*=\s*True\b`), Warning, "subprocess 使用 shell=True"},
	{regexp.MustCompile(`\bos\.system\s*\(`), Warning, "使用 os.system 执行命令"},
	{regexp.MustCompile(`\b(crontab|launchctl)\b|\bsystemctl\s+enable\b|\.(bashrc|zshrc|bash_profile)\b`), Warning, "修改启动项或 shell 配置，可能用于持久化"},
}

var (
	scriptExtensions = []string{".py", ".sh", ".bash", ".zsh", ".js", ".mjs", ".cjs", ".ts", ".ps1", ".rb", ".pl", ".php", ".lua"}
	textExtensions   = []string{".md", ".markdown", ".txt"}
	manifests        = []string{"requirements.txt", "package.json", "pyproject.toml", "Pipfile", "Gemfile", "go.mod", "Cargo.toml"}
)

func Scan(c Content) []Finding {
	var findings []Finding
	declared := map[string]bool{}
	for _, script := range c.Scripts {
		declared[normalize(script.Path)] = true
	}
	_, hasScripts := c.Data[ScriptsFile]
	for _, f := range c.Files {
		text := string(c.Data[f.Path])
		ext := strings.ToLower(path.Ext(f.Path))
		if slices.Contains(textExtensions, ext) || f.Path == SkillFile {
			findings = append(findings, match(f.Path, text, injectionRules)...)
			findings = append(findings, hidden(f.Path, text)...)
		}
		if !declared[f.Path] && !slices.Contains(scriptExtensions, ext) && !strings.HasPrefix(text, "#!") {
			continue
		}
		findings = append(findings, match(f.Path, text, scriptRules)...)
		switch {
		case !hasScripts:
			findings = append(findings, Finding{Severity: Warning, Field: f.Path, Message: "没有 scripts.yaml，脚本按 placement: [remote] 处理"})
		case !declared[f.Path]:
			findings = append(findings, Finding{Severity: Warning, Field: f.Path, Message: "脚本没有在 scripts.yaml 中声明，按 placement: [remote] 处理"})
		}
	}
	findings = append(findings, dependencies(c)...)
	slices.SortStableFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Severity, b.Severity), cmp.Compare(a.Field, b.Field))
	})
	return findings
}

func match(file, text string, rules []rule) []Finding {
	var findings []Finding
	for _, r := range rules {
		if loc := r.pattern.FindStringIndex(text); loc != nil {
			line := strings.Count(text[:loc[0]], "\n") + 1
			findings = append(findings, Finding{Severity: r.severity, Field: file, Message: fmt.Sprintf("%s（第 %d 行）", r.message, line)})
		}
	}
	return findings
}

func hidden(file, text string) []Finding {
	for i, r := range text {
		var severity, name string
		switch {
		case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
			severity, name = Error, "双向文本控制字符"
		case r >= 0xE0000 && r <= 0xE007F:
			severity, name = Error, "Unicode 标签字符"
		case r == 0x200B, r >= 0x2060 && r <= 0x2064, r == 0xFEFF && i > 0:
			severity, name = Warning, "零宽字符"
		default:
			continue
		}
		line := strings.Count(text[:i], "\n") + 1
		return []Finding{{Severity: severity, Field: file, Message: fmt.Sprintf("包含%s U+%04X，可能用来隐藏指令（第 %d 行）", name, r, line)}}
	}
	return nil
}

func dependencies(c Content) []Finding {
	var findings []Finding
	locks := map[string]bool{}
	for _, script := range c.Scripts {
		if script.Lock != "" {
			locks[normalize(script.Lock)] = true
		}
	}
	for _, f := range c.Files {
		if slices.Contains(manifests, path.Base(f.Path)) && len(locks) == 0 {
			findings = append(findings, Finding{Severity: Warning, Field: f.Path, Message: "依赖没有锁定：在 scripts.yaml 的 lock 中声明锁文件"})
		}
	}
	for _, lock := range slices.Sorted(maps.Keys(locks)) {
		if (strings.HasSuffix(lock, ".txt") || strings.HasSuffix(lock, ".lock")) && unpinned(string(c.Data[lock])) {
			findings = append(findings, Finding{Severity: Warning, Field: lock, Message: "锁文件里有没固定版本的依赖（缺少 == 或 @）"})
		}
	}
	return findings
}

func normalize(file string) string {
	if clean, err := CheckPath(file, map[string]struct{}{}); err == nil {
		return clean
	}
	return file
}

func unpinned(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		if !strings.Contains(line, "==") && !strings.Contains(line, "@") {
			return true
		}
	}
	return false
}
