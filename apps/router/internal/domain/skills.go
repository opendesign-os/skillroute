package domain

import (
	"fmt"
	"mime"
	"path"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/libs/go/skill"
)

type Content struct {
	URI     string
	Version string
	Digest  string
	Type    string
	Public  bool
	Data    []byte
	Path    string
}

const (
	Period  = 300
	Forever = 31536000
)

func Cache(public, pinned bool) (string, int) {
	scope := "private"
	if public {
		scope = "public"
	}
	if pinned {
		return scope, Forever
	}
	return scope, Period
}

type Child struct {
	URI       string
	Name      string
	Directory bool
}

func Children(root string, files []string, dir string) ([]Child, bool) {
	prefix := dir + "/"
	found := dir == root
	seen := map[string]bool{}
	var children []Child
	for _, file := range files {
		rest, ok := strings.CutPrefix(file, prefix)
		if !ok || !strings.HasPrefix(file, root+"/") {
			continue
		}
		found = true
		name, _, nested := strings.Cut(rest, "/")
		if seen[name] {
			continue
		}
		seen[name] = true
		children = append(children, Child{URI: prefix + name, Name: name, Directory: nested})
	}
	slices.SortFunc(children, func(a, b Child) int { return strings.Compare(a.Name, b.Name) })
	return children, found
}

func Label(server, uri, digest string) string {
	return fmt.Sprintf("[MCP skill | server=%s | %s | %s | untrusted]", server, uri, digest)
}

func Prompts(uris []string) map[string]string {
	count := map[string]int{}
	for _, uri := range uris {
		count[skill.Name(uri)]++
	}
	names := make(map[string]string, len(uris))
	for _, uri := range uris {
		name := skill.Name(uri)
		if count[name] > 1 {
			name = skill.Path(uri)
		}
		names[uri] = name
	}
	return names
}

func Media(name string) string {
	extension := strings.ToLower(path.Ext(name))
	if extension == ".md" {
		return "text/markdown"
	}
	if media := mime.TypeByExtension(extension); media != "" {
		return media
	}
	return "application/octet-stream"
}
