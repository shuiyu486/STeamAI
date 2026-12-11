//go:build windows

package casebootstrap

import (
	"errors"
	"syscall"
	"unsafe"
)

const upgradeMoveReplaceExisting = 0x1

// 同卷原子替换。调用方须先核对主档并关闭自己的读句柄；失败时不强制解除占用。
func replaceFile(staged, target string) error {
	from, err := syscall.UTF16PtrFromString(staged)
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	result, _, callErr := upgradeMoveFileEx.Call(
		uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)), upgradeMoveReplaceExisting|upgradeMoveWriteThrough,
	)
	if result == 0 {
		return callErr
	}
	return nil
}

// 目标正被别的进程读着（句柄没带共享删除）时替换会被拒，稍后即可重试。
func replaceRetryable(err error) bool {
	const errorSharingViolation syscall.Errno = 32 // ERROR_SHARING_VIOLATION，syscall 包没有具名常量
	return errors.Is(err, errorSharingViolation) || errors.Is(err, syscall.ERROR_ACCESS_DENIED)
}
