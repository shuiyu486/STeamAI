package casebootstrap

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRepositoryRoleContractsMaterializeThroughFresh(t *testing.T) {
	fixture := buildRealRepoFreshFixture(t, "binary-re",
		"../../pack-snapshot/packs/binary-re/manifest.yml ../../pack-snapshot/packs/binary-re/references/binary-re/README.md ../../pack-snapshot/packs/binary-re/references/binary-re/general-analysis.md")
	facts := &fixture.facts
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
		".claude/skills/steamai/SKILL.md":                                  {"当前任务内的方法调整不是正式改派", "notify_when_idle", "交接段和内部记录也受这个限制", "当轮分别派工，不等整批收齐", "steamai __open-member --continue --tier high|standard <member-name>", "在原目录新开同一成员（不带 `--continue`）"},
		".steamai-vnext/CLAUDE.md":                                         {"任务说明预期结果而非固定研究步骤", "项目根的 exact cwd", "解除阻塞不是项目完成", "交接段、索引和验收记录都不例外", "不等于全队都要等", "每项未完交付的负责人和下一步", "旧成员文件里较宽的默认值不再适用", "__open-member --continue"},
		".steamai-vnext/pack-snapshot/common/policies/agent-team.md":       {"不改正在送审的版本", "没有独立交付就不拆", "自己开子 agent 代做整单不算派给正式成员", "首次启动或明确换干净对话都不带它"},
		".steamai-vnext/pack-snapshot/common/policies/verification.md":     {"最早能证实的差异", "接收者实际拿到的版本"},
		".steamai-vnext/pack-snapshot/common/policies/write-boundaries.md": {"只准写列出的文件", "不另写记录"},
		".steamai-vnext/contracts/learning-feedback.md":                    {"独立的脱敏变体", "不算真实后续 case 的 V4"},
		".steamai-vnext/members/analyst/CLAUDE.md":                         {"不只交付操作建议", "不另写内部记录", "项目根的命令不自动成为成员目录可用的命令"},
		".steamai-vnext/members/reviewer/CLAUDE.md":                        {"自主选择只读复核路径"},
	} {
		data := writeForTarget(t, preview, target).Data
		for _, text := range texts {
			if !bytes.Contains(data, []byte(text)) {
				t.Fatalf("real repository contract is missing from %s: %s", target, text)
			}
		}
	}
	// 压缩后可能只留 skill 的开头；关键分工入口不能藏在后面的首次分发细节里。
	skill := string(writeForTarget(t, preview, ".claude/skills/steamai/SKILL.md").Data)
	opening, _, found := strings.Cut(skill, "\n## ")
	if !found || !strings.Contains(opening, "先派给正式成员") || !strings.Contains(opening, "每批最多 3 个且不嵌套") {
		t.Fatal("Fresh skill 开头缺少正式派工与短任务边界")
	}
	// 用户自定义的 Commander 段在升级时保留；续聊也不一定重载 skill。
	// 在 Fresh 实际分发的共享章程和等待入口分别检查，不能靠在 README 放同一句话通过。
	for _, route := range []struct{ path, heading, want string }{
		{".steamai-vnext/CLAUDE.md", "## Case 边界", "- 正式成员上限（执行+审查）：`4+1`"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "旧 roster 图例或成员文件里的框架默认数字不是配置"},
		{".steamai-vnext/CLAUDE.md", "## 协作章程", "在等 Commander 开工"},
		{".claude/skills/steamai/SKILL.md", "### 等成员回报", "不只看刚回信的人"},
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
		text := string(writeForTarget(t, preview, ".steamai-vnext/members/"+member.Name+"/CLAUDE.md").Data)
		role := writeForTarget(t, preview, ".steamai-vnext/contracts/templates/roles/"+roles[i]).Data
		otherRole := writeForTarget(t, preview, ".steamai-vnext/contracts/templates/roles/"+roles[1-i]).Data
		if !strings.Contains(text, string(role)) || strings.Contains(text, strings.SplitN(string(otherRole), "\n", 2)[0]) {
			t.Fatalf("member %s lost or mixed the real role contracts", member.Name)
		}
		for _, required := range []string{"接手的新会话先读本文件的原任务", "在回信中说明等谁做什么"} {
			if !strings.Contains(text, required) {
				t.Fatalf("Fresh 成员 %s 缺少任务接续指引：%s", member.Name, required)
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
