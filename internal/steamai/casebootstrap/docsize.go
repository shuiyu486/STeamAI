package casebootstrap

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"
)

// Claude Code 在每个相关会话启动时全文加载说明文件：主档属于 Commander 和全体成员，任务文件属于该成员。
// 预算按实际字节数判断，字符数仅供参考。超预算只报数：拦住启动只会拦住能瘦身的人，
// 框架更新、learning 和评测的完全核对也不因此不通过。
const (
	CaseDocBudgetBytes   = 60000
	MemberDocBudgetBytes = 24000
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// DocSize 是一份说明文件的实量：Rel 是项目根相对路径，Chars 不含 BOM；Bytes 与 Sum 是同一次读到的字节数和 SHA-256。
type DocSize struct {
	Rel          string
	Chars, Bytes int
	Sum          string
}

func (d DocSize) IsCaseDoc() bool { return d.Rel == caseMarkerRel }

func (d DocSize) byteBudget() int {
	if d.IsCaseDoc() {
		return CaseDocBudgetBytes
	}
	return MemberDocBudgetBytes
}

func (d DocSize) OverBudget() bool { return d.Bytes > d.byteBudget() }

func (d DocSize) overage() string {
	return fmt.Sprintf("有 %d 字节，超过 %d 字节预算（%d 字符）", d.Bytes, d.byteBudget(), d.Chars)
}

func memberDocRel(name string) string { return ".steamai-vnext/members/" + name + "/CLAUDE.md" }

// DocSizes 量出主档和各成员任务文件的字节数和字符数，主档在首位。读不出或不是普通文件的条目不列入：
// 那类问题由启动核对另行点名。
func DocSizes(caseRoot string, members []RosterMember) []DocSize {
	caseRoot, err := filepath.Abs(caseRoot)
	if err != nil {
		return nil
	}
	rels := []string{caseMarkerRel}
	for _, member := range members {
		rels = append(rels, memberDocRel(member.Name))
	}
	var sizes []DocSize
	for _, rel := range rels {
		data, err := readPlainDoc(caseRoot, filepath.Join(caseRoot, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		sizes = append(sizes, DocSize{
			Rel: rel, Chars: utf8.RuneCount(bytes.TrimPrefix(data, utf8BOM)),
			Bytes: len(data), Sum: hashBytes(data),
		})
	}
	return sizes
}

func readPlainDoc(root, path string) ([]byte, error) {
	if err := requirePlainPath(root, path, false); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// Note 是给 Commander 看的提醒：只有相对路径、数字和固定文字，不带文件正文。
func (d DocSize) Note() string {
	if d.IsCaseDoc() {
		return d.Rel + " " + d.overage() + "。获准时保住速查和「用户纠偏」，从项目根运行 steamai __archive-handoff 归档旧交接，再写回当前断点；" +
			"交接段不大时，把其它段里的项目细则移到获准的项目文档，主档只留出处。"
	}
	return d.Rel + " " + d.overage() + "。请在允许联络时转告该成员（这是它的单写文件）：" + memberSlimHint
}

const memberSlimHint = "获准维护时，任务文件只留当前任务、用户纠偏和断点，不抄共享背景；过程记录和读数移到本成员目录下任务文件之外的获准文件，没有获准写处就不留过程记录。"

// SelfNote 是成员会话启动时写给该成员本人的同一提醒。
func (d DocSize) SelfNote() string {
	return "启动器检查：你的任务文件 ./CLAUDE.md " + d.overage() + "。这是你的单写文件。" + memberSlimHint
}
