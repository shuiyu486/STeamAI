package vnextcontract

import (
	"strings"
	"testing"
)

// 防止分发时再次漏掉原负责人的入口或把局部阻塞交给用户调度；不代表真实团队表现。
func TestOwnerContinuationKeepsFixHandbackAndInterruptionWithCommander(t *testing.T) {
	skill := readPrototypeFile(t, repoRoot(t), ".claude/skills/steamai/SKILL.md")
	for _, guard := range []string{
		"按成员实际工作目录核对过的入口", "成员单写自己的任务文件",
		"成品已满足退出条件就接着集成", "只继续不受影响且已获准的工作", "已发未明的操作不重放",
		// 成员标签里的 API 报错 Commander 看不到：空闲且未交差就提醒，不以报错证据为前提；
		// 有进展就继续提醒，只有毫无进展才停，不按固定次数放弃长任务。
		"最后一条消息既不是交付也不是阻碍说明", "不需要先拿到报错证据", "不重开、不换人、不接管",
		"又空闲，就再提醒，不设固定次数", "毫无进展又空闲",
	} {
		assertContains(t, skill, guard, "SKILL.md 负责人修复与续办")
	}
	if strings.Contains(skill, "明确依据") {
		t.Fatal("SKILL.md 仍要求先拿到报错证据才提醒空闲成员")
	}
}
