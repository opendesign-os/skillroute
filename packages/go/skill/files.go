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
	Path   string `json:"path"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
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
