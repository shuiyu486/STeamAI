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

// 说明文件超预算只提醒：check 照常通过并报数，Commander 与成员照常启动并各自拿到相关提醒。
func TestDocSizeBudgetsAreAdvisory(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root, "builder")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	var out bytes.Buffer
	a.stdout = &out
	contains := func(want ...string) {
		t.Helper()
		for _, text := range want {
			if !strings.Contains(out.String(), text) {
				t.Fatalf("输出缺少 %q:\n%s", text, out.String())
			}
		}
	}

	// 预算内：check 只给一行汇总，不点名成员，也没有提醒。
	if err := a.run([]string{"check"}); err != nil {
		t.Fatal(err)
	}
	contains("项目框架完整", "说明文件（每个会话启动时全文加载）：主档 ", "/60000 字节（", "字符）；成员任务文件各项最大 ", "/24000 字节，")
	if strings.Contains(out.String(), "builder") || strings.Contains(out.String(), "提醒") {
		t.Fatalf("预算内不该点名成员或提醒:\n%s", out.String())
	}

	markerPath := filepath.Join(root, ".steamai-vnext", "CLAUDE.md")
	memberPath := filepath.Join(root, ".steamai-vnext", "members", "builder", "CLAUDE.md")
	base, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	// 中英混排超过旧字符线，但字节仍有余量。check 和换班不能误催精简。
	if err := os.WriteFile(markerPath, append(append([]byte{}, base...), "\n"+strings.Repeat("文ab", 8000)...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(memberPath, []byte(strings.Repeat("文ab", 4500)), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := a.run([]string{"check"}); err != nil {
		t.Fatal(err)
	}
	contains("成员任务文件各项最大 22500/24000 字节，13500 字符")
	if report := handoffDocReport(filepath.Dir(memberPath)); strings.Contains(out.String()+report, "提醒") {
		t.Fatalf("字节未超预算不应提醒：%s\n%s", out.String(), report)
	}

	// 主档超预算：Commander 的会话提示和控制台都有提醒；成员会话不替 Commander 操心主档。
	inflated := append(append([]byte{}, base...), "\n## Commander 交接\n"+strings.Repeat("旧", 24001)+"\n"...)
	if err := os.WriteFile(markerPath, inflated, 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := a.run(nil); err != nil {
		t.Fatal(err)
	}
	prompt := p.attached[0].Args[3]
	mainSize := fmt.Sprintf(".steamai-vnext/CLAUDE.md 有 %d 字节，超过 60000 字节预算", len(inflated))
	for _, want := range []string{"启动器检查：说明文件超过预算", mainSize, "steamai __archive-handoff", "不影响框架更新"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("Commander 提示缺少 %q:\n%s", want, prompt)
		}
	}
	contains("提醒："+mainSize, "steamai __archive-handoff")
	out.Reset()
	if err := a.run([]string{"__open-member", "--new-session", "builder"}); err != nil {
		t.Fatal(err)
	}
	if err := a.run(p.visible[0].Args); err != nil {
		t.Fatal(err)
	}
	memberPrompt := p.attached[1].Args[3]
	if !strings.Contains(memberPrompt, "只输出在本终端不算回报") {
		t.Fatalf("成员提示没有说明回报通道: %s", memberPrompt)
	}
	if strings.Contains(memberPrompt, "启动器检查") || strings.Contains(memberPrompt, ".steamai-vnext/CLAUDE.md 有") {
		t.Fatalf("主档超预算不该带给成员会话: %s", memberPrompt)
	}

	// 成员自己的任务文件超预算：开成员时提醒 Commander，成员会话启动时提醒本人。
	if err := os.WriteFile(memberPath, []byte(strings.Repeat("任", 10001)), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := a.run([]string{"__open-member", "--continue", "builder"}); err != nil {
		t.Fatal(err)
	}
	contains("提醒：.steamai-vnext/members/builder/CLAUDE.md 有 30003 字节")
	if err := a.run(p.visible[1].Args); err != nil {
		t.Fatal(err)
	}
	memberPrompt = p.attached[2].Args[3]
	if !strings.Contains(memberPrompt, "启动器检查：你的任务文件 ./CLAUDE.md 有 30003 字节，超过 24000 字节预算") || !strings.Contains(memberPrompt, "你的单写文件") {
		t.Fatalf("成员会话没有收到自己任务文件的超预算提醒: %s", memberPrompt)
	}
	if strings.Contains(memberPrompt, ".steamai-vnext/CLAUDE.md 有") {
		t.Fatalf("成员会话不该替 Commander 操心主档: %s", memberPrompt)
	}

	// check 逐条点名，但不算检查不通过；完全核对也不因此不通过。
	out.Reset()
	if err := a.run([]string{"check"}); err != nil {
		t.Fatalf("说明文件超预算不该让 check 失败: %v", err)
	}
	contains("项目框架完整", "成员任务文件各项最大 30003/24000 字节，10001 字符", "提醒："+mainSize, "提醒：.steamai-vnext/members/builder/CLAUDE.md 有 30003 字节")
	if state, _, err := inspectProject(root); err != nil || state != caseCurrent {
		t.Fatalf("说明文件超预算不该让完全核对不通过: %v", err)
	}
}

func TestDocByteLimitsAreAdvisoryAtHandoff(t *testing.T) {
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root, "builder")
	dir := filepath.Join(root, ".steamai-vnext", "members", "builder")
	path := filepath.Join(dir, "CLAUDE.md")
	for _, extra := range []string{"", "!"} {
		if err := os.WriteFile(path, []byte(strings.Repeat("文", 8000)+extra), 0o644); err != nil {
			t.Fatal(err)
		}
		report := handoffDocReport(dir)
		if strings.Contains(report, "提醒：") != (extra != "") || !strings.Contains(report, "字节 / SHA-256") ||
			extra != "" && !strings.Contains(report, "有 24001 字节，超过 24000 字节预算（8001 字符）") {
			t.Fatalf("成员交接字节边界不符：%s", report)
		}
	}
}

func TestArchiveHandoffCommand(t *testing.T) {
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root)
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	var out bytes.Buffer
	a.stdout = &out
	if err := a.run([]string{"__archive-handoff", "extra"}); err == nil || !strings.Contains(err.Error(), "不接受参数") {
		t.Fatalf("归档不该接受参数: %v", err)
	}
	markerPath := filepath.Join(root, ".steamai-vnext", "CLAUDE.md")
	base, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	raw := append(append([]byte{}, base...), "\n## Commander 交接\n\n旧交接原文。\n"...)
	if err := os.WriteFile(markerPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.run([]string{"__archive-handoff"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"已归档：.steamai-vnext/archive/CLAUDE-交接归档-", "逐字未改", "请用 Edit 在「## Commander 交接」下写回当前交接"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("归档输出缺少 %q:\n%s", want, out.String())
		}
	}
	updated, err := os.ReadFile(markerPath)
	if err != nil || bytes.Contains(updated, []byte("旧交接原文")) || !strings.Contains(string(updated), "archive/CLAUDE-交接归档-") {
		t.Fatalf("主档的交接段没有换成归档指针: %v\n%s", err, updated)
	}
	entries, err := os.ReadDir(filepath.Join(root, ".steamai-vnext", "archive"))
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "CLAUDE-交接归档-") {
		t.Fatalf("归档目录应只有一个归档件: %v %v", entries, err)
	}
	archive, err := os.ReadFile(filepath.Join(root, ".steamai-vnext", "archive", entries[0].Name()))
	if err != nil || !bytes.Contains(archive, []byte("旧交接原文。")) {
		t.Fatalf("归档件没有保存旧交接原文: %v", err)
	}
	out.Reset()
	if err := a.run([]string{"__archive-handoff"}); err != nil || !strings.Contains(out.String(), "没有可归档的正文") || !strings.Contains(out.String(), "主档只留出处") {
		t.Fatalf("交接段已空时应如实说明: %v\n%s", err, out.String())
	}
	if len(p.attached)+len(p.visible) != 0 {
		t.Fatal("归档不应启动会话")
	}
	empty := t.TempDir()
	a.cwd = func() (string, error) { return empty, nil }
	if err := a.run([]string{"__archive-handoff"}); err == nil || !strings.Contains(err.Error(), "不是已建的 STeamAI 项目") {
		t.Fatalf("不该在非项目目录归档: %v", err)
	}
	if entries, err := os.ReadDir(empty); err != nil || len(entries) != 0 {
		t.Fatal("非项目目录被写入文件")
	}
}

func TestHandoffDocReportCarriesMeasuredNumbersOnly(t *testing.T) {
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root, "worker")
	dir := filepath.Join(root, ".steamai-vnext", "members", "worker")
	member := []byte("# Member\n断点：第三步。\n")
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), member, 0o644); err != nil {
		t.Fatal(err)
	}
	report := handoffDocReport(dir)
	for _, want := range []string{
		"随回执原样转交",
		fmt.Sprintf("成员文件 .steamai-vnext/members/worker/CLAUDE.md：%d 字符 / %d 字节 / SHA-256 %x", utf8.RuneCount(member), len(member), sha256.Sum256(member)),
		"主档 .steamai-vnext/CLAUDE.md：",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("回执后的实量缺少 %q:\n%s", want, report)
		}
	}
	if strings.Contains(report, root) || strings.Contains(report, "断点：第三步") || strings.Contains(report, "提醒") {
		t.Fatalf("实量不该带绝对路径、文件正文或无关提醒:\n%s", report)
	}
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte(strings.Repeat("任", 10001)), 0o644); err != nil {
		t.Fatal(err)
	}
	if report := handoffDocReport(dir); !strings.Contains(report, "提醒：.steamai-vnext/members/worker/CLAUDE.md 有 30003 字节") {
		t.Fatalf("任务文件超预算时回执后应有提醒:\n%s", report)
	}
}
