package vnextcontract

import (
	"strings"
	"testing"
)

// 分流必须在发信前发生；少收普通进展不得以漏掉交卷、升级或失去原始证据为代价。
func TestMemberReportsRouteBeforeCommanderIntake(t *testing.T) {
	repo := repoRoot(t)
	const path = "common/policies/agent-team.md"
	_, section, ok := strings.Cut(readPrototypeFile(t, repo, path), "\n## 协作边界\n")
	if !ok {
		t.Fatal("缺少定向回报入口")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	for _, want := range []string{
		"不逐条报", "同一收件人", "不等下一轮凑批", "获准读取的输入", "不默认抄送 Commander",
		"需要 Commander 才能放行", "立即通知 Commander 和受影响的人", "结果不明不重放",
		"正式交卷仍通知 Commander", "找到确切成品和依据", "转述不是验收",
		"按实际使用的版本和部分找下游", "不依赖这项输入的部分照常", "旧回执只证明旧版本", "仍须复审",
	} {
		assertContains(t, section, want, path)
	}
}

// 保护可变断点而不是它的字数；未完交付不设上限，Reviewer 的正式记录不在覆盖范围内。
func TestCheckpointChangesDoNotBecomeRoundLogs(t *testing.T) {
	repo := repoRoot(t)
	for _, tc := range []struct {
		path string
		want []string
	}{
		{"vnext/templates/case/CLAUDE.md", []string{"没变化不写", "尚未派出的也保留", "仍被依赖的定稿", "已发起但结果未明"}},
		{"vnext/templates/member/CLAUDE.md", []string{"没变化不写", "暂停条件", "证据路径和版本", "不覆盖证据或追加式审查"}},
	} {
		text := readPrototypeFile(t, repo, tc.path)
		for _, want := range tc.want {
			assertContains(t, text, want, tc.path)
		}
	}
	const workflow = "packs/binary-re/references/binary-re/workflow-template.md"
	text := readPrototypeFile(t, repo, workflow)
	if strings.Contains(text, "每轮完成后更新") || !strings.Contains(text, "不逐轮追加") {
		t.Fatal("按需工作流不应把交接重新变成逐轮日志")
	}
}

// 只查现行指引，不把历史验收或别处合理使用的“一次”当成退化。模型判断另验。
func TestOwnerContinuationKeepsFixHandbackAndInterruptionWithCommander(t *testing.T) {
	repo := repoRoot(t)
	skill := readPrototypeFile(t, repo, ".claude/skills/steamai/SKILL.md")
	for _, guard := range []string{"按成员实际工作目录核对过的入口", "成员单写自己的任务文件"} {
		assertContains(t, skill, guard, "SKILL.md 负责人交回")
	}
	for _, tc := range []struct {
		path, start, end string
		want             []string
	}{
		{".claude/skills/steamai/SKILL.md", "### 等成员回报", "\n## ", []string{
			"不必先看到报错", "随这条提醒订阅下一轮", "同一轮", "有可核实的新进展", "退避", "已发未明的操作不重放", "只继续不受影响且已获准的工作",
		}},
		{"README.md", "**成员没回消息**", "\n\n", []string{"同一轮", "新进展"}},
		{"vnext/capabilities.md", "- 本机 peer 的一次性空闲通知", "\n- ", []string{"下一轮", "同一轮"}},
		{"vnext/acceptance.md", "9. 等关键交付时", "\n\n", []string{"同一轮", "第二次续办", "退避"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			text := readPrototypeFile(t, repo, tc.path)
			_, section, found := strings.Cut(text, tc.start)
			section, _, closed := strings.Cut(section, tc.end)
			if !found || !closed {
				t.Fatal("未找到成员续办段落边界")
			}
			for _, old := range []string{"至多提醒原 session 一次", "只提醒原成员一次", "没交差就提醒一次", "被多次打断就每次都提醒"} {
				if strings.Contains(section, old) {
					t.Errorf("仍有与逐轮续办冲突的旧指引：%s", old)
				}
			}
			for _, want := range tc.want {
				assertContains(t, section, want, tc.path)
			}
		})
	}
}
