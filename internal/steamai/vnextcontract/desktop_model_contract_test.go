package vnextcontract

import (
	"regexp"
	"strings"
	"testing"
)

// 文本合同与 native argv 单测互补，不声称已通过前台或真实模型验收。
func TestProjectModelContractAndDesktopRouting(t *testing.T) {
	repo := repoRoot(t)
	const header = "| 成员名 | 启动模型 | 启动强度 | 推荐模型 / 强度 | 简要原因 |"
	const inherit = "默认继承发起席位的模型和推理强度"
	for _, rel := range []string{"vnext/templates/case/CLAUDE.md", "vnext/templates/member/CLAUDE.md"} {
		if strings.Contains(readPrototypeFile(t, repo, rel), "| 启动模型 | 启动强度 |") {
			t.Errorf("%s embeds project selections in an always-loaded role file", rel)
		}
	}
	for rel, required := range map[string][]string{
		"common/policies/agent-team.md": {
			".steamai-vnext/models.md", "只补新行", "Commander 只改推荐和理由", "只有用户明确指定才改已选值",
			inherit, "每批最多 3 个且不嵌套", "不修改全局模型配置",
			"不是计费硬上限", "已有会话不强切", "Agent(model=...)",
		},
		"common/policies/subagents.md": {
			inherit, "派发时不指定 `model`，也不单设强度", "不逐个入项目模型表", "用户明确要求不同模型",
			"每批最多 3 个且不嵌套", "Agent(model=...)", "专用 agent 可自带固定模型或强度",
			"fork 型子 agent 继承父会话模型", "不为此修改原生 Claude 环境",
		},
		"common/policies/context-budget.md": {"不在主会话重复执行", "不读取子 agent 完整 transcript"},
		// 日常全文加载的说明只给导航和继承规则，不嵌入项目的模型表。
		"vnext/templates/case/CLAUDE.md":   {"`models.md`", inherit, "每批最多 3 个且不嵌套", "由负责人核验"},
		"vnext/templates/member/CLAUDE.md": {"默认继承本席位的模型和推理强度", "不逐个设置", "每批最多 3 个且不嵌套"},
		".claude/skills/steamai/SKILL.md": {
			".steamai-vnext/models.md", "可选顶层 `models` 数组", "`{name,model,effort,recommendation,reason}`",
			"`Commander` 和 `members` 每个 exact `name` 各一次", "启动值优先填用户已指定值", "Fresh exact preview 一次确认",
			"`haiku|sonnet|opus`", "`default|low|medium|high|xhigh|max`", "Fresh facts 可省略 `models`", "为 Commander 和每名初始成员列出 `sonnet/default`",
			"只改指定的成员和字段", "Commander 只改推荐和理由", "steamai models --init", "框架更新不覆表",
			"steamai __open-member --new-session --trust-workspace <member-name>", "steamai __open-member --continue <member-name>",
			"steamai __handoff-member --ready <回执> <成员>", "claude --model sonnet \"/steamai\" --add-dir <CANONICAL_SOURCE>",
			"WezTerm", "common/tooling/windows-desktop-mcp.md", inherit, "fork 型子 agent 继承父会话模型", "每批最多 3 个且不嵌套",
		},
		"vnext/capabilities.md": {
			header, "只有启动模型、启动强度参与请求", "`default` 不传 `--effort`", "CLI、模型和环境/网关", "不是不可变 snapshot，也不进入 learning",
			"缺表时不启动，提示在项目根运行 `steamai models --init`", "为 Commander 和每名登记成员建立 `sonnet/default`", "已有表不覆盖",
			"不读取、写入或删除旧机器模型文件", "拒绝 `--tier`", "`__open-member` 也拒绝 `--model`", "不写回项目表",
			"__member-session", "CLAUDE_CONFIG_DIR", "不接受任意 exe/env 载荷", "--scope user", "--add-dir", "--append-system-prompt",
			"不从 WezTerm server 环境或磁盘重新取值", "不重映射", "不是计费硬上限", inherit, "Agent(model=...)",
		},
		"common/policies/tool-adapters.md": {"../tooling/windows-desktop-mcp.md", "多个会话不得同时操作同一桌面"},
		"common/policies/README.md":        {"../tooling/windows-desktop-mcp.md"},
		"common/tooling/windows-desktop-mcp.md": {
			"windows-mcp==0.8.9", "ANONYMIZED_TELEMETRY=false", "--offline",
			"Screenshot,Snapshot,Click,Type,Scroll,Move,Shortcut,Wait", "ControlStatus", "9",
			"--scope user", "不假定 `--add-dir`", "不暴露 `PowerShell`",
			"UAC", "前台", "用户明确同意时间窗", "不能用协议通过替代它",
			"e90e5b02b3e545991f203ce93cefb436a326861657968591653fa254105dc85d",
		},
		"vnext/acceptance.md": {
			"WezTerm live", "Desktop MCP", "参数机械验证不代替", "框架更新不覆表",
			"缺表时不启动", "成员入口拒绝 `--tier`", "`__open-member` 也拒绝 `--model`",
		},
		"README.md": {
			header, "终端、模型和桌面操作", "需要新版 `steamai.exe`", "已有会话不强切", "不是计费硬上限",
			"手改表", "Commander 只改推荐和理由", "缺表时不启动", "steamai models --init", "不覆盖已有表", "不是迁移", "框架更新预览后按需选 `Y`", inherit,
		},
		"CLAUDE.md": {
			".steamai-vnext/models.md", "只有用户明确指定才改已选值", "不进 snapshot 或 learning", "计费硬上限", inherit,
			"claude --model sonnet \"/steamai\" --add-dir <CANONICAL_SOURCE>",
		},
	} {
		text := readPrototypeFile(t, repo, rel)
		for _, phrase := range required {
			assertContains(t, text, phrase, rel)
		}
	}
}

// 已停用的调用只作为历史验收记录保留，不能教成现行命令。
func TestTierNamesNeverBecomeClaudeModelArguments(t *testing.T) {
	repo := repoRoot(t)
	oldMemberCommand := regexp.MustCompile("__(open|handoff)-member\\b[^`\n]*--(tier|model)\\b")
	oldGlobalWrite := regexp.MustCompile(`steamai models[ \t]+--(high|standard)\b`)
	for _, rel := range []string{
		"README.md",
		"CLAUDE.md",
		".claude/skills/steamai/SKILL.md",
		"common/policies/agent-team.md",
		"common/policies/subagents.md",
		"common/policies/context-budget.md",
		"vnext/capabilities.md",
		"vnext/acceptance.md",
		"vnext/templates/case/CLAUDE.md",
		"vnext/templates/member/CLAUDE.md",
	} {
		text := readPrototypeFile(t, repo, rel)
		for line := range strings.SplitSeq(text, "\n") {
			// 只排除明确标出的历史记录，不跳过现行验收步骤。
			if rel == "vnext/acceptance.md" && strings.HasPrefix(line, "旧两档版的历史记录（不是现行用法）") {
				continue
			}
			for _, obsolete := range []*regexp.Regexp{oldMemberCommand, oldGlobalWrite} {
				if command := obsolete.FindString(line); command != "" {
					t.Errorf("current role doc %s teaches a retired command: %s", rel, command)
				}
			}
		}
		for _, forbidden := range []string{
			"--model high", "--model standard",
			"--model opus|sonnet", "--model <opus或sonnet>",
			"--tier opus", "--tier sonnet", "--tier opus|sonnet",
		} {
			if strings.Contains(text, forbidden) {
				t.Errorf("current role doc %s confuses tier and Claude model alias via %q", rel, forbidden)
			}
		}
	}
}
