package skill

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

type File struct {
	Path   string `json:"path" doc:"Path relative to the skill directory, separated by /, such as SKILL.md"`
	Digest string `json:"digest" doc:"sha256: and 64 hex digits of the file content"`
	Size   int64  `json:"size" doc:"Size in bytes"`
}

func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func Canonical(files []File) []byte {
	rows := slices.Clone(files)
	slices.SortFunc(rows, func(first, second File) int { return strings.Compare(first.Path, second.Path) })
	var buffer bytes.Buffer
	for _, file := range rows {
		fmt.Fprintf(&buffer, "%s\t%d\t%s\n", file.Path, file.Size, file.Digest)
	}
	return buffer.Bytes()
}
