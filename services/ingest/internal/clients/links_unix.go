//go:build !windows

package clients

import (
	"io/fs"
	"syscall"
)

func linked(_ string, info fs.FileInfo) (bool, error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Nlink > 1, nil
}
