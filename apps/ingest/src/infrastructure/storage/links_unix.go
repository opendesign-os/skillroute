//go:build !windows

package storage

import (
	"io/fs"
	"syscall"
)

func links(_ string, info fs.FileInfo) (uint32, error) {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint32(stat.Nlink), nil
	}
	return 1, nil
}
