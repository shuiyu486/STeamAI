package steamai

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/shuiyu486/STeamAI/internal/steamai/casebootstrap"
)

// Commander 显式发起：旧交接逐字进归档件，主档交接段只留指针；新交接仍由 Commander 自己写。
func (a *app) archiveHandoff() error {
	if inMemberHandoffSession() {
		return errors.New("交接归档由 Commander 在项目根发起，不由正式成员代办")
	}
	root, err := a.projectRoot()
	if err != nil {
		return err
	}
	state, _, _, err := inspectLaunch(root)
	if err != nil {
		return err
	}
	if state != caseCurrent {
		return errors.New("当前目录不是已建的 STeamAI 项目，未归档")
	}
	result, err := casebootstrap.ArchiveHandoff(root)
	if errors.Is(err, casebootstrap.ErrHandoffEmpty) {
		_, err = fmt.Fprintln(a.stdout, "交接段里没有可归档的正文，未改动任何文件。主档仍超预算时，把其它段里的项目细则移到获准的项目文档，主档只留出处。")
		return err
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(a.stdout, "已归档：%s（挪走 %d 字符，逐字未改）。主档 .steamai-vnext/CLAUDE.md：%d → %d 字符。\n"+
		"交接段现在只有一行归档指针。请用 Edit 在「## Commander 交接」下写回当前交接：授权与暂停、主线断点（含最终验收与各线下一步）、现场值及出处、在途单与未明结果；"+
		"仍生效的用户纠偏放「用户纠偏」段，不把旧内容抄回来。\n",
		result.ArchiveRel, result.ArchivedChars, result.BeforeChars, result.AfterChars)
	return err
}

// handoffDocReport 是回执之后的实量：只有相对路径、数字、摘要和固定文字，随回执原样转交。
func handoffDocReport(dir string) string {
	// dir 是 .steamai-vnext/members/<成员名>，项目根在往上第三层。
	caseRoot := filepath.Dir(filepath.Dir(filepath.Dir(dir)))
	sizes := casebootstrap.DocSizes(caseRoot, []casebootstrap.RosterMember{{Name: filepath.Base(dir)}})
	var main, mine string
	for _, size := range sizes {
		if size.IsCaseDoc() {
			main = fmt.Sprintf("主档 %s：%d 字符 / %d 字节", size.Rel, size.Chars, size.Bytes)
			continue
		}
		// 字节数和摘要与字符数出自同一次读取：转交后谁改过任务文件，对照这一行就知道。
		mine = fmt.Sprintf("成员文件 %s：%d 字符 / %d 字节 / SHA-256 %s", size.Rel, size.Chars, size.Bytes, size.Sum)
	}
	if main == "" {
		main = "主档读不出"
	}
	if mine == "" {
		mine = "成员文件读不出"
	}
	lines := []string{"上一行是一次性回执。下面是工具量出的实量，随回执原样转交；转交后不要再改任务文件。", main, mine}
	for _, size := range sizes {
		if size.OverBudget() {
			lines = append(lines, "提醒："+size.Note())
		}
	}
	return strings.Join(lines, "\n") + "\n"
}
