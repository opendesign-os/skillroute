package skill

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	Scheme       = "skill://"
	Everything   = "*"
	segmentLimit = 64
	depthLimit   = 8
)

var (
	segmentPattern = regexp.MustCompile(`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`)
	namePattern    = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

func CheckNamespace(namespace string) error {
	parts := strings.Split(namespace, "/")
	if namespace == "" || len(parts) > depthLimit {
		return fmt.Errorf("命名空间 %q 无效：需要 1 到 %d 段", namespace, depthLimit)
	}
	for _, part := range parts {
		if len(part) > segmentLimit || !segmentPattern.MatchString(part) {
			return fmt.Errorf("命名空间 %q 无效：每段只能包含小写字母、数字和 . _ -，以字母或数字开头和结尾，不超过 %d 个字符", namespace, segmentLimit)
		}
	}
	return nil
}

func CheckOwner(owner string) error {
	if len(owner) > segmentLimit || !segmentPattern.MatchString(owner) {
		return fmt.Errorf("所有者 %q 无效：只能包含小写字母、数字和 . _ -，以字母或数字开头和结尾", owner)
	}
	return nil
}

func CheckName(name string) error {
	if len(name) > segmentLimit || !namePattern.MatchString(name) {
		return fmt.Errorf("技能名 %q 无效：只能包含小写字母、数字和连字符，不能以连字符开头或结尾，不能有连续连字符，不超过 %d 个字符", name, segmentLimit)
	}
	return nil
}

func CheckChannel(channel string) error {
	if len(channel) > 32 || !segmentPattern.MatchString(channel) {
		return fmt.Errorf("通道名 %q 无效：只能包含小写字母、数字和 . _ -，不超过 32 个字符", channel)
	}
	return nil
}

func CheckPrincipal(principal string) error {
	kind, name, _ := strings.Cut(principal, ":")
	switch {
	case kind == "user" && CheckOwner(name) == nil:
		return nil
	case kind == "team" && strings.Contains(name, "/") && CheckNamespace(name) == nil:
		return nil
	}
	return fmt.Errorf("授权对象 %q 无效：写作 user:<用户名> 或 team:<组织>/<团队>", principal)
}

func Join(namespace, name string) string {
	return Scheme + namespace + "/" + name
}

func Split(uri string) (string, string, error) {
	path := Path(uri)
	i := strings.LastIndex(path, "/")
	if i <= 0 {
		return "", "", fmt.Errorf("技能 %q 无效：至少要有所有者和名字两段", uri)
	}
	namespace, name := path[:i], path[i+1:]
	if err := CheckNamespace(namespace); err != nil {
		return "", "", err
	}
	if err := CheckName(name); err != nil {
		return "", "", err
	}
	return namespace, name, nil
}

func URI(path string) string {
	return Scheme + Path(path)
}

func Path(uri string) string {
	return strings.TrimPrefix(uri, Scheme)
}

func Owner(path string) string {
	owner, _, _ := strings.Cut(Path(path), "/")
	return owner
}

func Name(uri string) string {
	path := Path(uri)
	return path[strings.LastIndex(path, "/")+1:]
}

func Prefixes(path string) []string {
	parts := strings.Split(Path(path), "/")
	prefixes := make([]string, len(parts))
	for i := range parts {
		prefixes[i] = strings.Join(parts[:i+1], "/")
	}
	return prefixes
}

func Covers(prefix, path string) bool {
	return prefix == Everything || path == prefix || strings.HasPrefix(path, prefix+"/")
}
