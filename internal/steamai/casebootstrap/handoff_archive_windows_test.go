//go:build windows

package casebootstrap

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// holdCaseDocReader 像另一个正在读主档的进程那样占着它：不带共享删除，替换会被拒。
func holdCaseDocReader(t *testing.T, path string) func() {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	return sync.OnceFunc(func() { _ = syscall.CloseHandle(h) })
}

// 主档正被别的进程读着时，替换只在一小段时间内等待；一直被占就如实失败，主档不动，旧交接原文仍在归档件里。
func TestArchiveHandoffWaitsForReadersWithoutForcingReplace(t *testing.T) {
	const body = "## Commander 交接\n\n旧交接原文。\n"
	prepare := func(t *testing.T) (string, string, []byte) {
		caseRoot, markerPath, base := archiveFixture(t)
		raw := append(append([]byte{}, base...), body...)
		writeFile(t, markerPath, raw)
		return caseRoot, markerPath, raw
	}
	t.Run("读句柄很快放开", func(t *testing.T) {
		caseRoot, markerPath, _ := prepare(t)
		release := holdCaseDocReader(t, markerPath)
		defer release()
		time.AfterFunc(400*time.Millisecond, release)
		if _, err := ArchiveHandoff(caseRoot); err != nil {
			t.Fatalf("读句柄放开后应完成归档: %v", err)
		}
		updated, err := os.ReadFile(markerPath)
		if err != nil || bytes.Contains(updated, []byte("旧交接原文")) || !bytes.Contains(updated, []byte("归档到 `archive/CLAUDE-交接归档-")) {
			t.Fatalf("等待后没有完成替换: %v\n%s", err, updated)
		}
	})
	t.Run("写者在等待期间更新主档", func(t *testing.T) {
		caseRoot, markerPath, raw := prepare(t)
		writer, err := os.OpenFile(markerPath, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = writer.Close() })
		const addition = "写者刚保存的决定。\n"
		written := make(chan error, 1)
		archiveStepHook = func() {
			time.AfterFunc(100*time.Millisecond, func() {
				_, err := writer.WriteString(addition)
				written <- errors.Join(err, writer.Close())
			})
		}
		t.Cleanup(func() { archiveStepHook = nil })
		_, err = ArchiveHandoff(caseRoot)
		select {
		case writeErr := <-written:
			if writeErr != nil {
				t.Fatal(writeErr)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("未完成并发写入: %v", err)
		}
		got, readErr := os.ReadFile(markerPath)
		if !errors.Is(err, ErrHandoffChanged) || readErr != nil || !bytes.Equal(got, append(raw, addition...)) {
			t.Fatalf("等待后不该覆盖新决定: %v, %v", err, readErr)
		}
		assertNoArchiveLeftovers(t, caseRoot)
	})
	t.Run("一直被占", func(t *testing.T) {
		caseRoot, markerPath, raw := prepare(t)
		archiveReplaceWait = 300 * time.Millisecond
		t.Cleanup(func() { archiveReplaceWait = 2 * time.Second })
		release := holdCaseDocReader(t, markerPath)
		defer release()
		result, err := ArchiveHandoff(caseRoot)
		if err == nil || !strings.Contains(err.Error(), "替换项目说明失败") || !strings.Contains(err.Error(), "主档未动") || !strings.Contains(err.Error(), result.ArchiveRel) {
			t.Fatalf("主档一直被占时应如实失败并指明归档件: %v", err)
		}
		if got, readErr := os.ReadFile(markerPath); readErr != nil || !bytes.Equal(got, raw) {
			t.Fatal("失败的替换改动了主档")
		}
		archive, err := os.ReadFile(filepath.Join(caseRoot, filepath.FromSlash(result.ArchiveRel)))
		if err != nil || !bytes.Contains(archive, []byte("旧交接原文。")) {
			t.Fatalf("旧交接原文应在归档件里: %v", err)
		}
		assertNoArchiveLeftovers(t, caseRoot)
	})
}
