//go:build !windows

package casebootstrap

import "os"

// 非 Windows 不是产品路径。
func replaceFile(staged, target string) error { return os.Rename(staged, target) }

func replaceRetryable(error) bool { return false }
