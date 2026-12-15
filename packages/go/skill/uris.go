package skill

import (
	"regexp"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

const (
	Scheme       = "skill://"
	Everything   = "*"
	segmentLimit = 64
	depthLimit   = 8
	channelLimit = 32
)

var (
	segmentPattern = regexp.MustCompile(`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`)
	namePattern    = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

func CheckNamespace(namespace string) error {
	parts := strings.Split(namespace, "/")
	if namespace == "" || len(parts) > depthLimit {
		return locale.Errorf("Invalid namespace %q: it needs 1 to %d segments", namespace, depthLimit)
	}
	for _, part := range parts {
		if len(part) > segmentLimit || !segmentPattern.MatchString(part) {
			return locale.Errorf("Invalid namespace %q: each segment may contain only lowercase letters, digits, '.', '_' and '-', must start and end with a letter or digit, and must be at most %d characters", namespace, segmentLimit)
		}
	}
	return nil
}

func CheckOwner(owner string) error {
	if len(owner) > segmentLimit || !segmentPattern.MatchString(owner) {
		return locale.Errorf("Invalid owner %q: it may contain only lowercase letters, digits, '.', '_' and '-', and must start and end with a letter or digit", owner)
	}
	return nil
}

func CheckName(name string) error {
	if len(name) > segmentLimit || !namePattern.MatchString(name) {
		return locale.Errorf("Invalid skill name %q: it may contain only lowercase letters, digits and single hyphens, must not start or end with a hyphen, and must be at most %d characters", name, segmentLimit)
	}
	return nil
}

func CheckChannel(channel string) error {
	if len(channel) > channelLimit || !segmentPattern.MatchString(channel) {
		return locale.Errorf("Invalid channel %q: it may contain only lowercase letters, digits, '.', '_' and '-', and must be at most %d characters", channel, channelLimit)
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
	return locale.Errorf("Invalid principal %q: write user:<user> or team:<org>/<team>", principal)
}

func Join(namespace, name string) string {
	return Scheme + namespace + "/" + name
}

func Split(uri string) (string, string, error) {
	path, ok := strings.CutPrefix(uri, Scheme)
	if !ok {
		return "", "", locale.Errorf("Invalid skill %q: it must start with %s", uri, Scheme)
	}
	i := strings.LastIndex(path, "/")
	if i <= 0 {
		return "", "", locale.Errorf("Invalid skill %q: it needs at least an owner and a name", uri)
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
