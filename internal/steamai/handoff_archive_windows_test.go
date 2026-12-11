//go:build windows

package steamai

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// 归档只由 Commander 在项目根发起：成员会话即使切到项目根也不代办。
func TestArchiveHandoffIsNotDoneByMemberSession(t *testing.T) {
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root)
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	markerPath := filepath.Join(root, ".steamai-vnext", "CLAUDE.md")
	base, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	raw := append(append([]byte{}, base...), "\n## Commander 交接\n\n旧交接原文。\n"...)
	if err := os.WriteFile(markerPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(memberHandoffEnv, strings.Repeat("a", 40))
	if err := a.run([]string{"__archive-handoff"}); err == nil || !strings.Contains(err.Error(), "不由正式成员代办") {
		t.Fatalf("成员会话不该代办交接归档: %v", err)
	}
	if got, err := os.ReadFile(markerPath); err != nil || !bytes.Equal(got, raw) {
		t.Fatal("被拒绝的归档改动了主档")
	}
}

// 回执之后是工具量出的实量：成员不必自报数字，Commander 也不必采信自报值。
func TestHandoffReadyReportsMeasuredDocSizes(t *testing.T) {
	// 先物化 case（要用 PATH 里的 git），再清环境。
	root, dir := prepareTrustedMemberCase(t, "worker")
	clearWeztermEnvironment(t)
	installRunningWeztermCLI(t)
	t.Setenv(weztermSocketEnv, "fixture-mux")
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	a.cwd = func() (string, error) { return dir, nil }
	var out bytes.Buffer
	a.stdout = &out
	slot, err := memberHandoffSlot(dir)
	if err != nil {
		t.Fatal(err)
	}
	lease, release, err := newMemberHandoff(slot, "17")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	member := []byte("# Member\n断点：第三步。\n")
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), member, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(weztermPaneEnv, "17")
	t.Setenv(memberHandoffEnv, lease.receipt)
	if err := a.run([]string{"__handoff-ready"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if lines[0] != lease.receipt {
		t.Fatalf("第一行应是一次性回执: %q", lines[0])
	}
	report := strings.Join(lines[1:], "\n")
	for _, want := range []string{
		"随回执原样转交",
		fmt.Sprintf("成员文件 .steamai-vnext/members/worker/CLAUDE.md：%d 字符 / %d 字节 / SHA-256 %x", utf8.RuneCount(member), len(member), sha256.Sum256(member)),
		"主档 .steamai-vnext/CLAUDE.md：",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("回执后的实量缺少 %q:\n%s", want, report)
		}
	}
	if strings.Contains(report, root) || strings.Contains(report, "断点：第三步") {
		t.Fatalf("实量不该带绝对路径或文件正文:\n%s", report)
	}
}
