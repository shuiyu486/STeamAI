package casebootstrap

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// archiveFixture 物化一个 current case，返回 case 根、主档路径和刚建好的主档字节。
func archiveFixture(t *testing.T) (string, string, []byte) {
	t.Helper()
	git, source := canonicalFixture(t)
	caseRoot := newCaseRoot(t)
	facts := fixtureFacts()
	preview, err := BuildPreview(git, source, caseRoot, facts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(git, source, caseRoot, facts, ConfirmationPrefix+preview.Identity); err != nil {
		t.Fatal(err)
	}
	markerPath := filepath.Join(caseRoot, filepath.FromSlash(caseMarkerRel))
	base, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	return caseRoot, markerPath, base
}

// 交接段正文逐字进归档件；标题前与交接段之后的字节原样，BOM、CRLF 都保留；主档仍通过完全核对。
func TestArchiveHandoffMovesBodyVerbatimAndLeavesPointer(t *testing.T) {
	caseRoot, markerPath, base := archiveFixture(t)
	bom := []byte("\xef\xbb\xbf")
	// 正文含段内小标题，并以交接段与下一段之间的空行结尾。
	body := "\r\n旧交接第一段。\r\n\r\n### 甲线\r\n- 做到第三步，下一步待用户确认。\r\n\r\n"
	const tail = "## 项目备注\r\n交接之后的自定义段。\r\n"
	head := append(bom, bytes.ReplaceAll(base, []byte("\n"), []byte("\r\n"))...)
	raw := append(append([]byte{}, head...), []byte("\r\n## Commander 交接\r\n"+body+tail)...)
	writeFile(t, markerPath, raw)

	result, err := ArchiveHandoff(caseRoot)
	if err != nil {
		t.Fatal(err)
	}
	const prefix, suffix = ".steamai-vnext/archive/CLAUDE-交接归档-", ".md"
	if !strings.HasPrefix(result.ArchiveRel, prefix) || !strings.HasSuffix(result.ArchiveRel, suffix) || len(result.ArchiveRel) != len(prefix)+len("20060102-150405")+len(suffix) {
		t.Fatalf("归档件名称不符: %q", result.ArchiveRel)
	}
	archive, err := os.ReadFile(filepath.Join(caseRoot, filepath.FromSlash(result.ArchiveRel)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(archive, []byte("# Commander 交接历史归档\r\n")) || !bytes.Contains(archive, []byte("## Commander 交接（归档原文）\r\n"+body)) {
		t.Fatalf("归档件没有逐字保存交接正文:\n%s", archive)
	}
	name := strings.TrimPrefix(result.ArchiveRel, ".steamai-vnext/archive/")
	pointer := "（历史交接已逐字归档到 `archive/" + name + "`；追溯时按关键词检索，不通读。当前交接由 Commander 在本段重新写。）"
	updated, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	// 指针行与下一段之间保留一个空行。
	want := append(append(append([]byte{}, head...), []byte("\r\n## Commander 交接\r\n"+pointer+"\r\n\r\n")...), tail...)
	if !bytes.Equal(updated, want) {
		t.Fatalf("主档与预期不符:\n--- got ---\n%s\n--- want ---\n%s", updated, want)
	}
	// 挪走的正文换成「指针行＋一个空行」。
	if result.ArchivedChars != utf8.RuneCountInString(body) || result.BeforeChars-result.AfterChars != utf8.RuneCountInString(body)-utf8.RuneCountInString(pointer)-2*utf8.RuneCountInString("\r\n") {
		t.Fatalf("字符数不符: %+v", result)
	}
	if _, err := InspectCurrent(caseRoot); err != nil {
		t.Fatalf("归档后项目应仍通过完全核对: %v", err)
	}
	// 交接段已空：再归档不改动任何文件。
	entries, err := os.ReadDir(filepath.Join(caseRoot, ".steamai-vnext", "archive"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("归档目录应只有一个文件: %v %v", entries, err)
	}
	if _, err := ArchiveHandoff(caseRoot); !errors.Is(err, ErrHandoffEmpty) {
		t.Fatalf("交接段已空时应报无可归档: %v", err)
	}
	if again, err := os.ReadFile(markerPath); err != nil || !bytes.Equal(again, updated) {
		t.Fatal("空交接段的归档改动了主档")
	}
	assertNoArchiveLeftovers(t, caseRoot)
}

// 交接段在文末（模板形态）：指针行之后不额外加空行，指针指向这次的归档件。
func TestArchiveHandoffAtEndOfFile(t *testing.T) {
	caseRoot, markerPath, base := archiveFixture(t)
	raw := append(append([]byte{}, base...), "\n## Commander 交接\n\n（由 Commander 按重要变化更新。）\n"...)
	writeFile(t, markerPath, raw)
	result, err := ArchiveHandoff(caseRoot)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	head := append(append([]byte{}, base...), "\n## Commander 交接\n"...)
	rest := string(updated[len(head):])
	if !bytes.HasPrefix(updated, head) || strings.Count(rest, "\n") != 1 || !strings.HasSuffix(rest, "。）\n") ||
		!strings.HasPrefix(result.ArchiveRel, ".steamai-vnext/archive/") || !strings.Contains(rest, strings.TrimPrefix(result.ArchiveRel, ".steamai-vnext/")) {
		t.Fatalf("文末交接段归档后的主档不符:\n%s\n%+v", updated, result)
	}
}

// 找不到唯一的交接段时不动主档，错误里不回显文件内容。
func TestArchiveHandoffNeedsUniqueHandoffSection(t *testing.T) {
	for name, text := range map[string]string{
		"没有交接段":  "## 项目备注\nfixture-private-note\n",
		"只有示例":   "## 项目备注\n~~~md\n## Commander 交接\n~~~\n",
		"交接段不唯一": "## Commander 交接\n甲\n## Commander 交接\n乙\n",
	} {
		t.Run(name, func(t *testing.T) {
			caseRoot, markerPath, base := archiveFixture(t)
			raw := append(append([]byte{}, base...), text...)
			writeFile(t, markerPath, raw)
			_, err := ArchiveHandoff(caseRoot)
			if err == nil || !strings.Contains(err.Error(), "找不到唯一的「## Commander 交接」段") || strings.Contains(err.Error(), "fixture-private-note") {
				t.Fatalf("应拒绝且不回显内容: %v", err)
			}
			if got, readErr := os.ReadFile(markerPath); readErr != nil || !bytes.Equal(got, raw) {
				t.Fatal("被拒绝的归档改动了主档")
			}
			if _, statErr := os.Stat(filepath.Join(caseRoot, ".steamai-vnext", "archive")); !os.IsNotExist(statErr) {
				t.Fatal("被拒绝的归档留下了归档目录")
			}
			assertNoArchiveLeftovers(t, caseRoot)
		})
	}
}

// 归档件写好后主档被别人改过：主档保持对方写入的内容，旧交接原文已在归档件里，错误指明位置。
func TestArchiveHandoffKeepsConcurrentChangeAndArchivedBody(t *testing.T) {
	caseRoot, markerPath, base := archiveFixture(t)
	const body = "## Commander 交接\n\n旧交接原文。\n"
	writeFile(t, markerPath, append(append([]byte{}, base...), body...))
	const other = "\n其它写者的新内容。\n"
	archiveStepHook = func() { writeFile(t, markerPath, append(append(append([]byte{}, base...), body...), other...)) }
	t.Cleanup(func() { archiveStepHook = nil })
	result, err := ArchiveHandoff(caseRoot)
	if !errors.Is(err, ErrHandoffChanged) || !strings.Contains(err.Error(), "主档未动") || !strings.Contains(err.Error(), result.ArchiveRel) {
		t.Fatalf("主档被并发改动时应停止并说明: %v", err)
	}
	want := append(append(append([]byte{}, base...), body...), other...)
	if got, readErr := os.ReadFile(markerPath); readErr != nil || !bytes.Equal(got, want) {
		t.Fatal("并发改动被归档覆盖")
	}
	archive, err := os.ReadFile(filepath.Join(caseRoot, filepath.FromSlash(result.ArchiveRel)))
	if err != nil || !bytes.Contains(archive, []byte("旧交接原文。")) {
		t.Fatalf("旧交接原文应在归档件里: %v", err)
	}
	assertNoArchiveLeftovers(t, caseRoot)
}

// 交接正文里的代码块带「## 」开头的行时，整块都算交接正文；交接段到代码块之后的第一个二级标题为止。
func TestArchiveHandoffTreatsFencedHeadingAsBody(t *testing.T) {
	caseRoot, markerPath, base := archiveFixture(t)
	body := "\n旧交接。\n\n````md\n## Commander 交接\n```\n## 代码块里的标题\n````\n    ## 缩进示例\n\n收尾一句。\n"
	const tail = "## 项目备注\n交接之后的自定义段。\n"
	writeFile(t, markerPath, append(append([]byte{}, base...), "\n## Commander 交接\n"+body+tail...))
	result, err := ArchiveHandoff(caseRoot)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := os.ReadFile(filepath.Join(caseRoot, filepath.FromSlash(result.ArchiveRel)))
	if err != nil || !bytes.Contains(archive, []byte("## Commander 交接（归档原文）\n"+body)) {
		t.Fatalf("代码块连同其中的标题行应逐字归档:\n%s\n%v", archive, err)
	}
	if result.ArchivedChars != utf8.RuneCountInString(body) {
		t.Fatalf("字符数不符: %+v", result)
	}
	updated, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	name := strings.TrimPrefix(result.ArchiveRel, ".steamai-vnext/archive/")
	if !bytes.HasSuffix(updated, []byte("## Commander 交接\n（历史交接已逐字归档到 `archive/"+name+"`；追溯时按关键词检索，不通读。当前交接由 Commander 在本段重新写。）\n\n"+tail)) {
		t.Fatalf("交接段之后的自定义段应原样保留:\n%s", updated)
	}
}

// 交接正文里的代码块没闭合时分不清交接段到哪里结束：不动主档，也不留归档件。
func TestArchiveHandoffRefusesUnclosedFence(t *testing.T) {
	caseRoot, markerPath, base := archiveFixture(t)
	raw := append(append([]byte{}, base...), "\n## Commander 交接\n\n```text\n示例文字\n## 项目备注\n交接之后的自定义段。\n"...)
	writeFile(t, markerPath, raw)
	if _, err := ArchiveHandoff(caseRoot); !errors.Is(err, ErrHandoffFence) {
		t.Fatalf("代码块没闭合时应拒绝: %v", err)
	}
	if got, readErr := os.ReadFile(markerPath); readErr != nil || !bytes.Equal(got, raw) {
		t.Fatal("被拒绝的归档改动了主档")
	}
	if _, statErr := os.Stat(filepath.Join(caseRoot, ".steamai-vnext", "archive")); !os.IsNotExist(statErr) {
		t.Fatal("被拒绝的归档留下了归档目录")
	}
	assertNoArchiveLeftovers(t, caseRoot)
}

// 同一秒内已有同名归档件时换名，不覆盖旧归档，指针指向新名字。
func TestArchiveHandoffPicksUnusedNameWithinSameSecond(t *testing.T) {
	caseRoot, markerPath, base := archiveFixture(t)
	archiveNow = func() time.Time { return time.Date(2026, 12, 11, 8, 9, 10, 0, time.Local) }
	t.Cleanup(func() { archiveNow = time.Now })
	taken := filepath.Join(caseRoot, filepath.FromSlash(".steamai-vnext/archive/CLAUDE-交接归档-20261211-080910.md"))
	if err := os.MkdirAll(filepath.Dir(taken), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(taken, []byte("earlier-archive"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, markerPath, append(append([]byte{}, base...), "\n## Commander 交接\n\n旧交接原文。\n"...))
	result, err := ArchiveHandoff(caseRoot)
	if err != nil {
		t.Fatal(err)
	}
	const want = ".steamai-vnext/archive/CLAUDE-交接归档-20261211-080910-2.md"
	if result.ArchiveRel != want {
		t.Fatalf("同名时应换名: %q", result.ArchiveRel)
	}
	updated, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(updated, []byte("`"+strings.TrimPrefix(want, ".steamai-vnext/")+"`")) {
		t.Fatalf("指针应指向换名后的归档件:\n%s", updated)
	}
	if got, readErr := os.ReadFile(taken); readErr != nil || string(got) != "earlier-archive" {
		t.Fatalf("已有的同名归档件不该被覆盖: %v %q", readErr, got)
	}
}

func assertNoArchiveLeftovers(t *testing.T, caseRoot string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(caseRoot, ".steamai-vnext"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("归档留下了临时文件 %s", entry.Name())
		}
	}
}
