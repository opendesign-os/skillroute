package skill

import (
	"fmt"
	"mime"
	"path"
	"slices"
	"strings"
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

func (c Content) Scope() string {
	if c.Public {
		return "public"
	}
	return "private"
}

type Child struct {
	URI       string
	Name      string
	Directory bool
}

func Children(root string, files []string, directory string) ([]Child, bool) {
	prefix := directory + "/"
	found := directory == root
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
	slices.SortFunc(children, func(first, second Child) int { return strings.Compare(first.Name, second.Name) })
	return children, found
}

func Label(server, uri, digest string) string {
	return fmt.Sprintf("[MCP skill | server=%s | %s | %s | untrusted]", server, uri, digest)
}

func Prompts(uris []string) map[string]string {
	count := map[string]int{}
	for _, uri := range uris {
		count[Name(uri)]++
	}
	names := make(map[string]string, len(uris))
	for _, uri := range uris {
		name := Name(uri)
		if count[name] > 1 {
			name = Path(uri)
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
