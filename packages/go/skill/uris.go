package skill

import (
	"regexp"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/locale"
)

const (
	Scheme       = "skill://"
	Personal     = "~"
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
	for index, part := range parts {
		if index == 1 && strings.HasPrefix(part, Personal) {
			part = part[len(Personal):]
			if len(parts) > 2 {
				return locale.Errorf("Invalid namespace %q: a personal space has no namespaces below it", namespace)
			}
		}
		if len(part) > segmentLimit || !namePattern.MatchString(part) {
			return locale.Errorf("Invalid namespace %q: each segment may contain only lowercase letters, digits and single hyphens, must not start or end with a hyphen, and must be at most %d characters", namespace, segmentLimit)
		}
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

func Entry(uri string) string {
	return uri + "/" + Filename
}

func Root(uri string) (string, error) {
	root, ok := strings.CutSuffix(uri, "/"+Filename)
	if !ok {
		return "", locale.Errorf("Invalid skill %q: use the URI of its SKILL.md, such as skill://acme/billing/refunds/SKILL.md", uri)
	}
	if _, _, err := Split(root); err != nil {
		return "", err
	}
	return root, nil
}

func URI(path string) string {
	return Scheme + Path(path)
}

func Path(uri string) string {
	return strings.TrimPrefix(uri, Scheme)
}

func Owner(path string) string {
	parts := strings.SplitN(Path(path), "/", 3)
	if len(parts) == 3 && strings.HasPrefix(parts[1], Personal) {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

func Tenant(path string) string {
	tenant, _, _ := strings.Cut(Path(path), "/")
	return tenant
}

func Space(path string) bool {
	return Owner(path) != Tenant(path)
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
