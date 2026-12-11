package casebootstrap

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"
)

// Claude Code 在每个相关会话启动时全文加载说明文件：主档属于 Commander 和全体成员，任务文件属于该成员。
// 预算按字符计（不含 BOM），给常见模型的提醒线留出余量。超预算只报数：拦住启动只会拦住能瘦身的人，
// 框架更新、learning 和评测的完全核对也不因此不通过。
const (
	CaseDocBudgetChars   = 24000
	MemberDocBudgetChars = 10000
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// DocSize 是一份说明文件的实量：Rel 是项目根相对路径，Chars 不含 BOM；Bytes 与 Sum 是同一次读到的字节数和 SHA-256。
type DocSize struct {
	Rel           string
	Chars, Budget int
	Bytes         int
	Sum           string
}

func (d DocSize) IsCaseDoc() bool     { return d.Rel == caseMarkerRel }
func (d DocSize) OverBudget() bool    { return d.Chars > d.Budget }
func memberDocRel(name string) string { return ".steamai-vnext/members/" + name + "/CLAUDE.md" }

// DocSizes 量出主档和各成员任务文件的字符数，主档在首位。读不出或不是普通文件的条目不列入：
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
		budget := CaseDocBudgetChars
		if rel != caseMarkerRel {
			budget = MemberDocBudgetChars
		}
		data, err := readPlainDoc(caseRoot, filepath.Join(caseRoot, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		sizes = append(sizes, DocSize{
			Rel: rel, Chars: utf8.RuneCount(bytes.TrimPrefix(data, utf8BOM)), Budget: budget,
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
		return fmt.Sprintf("%s 有 %d 字符，超过 %d 字符预算。每个成员会话启动都会全文加载它，过大就频繁压缩、丢掉对话里的纠偏："+
			"仍生效的用户纠偏收进主档的「用户纠偏」段（没有就在「## Commander 交接」前新建），再从项目根运行 steamai __archive-handoff 归档旧交接；"+
			"交接段不大时，把其它段里的项目细则移到获准的项目文档，主档只留出处", d.Rel, d.Chars, d.Budget)
	}
	return fmt.Sprintf("%s 有 %d 字符，超过 %d 字符预算。成员会话每次启动都全文加载它："+
		"请转告该成员（这是它的单写文件）把过程记录和读数移到自己目录下任务文件之外的获准文件，没有获准写处就不留过程记录；"+
		"任务文件只留当前任务、用户纠偏和断点，没有这两段的旧格式文件就新建", d.Rel, d.Chars, d.Budget)
}

// SelfNote 是成员会话启动时写给该成员本人的同一提醒。
func (d DocSize) SelfNote() string {
	return fmt.Sprintf("启动器检查：你的任务文件 ./CLAUDE.md 有 %d 字符，超过 %d 字符预算。本会话每次启动都全文加载它，过大会频繁压缩、丢掉对话里的纠偏："+
		"先把过程记录和读数移到本目录下任务文件之外的获准文件，没有获准写处就不留过程记录；任务文件只留当前任务、用户纠偏和断点，再继续任务。它是你的单写文件", d.Chars, d.Budget)
}
