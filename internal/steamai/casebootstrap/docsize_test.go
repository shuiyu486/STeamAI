package casebootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 预算按含 BOM 的字节实量，字符数不含 BOM；提醒不回显文件正文。
func TestDocSizesCountCharsAndFlagBudget(t *testing.T) {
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
	id, err := InspectCurrent(caseRoot)
	if err != nil {
		t.Fatal(err)
	}
	sizes := DocSizes(caseRoot, id.Roster)
	if len(sizes) != 2 || !sizes[0].IsCaseDoc() || sizes[0].Rel != caseMarkerRel || sizes[0].byteBudget() != CaseDocBudgetBytes || sizes[0].Chars <= 0 ||
		sizes[1].Rel != ".steamai-vnext/members/analyst/CLAUDE.md" || sizes[1].byteBudget() != MemberDocBudgetBytes || sizes[1].IsCaseDoc() {
		t.Fatalf("实量不符: %+v", sizes)
	}
	for _, size := range sizes {
		if size.OverBudget() {
			t.Fatalf("刚建好的项目不该超预算: %+v", size)
		}
	}
	if only := DocSizes(caseRoot, nil); len(only) != 1 || !only[0].IsCaseDoc() {
		t.Fatalf("不给名单时只量主档: %+v", only)
	}
	// 登记了却没有文件的成员、不是普通文件的条目都不列入：那类问题由启动核对点名。
	if got := DocSizes(caseRoot, []RosterMember{{Name: "analyst"}, {Name: "ghost"}}); len(got) != 2 {
		t.Fatalf("读不出的条目不应列入: %+v", got)
	}
	memberPath := filepath.Join(caseRoot, filepath.FromSlash(".steamai-vnext/members/analyst/CLAUDE.md"))
	const private = "fixture-private-body"
	wantChars := MemberDocBudgetBytes/3 + len(private)
	writeFile(t, memberPath, append([]byte("\xef\xbb\xbf"), strings.Repeat("测", MemberDocBudgetBytes/3)+private...))
	over := DocSizes(caseRoot, id.Roster)[1]
	wantBytes := MemberDocBudgetBytes + len(private) + 3
	if over.Chars != wantChars || over.Bytes != wantBytes || !over.OverBudget() {
		t.Fatalf("BOM 只计入字节数: %+v", over)
	}
	note := over.Note()
	for _, want := range []string{fmt.Sprintf(".steamai-vnext/members/analyst/CLAUDE.md 有 %d 字节，超过 %d 字节预算（%d 字符）", wantBytes, MemberDocBudgetBytes, wantChars), "任务文件之外的获准文件", "没有获准写处就不留过程记录"} {
		if !strings.Contains(note, want) {
			t.Fatalf("成员文件提醒缺少 %q: %s", want, note)
		}
	}
	if self := over.SelfNote(); !strings.Contains(self, fmt.Sprintf("启动器检查：你的任务文件 ./CLAUDE.md 有 %d 字节", wantBytes)) || !strings.Contains(self, "你的单写文件") {
		t.Fatalf("成员自用提醒不符: %s", self)
	}
	if strings.Contains(note+over.SelfNote(), private) || strings.Contains(note, strings.Repeat("测", 5)) {
		t.Fatal("提醒回显了文件正文")
	}
	main := DocSize{Rel: caseMarkerRel, Bytes: CaseDocBudgetBytes + 1, Chars: 20001}.Note()
	for _, want := range []string{fmt.Sprintf(".steamai-vnext/CLAUDE.md 有 %d 字节，超过 %d 字节预算", CaseDocBudgetBytes+1, CaseDocBudgetBytes), "steamai __archive-handoff", "「用户纠偏」", "主档只留出处"} {
		if !strings.Contains(main, want) {
			t.Fatalf("主档提醒缺少 %q: %s", want, main)
		}
	}
	for _, d := range sizes {
		d.Chars, d.Bytes = 10, d.byteBudget()
		if d.OverBudget() {
			t.Fatal("等于字节预算不应提醒")
		}
		d.Bytes++
		if !d.OverBudget() || !strings.Contains(d.Note(), "字节预算") || !d.IsCaseDoc() && !strings.Contains(d.SelfNote(), "字节预算") {
			t.Fatalf("仅字节超标也应提醒：%s", d.Note())
		}
	}
	if err := os.Remove(memberPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(memberPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := DocSizes(caseRoot, id.Roster); len(got) != 1 {
		t.Fatalf("成员文件不是普通文件时不应列入: %+v", got)
	}
}
