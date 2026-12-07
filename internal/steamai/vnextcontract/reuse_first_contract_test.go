package vnextcontract

import (
	"strings"
	"testing"
)

func TestReuseFirstStaysJudgmentNotChecklist(t *testing.T) {
	repo := repoRoot(t)
	const path = "common/policies/agent-team.md"
	_, policy, ok := strings.Cut(readPrototypeFile(t, repo, path), "\n## 复用优先\n")
	if !ok {
		t.Fatal("缺少复用优先的选型入口")
	}
	policy, _, _ = strings.Cut(policy, "\n## ")
	for _, want := range []string{
		"不先指定重写", "原生能力", "工具或插件", "成熟库或开源方案", "不让两人重复调研",
		"直接用或薄适配", "用任务中的例子验结果", "适配不划算才自己写",
		"不要求每轮联网", "不自动下载或运行陌生插件",
	} {
		assertContains(t, policy, want, path)
	}
}
