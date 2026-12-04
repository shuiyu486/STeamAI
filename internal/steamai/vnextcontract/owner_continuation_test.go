package vnextcontract

import (
	"strings"
	"testing"
)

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
