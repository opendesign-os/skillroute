//go:build windows

package clients

import (
	"io/fs"
	"syscall"
)

func linked(path string, _ fs.FileInfo) (bool, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false, err
	}
	handle, err := syscall.CreateFile(name, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil,
		syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return false, err
	}
	defer func() { _ = syscall.CloseHandle(handle) }()
	var metadata syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &metadata); err != nil {
		return false, err
	}
	return metadata.NumberOfLinks > 1, nil
}
