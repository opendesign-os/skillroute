package value_objects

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
	slices.SortFunc(rows, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	var b bytes.Buffer
	for _, f := range rows {
		fmt.Fprintf(&b, "%s\t%d\t%s\n", f.Path, f.Size, f.Digest)
	}
	return b.Bytes()
}
