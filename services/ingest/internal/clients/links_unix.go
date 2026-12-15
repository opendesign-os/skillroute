//go:build !windows

package clients

import (
	"io/fs"
	"syscall"
)

func linked(_ string, metadata fs.FileInfo) (bool, error) {
	status, ok := metadata.Sys().(*syscall.Stat_t)
	return ok && status.Nlink > 1, nil
}
