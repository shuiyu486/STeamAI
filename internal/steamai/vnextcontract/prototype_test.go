package vnextcontract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThinCoreSourcesAreDeclarativeAndHaveNoRuntimeImplementation(t *testing.T) {
	repo := repoRoot(t)
	paths := []string{
		".claude/skills/steamai/SKILL.md",
		"vnext/README.md",
		"vnext/capabilities.md",
		"vnext/acceptance.md",
		"vnext/learning-feedback.md",
		"vnext/verified-learning.md",
		"vnext/templates/case/CLAUDE.md",
		"vnext/templates/member/CLAUDE.md",
		"vnext/templates/roles/analysis-member.md",
		"vnext/templates/roles/reviewer.md",
		"vnext/templates/research/artifact-index.md",
		"vnext/templates/research/evidence.md",
		"vnext/templates/research/finding.md",
		"vnext/templates/research/review.md",
		"vnext/templates/research/review-round.md",
		"vnext/templates/research/learning-candidate.md",
		"vnext/templates/research/learning-review.md",
		"vnext/templates/research/learning-batch-review.md",
		"vnext/templates/research/replay-spec.md",
		"vnext/templates/research/replay-result.md",
		"vnext/templates/research/evaluation-scenario.md",
		"vnext/templates/research/evaluation-rubric.md",
		"vnext/templates/research/evaluation-attestation.md",
		"vnext/templates/research/blind-decision.md",
		"vnext/templates/research/field-outcome.md",
	}
	for _, rel := range paths {
		if filepath.Ext(rel) != ".md" {
			t.Fatalf("thin-core artifact %s is executable rather than declarative", rel)
		}
		if text := readPrototypeFile(t, repo, rel); strings.TrimSpace(text) == "" {
			t.Fatalf("thin-core artifact %s is empty", rel)
		}
	}

	err := filepath.WalkDir(filepath.Join(repo, "vnext"), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".md" {
			t.Fatalf("thin-core source contains runtime or script artifact %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPrototypeSkillDefinesNativeTeamBoundary(t *testing.T) {
	skill := readPrototypeFile(t, repoRoot(t), ".claude/skills/steamai/SKILL.md")
	for _, required := range []string{
		"用户可见的独立 Claude Code 会话",
		"成员身份和当前任务",
		"不自建 supervisor、任务数据库",
		"每个问题默认一名 owner、最多一名 verifier",
		"只有 Commander 可以创建 durable member",
		"用户确认只授权该 exact tuple",
		"任何 synthetic acceptance 不得自动写回 canonical pack",
		"必须读取并合并 `.steamai-vnext/contracts/templates/roles/reviewer.md`",
		"`ALLOWED_WRITES` 只允许任务指定的 exact `../../reviews/<file>.md` 或 exact `../../evaluations/attestations/<id>.md`",
		"`needs-evidence` 返回原 owner",
		"只从有 current `accepted` review round 的 finding",
		"`.steamai-vnext/contracts/learning-feedback.md`",
		"用户确认前 canonical source pack 零写",
		"可 `git apply --check` 的 exact patch",
		"应用前按合同重验 snapshot",
		"learning 的确认不授权项目升级",
		"HEAD revision 可以保持不变",
		"## Case-pinned pack 按需路由",
		"entrypoints.router",
		"../../pack-snapshot/packs/<selected-pack>/...",
		"不得默认扫描或串读整个 pack/common",
	} {
		assertContains(t, skill, required, "vNext skill")
	}
	for _, forbidden := range []string{
		"bounded-autonomous-v1",
		"ExpectedContinuePlanSha256",
		"typed `invocation`",
		"<!-- steamai:machine-contract:start -->",
		"runtime -Command",
		"host -daily",
		".steamai/runtime",
	} {
		if strings.Contains(skill, forbidden) {
			t.Fatalf("vNext skill retained legacy control-plane phrase %q", forbidden)
		}
	}
}

func TestCaseAndMemberTemplatesKeepTeamBounded(t *testing.T) {
	repo := repoRoot(t)
	caseTemplate := readPrototypeFile(t, repo, "vnext/templates/case/CLAUDE.md")
	memberTemplate := readPrototypeFile(t, repo, "vnext/templates/member/CLAUDE.md")
	for _, required := range []string{
		"`active`：已分配当前正式任务，计入 Case 边界的正式成员上限（执行+审查）",
		"- 正式成员上限（执行+审查）：`{{TEAM_LIMIT}}`",
		"以 Case 边界声明的 `执行数+审查数` 为准",
		"两侧均为非负整数，不加前导零",
		"旧 roster 图例或成员文件里的框架默认数字不是配置",
		"用户明确的更严约束仍优先",
		"只改 Case 边界这一行，不借此改动队伍、任务或权限",
		"每个问题默认一名 owner、最多一名 verifier",
		"只有 Commander 可以创建 durable member",
		"预期替换的当前任务和新任务",
		"用户直接纠偏优先",
		"`SendMessage` 和其它跨会话输入",
		"不能冒充用户纠偏",
		"Reviewer 只读 artifact/evidence/finding/evaluation spec/run",
		"一次读取 manifest 绑定的 immutable `blind-review.json`",
		"preferred entry/output SHA",
		"只写 `reviews/` 与任务明确列出的 exact `evaluations/attestations/<id>.md`",
		"`needs-evidence` 返回原 owner",
		"Source revision",
		"Pack tree",
		"Common tree",
		"Snapshot digest",
		"case-pinned 目录",
		"不读取 mutable source pack",
	} {
		assertContains(t, caseTemplate, required, "case template")
	}
	// 上限行必须紧跟 Snapshot digest 行，供 Fresh 渲染与旧项目升级插入共用同一位置契约。
	if !strings.Contains(strings.ReplaceAll(caseTemplate, "\r\n", "\n"), "- Snapshot digest：`{{SNAPSHOT_DIGEST}}`\n- 正式成员上限（执行+审查）：`{{TEAM_LIMIT}}`") {
		t.Fatal("case 模板的正式成员上限行必须紧跟 Snapshot digest 行")
	}
	for _, required := range []string{
		"你的身份属于本成员目录，不属于某个 session",
		"本节是当前正式任务",
		"expected current task 的全部七项与 new current task 的全部七项",
		"返回 `HOLD_STALE_TASK`，零覆盖",
		"角色特有例外",
		"由父目录 `.steamai-vnext/CLAUDE.md` 唯一拥有",
		"领域输入必须列出 Commander 按需选择的",
		"只读取任务列出的 case-pinned paths",
	} {
		assertContains(t, memberTemplate, required, "member template")
	}
	for _, duplicated := range []string{
		"每个问题默认一名 owner、最多一名 verifier",
		"只有 Commander 可以创建 durable member",
		"用户直接纠偏后",
	} {
		if strings.Contains(memberTemplate, duplicated) {
			t.Fatalf("member template duplicates case-owned team rule %q", duplicated)
		}
	}
}

func TestResearchCapabilityKeepsNativeMembersAndScopedMethods(t *testing.T) {
	repo := repoRoot(t)
	skill := readPrototypeFile(t, repo, ".claude/skills/steamai/SKILL.md")
	for _, required := range []string{
		"最多一个不同的辅助 pack", "单值 `auxPack`", "完整 `common/**` 只复制一次",
		"../../pack-snapshot/packs/<aux-pack>/...", "不默认串读两包",
		"辅助只提供方法", "candidate 与 batch 始终只写主包",
		"## 关键研究分岔点", "owner 自主选择具体工具和最小区分性检查",
		"在观察结果前", "机械小任务不强制列多个假设",
		"不新增任务字段、假设库、记忆库或交接文件", "最终回答对应用户原始问题",
	} {
		assertContains(t, skill, required, "research capability skill")
	}
	role := readPrototypeFile(t, repo, "vnext/templates/roles/analysis-member.md")
	for _, required := range []string{"最小区分性检查", "反证出现后实际停止", "探索过程仍留在原生 session", "用户纠偏优先"} {
		assertContains(t, role, required, "analysis role")
	}
	member := readPrototypeFile(t, repo, "vnext/templates/member/CLAUDE.md")
	assertContains(t, member, "../../pack-snapshot/packs/<aux-pack>/...", "auxiliary member inputs")
	assertContains(t, member, "优先恢复原 Claude Code 会话", "native member memory")

	binary := readPrototypeFile(t, repo, "packs/binary-re/references/binary-re/singleton-handler-review.md")
	for _, required := range []string{
		"输入身份", "坐标和环境", "final VSP payload write", "later overwrite", "部分覆盖",
		"pointer/source alias", "同一来源的不同导出不是独立证据", "最小区分检查",
		"缺观察不等于无 payload", "keep unknown", "不要求调用未交付脚本", "不新增 handoff 文件",
	} {
		assertContains(t, binary, required, "binary method")
	}
	web := readPrototypeFile(t, repo, "packs/web-security/tooling/recipes/request-replay.md")
	for _, required := range []string{
		"单一假设", "先写预期和反证", "delivery-uncertain", "禁止自动重试", "混杂因素",
		"合法对照", "预设身份差异可用于权限对照", "非预期身份漂移",
		"仅声明数据格式，不是 executor", "readonly evaluator 仍只读静态材料",
	} {
		assertContains(t, web, required, "web method")
	}
	for _, method := range []string{binary, web} {
		for _, required := range []string{"合成抽象案例", "**正向**", "**反例**", "**unknown**"} {
			assertContains(t, method, required, "synthetic method examples")
		}
		if len(method) > 16*1024 {
			t.Fatal("specialist method exceeds the existing reference budget")
		}
	}
	for _, rel := range []string{
		"packs/binary-re/references/binary-re/singleton-handler-review.md",
		"packs/binary-re/tooling/recipes/focused-handler-review.md",
		"packs/binary-re/tooling/recipes/value-flow-mining.md",
	} {
		text := readPrototypeFile(t, repo, rel)
		for _, forbidden := range []string{"task-handoff.md", "auto_mine_handler_semantics.py", "build_routine_ir.py", "mine_routine_superinstructions.py"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s still requires a parallel handoff or undelivered script %q", rel, forbidden)
			}
		}
	}
	acceptance := readPrototypeFile(t, repo, "vnext/acceptance.md")
	for _, required := range []string{"对应 exact skill/templates/pack bytes", "隔离各组 session/auto memory", "默认 Go tests", "不证明实际 HTTP"} {
		assertContains(t, acceptance, required, "research capability acceptance")
	}
}

func TestAutonomousCollaborationKeepsMethodsFlexibleAndBoundariesExact(t *testing.T) {
	repo := repoRoot(t)
	for _, surface := range []struct {
		path     string
		required []string
	}{
		{".claude/skills/steamai/SKILL.md", []string{
			"通过现有七项任务字段", "当前任务内的方法调整不是正式改派",
			"不要求逐项执行或重复读入未变全文", "不重复索要同一确认",
			"不允许自动重试或绕过方法中的停止条件", "没有独立复核需要就不安排 verifier",
			"不审批每次普通探索", "用户原问题及交付范围",
		}},
		{"vnext/templates/case/CLAUDE.md", []string{
			"任务说明预期结果而非固定研究步骤", "pack/recipe 不要求逐项照做",
			"明确前置条件、资源、数据完整性和停止条件仍须遵守",
			"新增动作或边界变化仍须按既有要求确认", "Fresh/learning exact confirmation",
			"不默认安排 verifier",
		}},
		{"vnext/templates/roles/analysis-member.md", []string{
			"任务要求实际取证且动作已获准时", "不只交付操作建议",
			"不新增字段、假设库或交接文件", "具体缺项和有界请求",
			"协作与确认沿用父级 case 规则", "具体动作确认、Claude Code 权限和 case 授权边界",
		}},
		{"vnext/templates/roles/reviewer.md", []string{
			"自主选择只读复核路径", "用户原问题与交付范围",
			"局部 claim 可以 `accepted`，但不代表整个 case 完成",
			"不审批普通探索步骤", "不执行 heavy action、不运行 evaluation arms",
		}},
		{"vnext/acceptance.md", []string{
			"真实仓库 tracked working-tree 模板", "原 current 的身份与 bytes 不变",
			"不证明模型行为", "不是成员日常必填清单",
			"不自动授予 V2/V3/V4 或 learning Apply 资格",
		}},
	} {
		t.Run(surface.path, func(t *testing.T) {
			text := readPrototypeFile(t, repo, surface.path)
			for _, required := range surface.required {
				assertContains(t, text, required, surface.path)
			}
		})
	}
}

func TestResearchTemplatesPreserveEvidenceAndLearningBoundary(t *testing.T) {
	repo := repoRoot(t)
	artifact := readPrototypeFile(t, repo, "vnext/templates/research/artifact-index.md")
	finding := readPrototypeFile(t, repo, "vnext/templates/research/finding.md")
	review := readPrototypeFile(t, repo, "vnext/templates/research/review.md")
	learning := readPrototypeFile(t, repo, "vnext/templates/research/learning-candidate.md")
	for _, required := range []string{"相对路径", "SHA-256", "Bytes", "授权范围"} {
		assertContains(t, artifact, required, "artifact template")
	}
	evidence := readPrototypeFile(t, repo, "vnext/templates/research/evidence.md")
	for _, required := range []string{"Artifact alias", "Artifact path", "Artifact SHA-256", "Artifact bytes", "Authorized use", "artifact bytes 漂移都会使本 evidence stale"} {
		assertContains(t, evidence, required, "evidence template")
	}
	for _, required := range []string{"Owner", "Verifier", "Evidence", "尚未证明"} {
		assertContains(t, finding, required, "finding template")
	}
	role := readPrototypeFile(t, repo, "vnext/templates/roles/reviewer.md")
	for _, required := range []string{"{{DECISION}}", "{{REVIEW_ROUND}}", "{{FINDING_SHA256}}", "{{REVIEWED_EVIDENCE_REFS_WITH_SHA256}}", "只在文件末尾追加完整 round", "artifact tuple", "Reviewer 不直接修改原 finding"} {
		assertContains(t, review, required, "review template")
	}
	round := readPrototypeFile(t, repo, "vnext/templates/research/review-round.md")
	for _, required := range []string{"{{REVIEW_ROUND}}", "{{PREVIOUS_REVIEW_ROUND_OR_NONE}}", "{{FINDING_SHA256}}", "不能作为 current `accepted`"} {
		assertContains(t, round, required, "review round template")
	}
	for _, required := range []string{"{{KIND}}", "Claim kind", "Required maturity", "mechanical", "analysis-method", "behavioral"} {
		assertContains(t, learning, required, "learning template")
	}
	for _, required := range []string{"只读 artifact、evidence、finding", "exact `reviews/<file>.md` 或 exact `evaluations/attestations/<id>.md`", "不执行 heavy action", "artifact alias/path/SHA-256/bytes/authorized-use tuple", "一次读取 manifest 绑定的 immutable `blind-review.json`", "preferred entry/output SHA"} {
		assertContains(t, role, required, "Reviewer role")
	}
	for _, required := range []string{"Source finding SHA-256", "Source accepted review", "Pack tree", "Common tree", "Snapshot digest", "Eligibility 检查", "`learningTargets`", "`denyPatterns`", "candidate 创建后保持 immutable"} {
		assertContains(t, learning, required, "learning template")
	}
	learningReview := readPrototypeFile(t, repo, "vnext/templates/research/learning-review.md")
	for _, required := range []string{"Checkpoint A — Eligibility", "Candidate SHA-256", "Evidence/generalization", "Dedup/conflict", "candidate review 不绑定或授权任何 patch"} {
		assertContains(t, learningReview, required, "learning review template")
	}
	batchReview := readPrototypeFile(t, repo, "vnext/templates/research/learning-batch-review.md")
	for _, required := range []string{"## Candidates", "Claim kind", "Required maturity", "Eligibility review SHA-256", "## Targets", "Preimage SHA-256", "Postimage SHA-256", "Patch SHA-256", "Calibration attestation", "Promotion attestation", "Run bundle identity", "Run bundle reveal SHA-256", "manifest-bound immutable `blind-review.json`", "preferred entry/output SHA", "同目录的 `reveal.json`", "Evaluated patch SHA-256", "`git apply --check` result", "Decision"} {
		assertContains(t, batchReview, required, "learning batch review template")
	}
	verified := readPrototypeFile(t, repo, "vnext/verified-learning.md")
	for _, required := range []string{"V0 Reviewed", "V1 Mechanically verified", "V2 Replay-backed", "V3 Comparative", "V4 Field-observed", "no-go", "明确 opt-in", "--safe-mode", "suite manifest", "salted pack commitments", "sibling `reveal.json`", "suspended process", "PROCESS_SUSPEND_RESUME", "失败结果也是证据", "先发布失败 bundle，再返回 typed nonzero outcome", "no-go`/`inconclusive` 仍发布 immutable structural closure", "token 标准答案匹配只证明 control smoke", "`assistant.message.model`", "离线 bundle 校验复用在线解析器"} {
		assertContains(t, verified, required, "verified learning contract")
	}
	rubric := readPrototypeFile(t, repo, "vnext/templates/research/evaluation-rubric.md")
	for _, required := range []string{"Covered control classes", "全部五种 control class", "只写在对应 scenario 与 SuiteSpec"} {
		assertContains(t, rubric, required, "evaluation rubric template")
	}
	scenario := readPrototypeFile(t, repo, "vnext/templates/research/evaluation-scenario.md")
	for _, required := range []string{"Replay class", "Synthetic fixture", "Credentials", "Tool network", "Real targets", "Claude API call", "Calibration slot ID", "Expected control class", "Initial pairs", "Maximum pairs", "retry-to-success"} {
		assertContains(t, scenario, required, "evaluation scenario template")
	}
	attestation := readPrototypeFile(t, repo, "vnext/templates/research/evaluation-attestation.md")
	for _, required := range []string{"Blind decision", "Blind decision SHA-256", "Run bundle reveal", "Run bundle reveal SHA-256", "独立 `reveal.json` 的 path/SHA", "suite manifest", "所有预注册 expected slots", "均必须为 literal `none`"} {
		assertContains(t, attestation, required, "evaluation attestation template")
	}
	blindDecision := readPrototypeFile(t, repo, "vnext/templates/research/blind-decision.md")
	for _, required := range []string{"Review packet", "Review packet SHA-256", "Preferred entry", "Preferred output SHA-256", "单一 immutable `blind-review.json`", "短 `entry-0`/`entry-1`", "不包含 baseline/candidate role", "读取 `reveal.json` 前"} {
		assertContains(t, blindDecision, required, "blind decision template")
	}
	for _, rel := range []string{"replay-spec.md", "replay-result.md", "evaluation-scenario.md", "evaluation-rubric.md", "evaluation-attestation.md", "blind-decision.md", "field-outcome.md"} {
		if text := readPrototypeFile(t, repo, "vnext/templates/research/"+rel); strings.Contains(text, "`pass`") && !strings.Contains(text, "不得预填") {
			t.Fatalf("verified-learning template %s may prefill a positive decision", rel)
		}
	}
	for _, forbidden := range []string{"- Candidate：`learnings/candidates/L-*.md`", "- Target：`packs/<selected-pack>/**/*.md`"} {
		if strings.Contains(batchReview, forbidden) {
			t.Fatalf("learning batch review template 包含会被 parser 当成真实记录的示例 %q", forbidden)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func readPrototypeFile(t *testing.T, repo, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func assertContains(t *testing.T, text, required, label string) {
	t.Helper()
	if !strings.Contains(text, required) {
		t.Fatalf("%s missing required text %q", label, required)
	}
}
