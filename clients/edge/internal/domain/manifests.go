package domain

import (
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

func Intact(manifest protocol.Manifest) bool {
	files := make([]skill.File, len(manifest.Files))
	for i, file := range manifest.Files {
		name, ok := strings.CutPrefix(file.URI, manifest.URI+"/")
		if !ok {
			return false
		}
		files[i] = skill.File{Path: name, Digest: file.Digest, Size: file.Size}
	}
	return skill.Digest(skill.Canonical(files)) == manifest.Version
}
