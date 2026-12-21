package casebootstrap

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// 老成员仍用自己的任务文件，更新后要从共享章程和项目 skill 接续，不能靠覆写该文件。
func TestRepositoryHandoffUpgradeReachesExistingMemberWithoutRewritingTask(t *testing.T) {
	t.Run("pristine", func(t *testing.T) { checkSharedUpgrade(t, false) })
	t.Run("customized", func(t *testing.T) { checkSharedUpgrade(t, true) })
}

func checkSharedUpgrade(t *testing.T, customized bool) {
	t.Helper()
	f := buildRealRepoFreshFixture(t, "general-delivery", "../../pack-snapshot/packs/general-delivery/manifest.yml")
	root := newCaseRoot(t)
	read := func(base, rel string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	// 只在临时来源模拟缺少接班与并行开发规则的旧版本，仍由 production Fresh 发布。
	const skill = ".claude/skills/steamai/SKILL.md"
	const template = "vnext/templates/case/CLAUDE.md"
	const member = ".steamai-vnext/members/analyst/CLAUDE.md"
	const memberTemplate = "vnext/templates/member/CLAUDE.md"
	const policy = "common/policies/agent-team.md"
	current := map[string][]byte{}
	for path, phrases := range map[string][]string{
		skill:          {"不拿旧签认放行新件", "未派的独立模块连同自测"},
		template:       {"换版不沿用旧验收", "原件修复优先原负责人", "共用入口，不等于共用一个开发者"},
		memberTemplate: {"同条件不重试已证伪的做法"},
		policy:         {"不为交接增开审查", "模块自测不等于集成通过"},
	} {
		data := read(f.source, path)
		current[path] = data
		for _, phrase := range phrases {
			if !bytes.Contains(data, []byte(phrase)) {
				t.Fatalf("无法在 %s 构造旧版差异：%s", path, phrase)
			}
			data = bytes.ReplaceAll(data, []byte(phrase), []byte("旧版占位"))
		}
		writeFile(t, filepath.Join(f.source, filepath.FromSlash(path)), data)
	}
	f.applyFresh(t, root)
	for path, data := range current {
		writeFile(t, filepath.Join(f.source, filepath.FromSlash(path)), data)
	}
	task := append(read(root, member), []byte("\n原工票 31 已送，未确认。用户纠偏：不补发。\n")...)
	writeFile(t, filepath.Join(root, filepath.FromSlash(member)), task)
	marker := bytes.Replace(read(root, caseMarkerRel), []byte("### 易错事实\n"), []byte("### 易错事实\n- 总额取末列，见样表第三行。\n"), 1)
	marker = append(marker, []byte("\n沿用原件第三版，等待复核。\n")...)
	if customized {
		marker = []byte(markerLF(string(marker)))
		for _, heading := range []string{"## Commander\n", "## 协作章程\n"} {
			marker = bytes.Replace(marker, []byte(heading), []byte(heading+"本项目只允许改动样张。\n"), 1)
		}
	}
	writeFile(t, filepath.Join(root, filepath.FromSlash(caseMarkerRel)), marker)
	plan, err := PreviewUpgrade(f.git, f.source, root, "relay")
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyUpgrade(f.git, f.source, root, "relay", plan.Confirmation); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(root, member), task) || !bytes.Equal(read(root, skill), current[skill]) ||
		!bytes.Equal(read(root, ".steamai-vnext/pack-snapshot/"+policy), current[policy]) {
		t.Fatal("更新丢失了成员原断点，或没有分发预期的共享接班入口")
	}
	before, after := string(marker), string(read(root, caseMarkerRel))
	if strings.Count(after, "- 总额取末列，见样表第三行。") != 1 {
		t.Fatal("升级未原样保留 Commander 维护的项目速查")
	}
	if customized {
		// 快照身份会变；自定义 Commander 起的所有项目内容都应逐字保留。
		_, body, found := strings.Cut(before, "\n## Commander\n")
		if !found || strings.Count(body, "本项目只允许改动样张。") != 2 || !strings.HasSuffix(after, "\n## Commander\n"+body) {
			t.Fatal("没有成功构造或保留两段定制规则及原交接")
		}
		return
	}
	_, handoff, found := strings.Cut(before, "## Commander 交接")
	if !found || !strings.HasSuffix(after, "## Commander 交接"+handoff) || !strings.Contains(after, "换版不沿用旧验收") ||
		!strings.Contains(after, "原件修复优先原负责人") || !strings.Contains(after, "共用入口，不等于共用一个开发者") {
		t.Fatal("更新未保留原交接或未分发新版接班和分工规则")
	}
}

func TestRepositoryRoleContractsMaterializeThroughFresh(t *testing.T) {
	fixture := buildRealRepoFreshFixture(t, "binary-re",
		"../../pack-snapshot/packs/binary-re/manifest.yml ../../pack-snapshot/packs/binary-re/references/binary-re/README.md ../../pack-snapshot/packs/binary-re/references/binary-re/general-analysis.md")
	facts := &fixture.facts
	// 业务文件和成员相对的快照入口可以出现在同一单，七项要原样送到成员目录。
	facts.Members[0].Inputs += " 项目根 src/menu.go"
	facts.Members[0].AllowedReads = facts.Members[0].Inputs
	facts.Members[0].AllowedWrites = "项目根 src/import.go、项目根 tests/import_test.go"
	facts.Members[0].Deliverables = facts.Members[0].AllowedWrites
	facts.Members = append(facts.Members, MemberFacts{
		Name: "reviewer", Kind: "reviewer", Role: "independent reviewer", Responsibility: "review fixture claims",
		TaskGoal: "check fixture evidence against the supplied goal", Inputs: "../../evidence/E-fixture.md ../../findings/F-fixture.md",
		AllowedReads: "../../evidence/E-fixture.md ../../findings/F-fixture.md", AllowedWrites: "../../reviews/R-fixture.md",
		Deliverables: "independent fixture review", StopOrEscalate: "missing fixture evidence", ExitConditions: "review delivered",
	})
	applyFresh := fixture.applyFresh

	oldRoot := newCaseRoot(t)
	preview, identity := applyFresh(t, oldRoot)
	for target, texts := range map[string][]string{
		".claude/skills/steamai/SKILL.md":                                  {"当前任务内的方法调整不是正式改派", "notify_when_idle", "交接段和内部记录也受这个限制", "当轮分别派工，不等整批收齐", "steamai __open-member --new-session --trust-workspace <member-name>", "steamai __open-member --continue <member-name>", "不带模式开关的普通重开（包括带 `--trust-workspace` 的）同样是恢复", "steamai __handoff-ready", "steamai __handoff-member --ready <回执> <成员>", "不由用户代关代开", "关旧成功不等于接手", "新做功能前先找现成实现", "steamai __archive-handoff", "常驻进程", "`status` 是 `waiting`", "成员目录仍被占用"},
		".steamai-vnext/CLAUDE.md":                                         {"任务说明预期结果而非固定研究步骤", "项目根的 exact cwd", "解除阻塞不是项目完成", "只准写指定文件时，交接也不例外", "尚未派出的也保留", "旧成员文件里较宽的默认值不再适用", "不逐时段往后追加", "## 用户纠偏", "回报分三类"},
		".steamai-vnext/pack-snapshot/common/policies/agent-team.md":       {"不改正在送审的版本", "没有独立交付就不拆", "自己开子 agent 代做整单不算派给正式成员", "不因失败自动新开或改派", "## 复用优先", "直接用或薄适配", "适配不划算才自己写", "不要求每轮联网", "不自动下载或运行陌生插件", "回报分三类", "只输出在自己终端不算回报", "派单写明这份产出给谁用"},
		".steamai-vnext/pack-snapshot/common/policies/verification.md":     {"最早能证实的差异", "接收者实际拿到的版本"},
		".steamai-vnext/pack-snapshot/common/policies/write-boundaries.md": {"只准写列出的文件", "不另写记录", "先写同目录的临时文件"},
		".steamai-vnext/contracts/learning-feedback.md":                    {"独立的脱敏变体", "不算真实后续 case 的 V4"},
		".steamai-vnext/members/analyst/CLAUDE.md":                         {"不只交付操作建议", "不另写内部记录", "项目根的命令不自动成为成员目录可用的命令", "「复用优先」", "用任务样例验证", "不抄共享背景", "## 断点", "## 用户纠偏", "只输出在本终端不算回报", "不靠 `cd` 换目录"},
		".steamai-vnext/members/reviewer/CLAUDE.md":                        {"自主选择只读复核路径"},
	} {
		data := writeForTarget(t, preview, target).Data
		for _, text := range texts {
			if !bytes.Contains(data, []byte(text)) {
				t.Fatalf("real repository contract is missing from %s: %s", target, text)
			}
		}
	}
	// 模板与 policy 写的预算，就是启动器量数、报超预算用的那两个数。
	budget := ".steamai-vnext/pack-snapshot/common/policies/context-budget.md"
	for path, limit := range map[string]int{caseMarkerRel: CaseDocBudgetBytes, ".steamai-vnext/members/analyst/CLAUDE.md": MemberDocBudgetBytes} {
		for _, target := range []string{path, budget} {
			if !bytes.Contains(writeForTarget(t, preview, target).Data, []byte(strconv.Itoa(limit)+" 字节")) {
				t.Errorf("%s 中的字节预算与启动器不同", target)
			}
		}
	}
	// 速查必须在可替换的静态段和可归档的交接之外；脚本随快照分发，不激活。
	guide := string(writeForTarget(t, preview, caseMarkerRel).Data)
	_, local, found := strings.Cut(guide, "\n## 项目速查\n")
	local, _, beforeHandoff := strings.Cut(local, "\n## Commander 交接\n")
	if !found || !beforeHandoff || !strings.Contains(local, "### 任务路由") || !strings.Contains(local, "### 易错事实") || !strings.Contains(local, "### 已证伪") {
		t.Fatal("项目速查缺少可保留的共享入口")
	}
	writeForTarget(t, preview, ".steamai-vnext/pack-snapshot/common/tooling/member_fact_check.py")
	for _, write := range preview.Writes {
		if write.TargetPath == "CLAUDE.md" || strings.Contains(write.TargetPath, "/.claude/settings") || strings.HasPrefix(write.TargetPath, ".claude/settings") {
			t.Fatalf("未请求安装 hook，不应触碰 %s", write.TargetPath)
		}
	}
	// 压缩后可能只留 skill 的开头；关键分工入口不能藏在后面的首次分发细节里。
	skill := string(writeForTarget(t, preview, ".claude/skills/steamai/SKILL.md").Data)
	opening, sections, found := strings.Cut(skill, "\n## ")
	if !found || !strings.Contains(opening, "先派给正式成员") || !strings.Contains(opening, "每批最多 3 个且不嵌套") {
		t.Fatal("Fresh skill 开头缺少正式派工与短任务边界")
	}
	// 不调用 skill 时，原生列表只展示 description；正文里提到并不能覆盖这个入口。
	_, desc, _ := strings.Cut(opening, "\ndescription: ")
	desc, _, _ = strings.Cut(desc, "\n")
	for _, want := range []string{"Commander", "先看用户停令和授权", "归因、派修前核对事实和反证", "并行交付独立模块", "先找现成实现", "跨阶段复用项目成果和执行成员", "只交接时"} {
		if !strings.Contains(desc, want) {
			t.Errorf("原生 skill 简介缺少日常派工入口：%s", want)
		}
	}
	// 用户自定义的 Commander 段不会被升级覆盖，续聊也不重发 /steamai。
	// 从两条实际阅读入口检查派工与等待边界，不用 README 中的同义句替代。
	daily, ok := strings.CutPrefix(sections, "已有项目怎么推进\n")
	if !ok {
		t.Fatal("Fresh skill 首节不是已有项目的日常分工入口")
	}
	daily, _, _ = strings.Cut(daily, "\n## ")
	marker := string(writeForTarget(t, preview, ".steamai-vnext/CLAUDE.md").Data)
	_, charter, ok := strings.Cut(marker, "\n## 协作章程\n")
	if !ok {
		t.Fatal("项目说明缺少可升级的协作章程")
	}
	charter, _, _ = strings.Cut(charter, "\n## ")
	// 从真实角色的阅读位置验证入口；允许旧项目定制章程，skill 首节不能只回指章程。
	checkRoute := func(text, base, target, heading string) {
		t.Helper()
		rel, err := filepath.Rel(filepath.FromSlash(base), filepath.FromSlash(target))
		if err != nil {
			t.Fatal(err)
		}
		link := "`" + filepath.ToSlash(rel) + "` 的「" + heading + "」"
		if !strings.Contains(text, link) || !bytes.Contains(writeForTarget(t, preview, target).Data, []byte("\n## "+heading+"\n")) {
			t.Errorf("Fresh 入口未从 %s 指向已分发的章节 %s", base, link)
		}
	}
	const policyPath = ".steamai-vnext/pack-snapshot/common/policies/agent-team.md"
	const skillPath = ".claude/skills/steamai/SKILL.md"
	checkRoute(daily, ".", policyPath, "协作边界")
	checkRoute(charter, ".steamai-vnext", policyPath, "协作边界")
	// 章程与 policy 都明确标注从项目根读 skill，成员文件则按成员 cwd 解析。
	checkRoute(charter, ".", skillPath, "现有项目：接班与换班")
	checkRoute(string(writeForTarget(t, preview, policyPath).Data), ".", skillPath, "现有项目：接班与换班")
	first, _, _ := strings.Cut(strings.TrimSpace(charter), "\n- **列出文件")
	if strings.Contains(daily, "用户暂停、改方向时不开新单") {
		t.Error("Fresh skill 仍把局部暂停当成全案停派")
	}
	for _, route := range []struct{ name, entry, section string }{{"skill 首节", daily, daily}, {"协作章程", first, charter}} {
		for _, want := range []string{
			"尚未派出", "当轮分别派", "冻结输入", "独占资源", "暂停范围和恢复条件", "只核对，不派工或催办", "立即停", "全队停工", "副本草稿", "子 agent", "闲席正常", "怎么验", "普通问答", "不算批准实施",
			"刚齐输入", "指定顺序", "有写权的正式成员", "只让交接或保存", "全队停笔、本轮什么都不写，就立即停，交接和私记也不写",
		} {
			if !strings.Contains(route.entry, want) {
				t.Errorf("%s 开头缺少派工或等待的判据：%s", route.name, want)
			}
		}
		for _, want := range []string{
			"发单、送达或 `ready` 都不是开工", "给用户的回复", "收件人及用途获准披露的内容", "用户已有权限",
			"项目速查", "成员称", "不据此派修", "知会最多三行", "旧｜新｜不变", "点头前连草稿也不派",
			"普通进度已有依据就直接答", "回复本身就是交付", "列出文件不等于要求读取", "没有缺口就不读", "足够就停",
			"明确要求查原件、比对多个来源或实际交件时", "自己这里没见到不等于对方没收到",
			"做什么时用 → 哪份、哪版、哪一段", "唯一入口", "输入和允许读取", "获准披露的必要内容",
			"不按旧头衔占座", "用户限定的专责", "未回信不算交清", "接单不等于开工", "成员回 `ready` 后再改 `active`",
			"可读不等于已读", "该动作在该目标上被拒", "发件结果未明也不重发", "其他独立且仍获准的交付照常",
			"列安排不算投单", "任务获准的收件处", "不另加交前审批", "未核不说无人回报",
			"共用入口，不等于共用一个开发者", "同一文件同时只给一名写者", "拆已发单", "预约",
		} {
			if !strings.Contains(route.section, want) {
				t.Errorf("%s 未分发状态、收件或行动边界：%s", route.name, want)
			}
		}
	}
	// 在 Fresh 实际分发的共享章程和等待入口分别检查，不能靠在 README 放同一句话通过。
	for _, route := range []struct{ path, heading, want string }{
		{".steamai-vnext/CLAUDE.md", "## Case 边界", "- 正式成员上限（执行+审查）：`4+1`"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "不取旧 roster 或成员文件里的默认数字"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "在等 Commander 开工"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "`.claude/skills/steamai/SKILL.md` 的「等成员回报」"},
		// 未定制章程通过 -c → Y 可得到新入口；具体动作只在它指向的项目 skill 检查。
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "意外中断优先续原会话"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "只换该成员"},
		{skillPath, "## 已有项目怎么推进", "先发给有写权的正式成员，再追阻塞"},
		// 旧项目的两段主档都可能定制过，不能只在主档里讲如何分开实现与接线。
		{skillPath, "## 首次建立 case", "区分模块与共用入口"},
		{skillPath, "## 已有项目怎么推进", "未派的独立模块连同自测"},
		{skillPath, "## 已有项目怎么推进", "相关预约已撤、该部分已停且无在途写入"},
		{skillPath, "## 首次建立 case", "源码和测试路径都逐个标明「项目根」"},
		{skillPath, "## 已有项目怎么推进", "`项目根 src/import.go`、`项目根 tests/import_test.go`"},
		{skillPath, "## 已有项目怎么推进", "优先找有权、能查且有空的其他执行成员"},
		{policyPath, "## 协作边界", "业务文件起点有歧义先问清"},
		{policyPath, "## 协作边界", "只获准研究就交定案和依据"},
		{policyPath, "## 协作边界", "模块自测不等于集成通过"},
		{policyPath, "## 协作边界", "一次一个全量构建或全套测试"},
		{policyPath, "## 复用优先", "纯搬移与行为变更分开验"},
		{skillPath, "## 已有项目怎么推进", "不看它，具体哪一句答不出、哪个字段填不了，或哪项核验做不完"},
		{skillPath, "## 状态回答", "不为例行汇报重新取证"},
		{skillPath, "## 首次建立 case", "`role`、`responsibility` 写可跨阶段的专长"},
		{skillPath, "## 已有项目怎么推进", "只给这份，再来一个没见过的输入，哪一步还得猜"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "不能只给几个旧答案"},
		{policyPath, "## 协作边界", "没有获准写处，不另建台账"},
		{policyPath, "## 协作边界", "不自动沿用旧写权"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "不等排障回信"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "能自己判断的事实不问用户"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "交班或接班按本页「Commander」"},
		{".steamai-vnext/CLAUDE.md", "## Commander", "只替换已过时的事实"},
		// 只验新班的实际阅读入口带上判据；同一现象下怎么派工另用合成情境验。
		{skillPath, "## 已有项目怎么推进", "当轮就在原断点留一句决定和理由"},
		{skillPath, "## 已有项目怎么推进", "压缩后记不清是否已派，核原单或成品"},
		{caseMarkerRel, "## Commander", "缺件不写成只等排期"},
		{caseMarkerRel, "## Commander", "只准改某段，同文件其它段也不动"},
		{skillPath, "## 现有项目：接班与换班", "不等查齐各线才落笔"},
		{skillPath, "## 现有项目：接班与换班", "同条件复现不是新发现"},
		// 旧成员单不会被升级覆盖，换班和压缩后各有一个共享入口。
		{skillPath, "## 现有项目：接班与换班", "不拿旧签认放行新件"},
		{caseMarkerRel, "## 协作章程", "同条件不重试已证伪的做法，换版不沿用旧验收"},
		{policyPath, "## 协作边界", "不为交接增开审查"},
		{skillPath, "## 现有项目：接班与换班", "保存成功不是交代完整"},
		{skillPath, "## 现有项目：接班与换班", "不从单项工单推回全案"},
		{skillPath, "## 现有项目：接班与换班", "没有合法入口就说明缺口，不关旧"},
		{skillPath, "## 现有项目：接班与换班", "旧成员与 Commander 同窗、且独占自己的标签"},
		{skillPath, "## 现有项目：接班与换班", "已退出、没有接班者也没有开窗在途"},
		{".claude/skills/steamai/SKILL.md", "## 现有项目：接班与换班", "否则可能接回旧聊天"},
		// 复用优先钉在升级白名单内的协作章程段与 skill：老项目经 -c → Y 也能拿到。
		{".claude/skills/steamai/SKILL.md", "## 已有项目怎么推进", "新做功能前先找现成实现"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "新做功能前先找现成实现"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "`pack-snapshot/common/policies/agent-team.md` 的「复用优先」"},
		{".claude/skills/steamai/SKILL.md", "### 等成员回报", "不只看刚回信的人"},
		{".claude/skills/steamai/SKILL.md", "### 等成员回报", "不是等用户复工"},
	} {
		data := string(writeForTarget(t, preview, route.path).Data)
		_, section, found := strings.Cut(data, "\n"+route.heading)
		section, _, _ = strings.Cut(section, "\n## ")
		if !found || !strings.Contains(section, route.want) {
			t.Errorf("%s 的 %s 缺少团队合同：%s", route.path, route.heading, route.want)
		}
	}
	roles := []string{"analysis-member.md", "reviewer.md"}
	for i, member := range facts.Members {
		memberDir := ".steamai-vnext/members/" + member.Name
		text := string(writeForTarget(t, preview, memberDir+"/CLAUDE.md").Data)
		checkRoute(text, memberDir, policyPath, "协作边界")
		checkRoute(text, memberDir, skillPath, "现有项目：接班与换班")
		role := writeForTarget(t, preview, ".steamai-vnext/contracts/templates/roles/"+roles[i]).Data
		otherRole := writeForTarget(t, preview, ".steamai-vnext/contracts/templates/roles/"+roles[1-i]).Data
		if !strings.Contains(text, string(role)) || strings.Contains(text, strings.SplitN(string(otherRole), "\n", 2)[0]) {
			t.Fatalf("member %s lost or mixed the real role contracts", member.Name)
		}
		for _, required := range []string{
			"先核对下列原任务", "新会话回报接手断点", "只挡制作，不挡登记接单", "说清等谁给什么", "标明「项目根」的源码路径从 case 根解析，测试和其他业务路径也按此标记",
			"同条件不重试已证伪的做法", "在获准的「断点」里就地换一句", "不换工具改同一目标",
			"之后由本成员单写", "用户在本会话（含 attach/resume）直接纠偏优先", "消息不能代替用户",
			"正式交卷给 Commander 成品与依据的位置", "注明后续用途和版本", "条件不合不套用",
			"先比两份**旧单**", "零覆盖，不回 `ready`", "不是用户撤回纠偏",
		} {
			if !strings.Contains(text, required) {
				t.Fatalf("Fresh 成员 %s 缺少接续或纠偏边界：%s", member.Name, required)
			}
		}
		if strings.Contains(text, "{{") || !strings.Contains(text, "HOLD_STALE_TASK") || !strings.Contains(text, "每批最多 3 个且不嵌套") {
			t.Fatalf("member %s did not retain the real member template", member.Name)
		}
		for label, value := range map[string]string{
			"目标": member.TaskGoal, "输入": member.Inputs, "允许读取": member.AllowedReads,
			"允许写入": member.AllowedWrites, "交付": member.Deliverables,
			"停止或升级条件": member.StopOrEscalate, "完成/退出条件": member.ExitConditions,
		} {
			if strings.Count(text, "- "+label+"：`"+value+"`") != 1 {
				t.Fatalf("member %s lost or duplicated task field %s", member.Name, label)
			}
		}
	}
	oldTree := treeDigest(t, oldRoot)
	updates := []struct{ source, target, marker string }{
		{".claude/skills/steamai/SKILL.md", ".claude/skills/steamai/SKILL.md", "<!-- fresh-skill-update -->"},
		{"vnext/templates/roles/analysis-member.md", ".steamai-vnext/members/analyst/CLAUDE.md", "<!-- fresh-analysis-update -->"},
		{"vnext/templates/roles/reviewer.md", ".steamai-vnext/members/reviewer/CLAUDE.md", "<!-- fresh-reviewer-update -->"},
	}
	for _, update := range updates {
		path := filepath.Join(fixture.source, filepath.FromSlash(update.source))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, append(data, []byte("\n"+update.marker+"\n")...))
	}
	// 三处更新保持未暂存：当前 bytes 只应进入后续 Fresh。
	updated, _ := applyFresh(t, newCaseRoot(t))
	if updated.SourceDigest == preview.SourceDigest || updated.Identity == preview.Identity || updated.Revision != preview.Revision || updated.SnapshotDigest != preview.SnapshotDigest {
		t.Fatal("unstaged contract updates did not change only the source/preview identity")
	}
	for _, update := range updates {
		if !bytes.Contains(writeForTarget(t, updated, update.target).Data, []byte(update.marker)) {
			t.Fatalf("new Fresh missed working-tree update: %s", update.source)
		}
	}
	for i, role := range roles {
		text := writeForTarget(t, updated, ".steamai-vnext/contracts/templates/roles/"+role).Data
		otherMember := writeForTarget(t, updated, updates[2-i].target).Data
		if !bytes.Contains(text, []byte(updates[i+1].marker)) || bytes.Contains(otherMember, []byte(updates[i+1].marker)) {
			t.Fatalf("updated role %s was lost or mixed into the other member", role)
		}
	}
	after, err := InspectCurrent(oldRoot)
	if err != nil || !reflect.DeepEqual(identity, after) || !sameTree(oldTree, treeDigest(t, oldRoot)) {
		t.Fatalf("source update or later Fresh changed the old current case: %v", err)
	}
}
