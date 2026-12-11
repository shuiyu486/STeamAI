package casebootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 启动用的核对只在认不出项目时拒绝；名单、成员目录和项目说明的问题逐条报出，并标明是否挡成员。
func TestInspectLaunchReportsTeamIssuesWithoutFailing(t *testing.T) {
	git, source := canonicalFixture(t)
	caseRoot := newCaseRoot(t)
	facts := fixtureFacts()
	preview, err := BuildPreview(git, source, caseRoot, facts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(git, source, caseRoot, facts, ConfirmationPrefix+preview.Identity); err != nil {
		t.Fatal(err)
	}
	markerPath := filepath.Join(caseRoot, filepath.FromSlash(caseMarkerRel))
	marker, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	notes := func() []LaunchNote {
		t.Helper()
		id, notes, err := InspectLaunch(caseRoot)
		if err != nil {
			t.Fatalf("项目应能打开: %v", err)
		}
		if id.Pack != facts.Pack {
			t.Fatalf("认错了主包: %+v", id)
		}
		return notes
	}
	one := func(want ...string) LaunchNote {
		t.Helper()
		got := notes()
		if len(got) != 1 {
			t.Fatalf("应只有一条说明: %+v", got)
		}
		for _, want := range want {
			if !strings.Contains(got[0].Text, want) {
				t.Fatalf("说明里没有 %q: %+v", want, got[0])
			}
		}
		return got[0]
	}
	if got := notes(); len(got) != 0 {
		t.Fatalf("刚建好的项目不该有问题: %+v", got)
	}

	// 交接段里的其它表格不是名单。
	writeFile(t, markerPath, append(marker, "\n## Commander 交接\n\n| 事项 | 状态 |\n|---|---|\n| 甲 | 待办 |\n"...))
	if got := notes(); len(got) != 0 {
		t.Fatalf("把交接里的表格当成了名单: %+v", got)
	}

	// 名单和成员目录对不上：一次列全，只提示，不挡名单内的成员；完全核对仍然不通过。
	members := filepath.Join(caseRoot, ".steamai-vnext", "members")
	if err := os.Rename(filepath.Join(members, "analyst"), filepath.Join(members, "aside")); err != nil {
		t.Fatal(err)
	}
	if note := one("2 处对不上", "members/aside 没有登记在「当前团队」表", "analyst 没有目录 members/analyst"); note.BlocksMembers {
		t.Fatalf("目录对不上不该挡名单内的成员: %+v", note)
	}
	if err := ValidateCurrent(caseRoot); err == nil {
		t.Fatal("完全核对不应放过名单与目录不一致")
	}
	if err := os.Rename(filepath.Join(members, "aside"), filepath.Join(members, "analyst")); err != nil {
		t.Fatal(err)
	}

	// 超过上限、名单行写错、上限行写错：人数或名单不可靠，挡成员但不挡 Commander。
	writeFile(t, markerPath, []byte(strings.Replace(string(marker), limitLine+"4+1`", limitLine+"0+0`", 1)))
	if note := one("1+0 超过本项目上限 0+0"); !note.BlocksMembers {
		t.Fatalf("超额应挡成员: %+v", note)
	}
	row := "| analyst | execution | active | `.steamai-vnext/members/analyst/CLAUDE.md` |"
	if !strings.Contains(string(marker), row) {
		t.Fatal("夹具里没有 analyst 的 active 行")
	}
	broken := strings.Replace(string(marker), row,
		"| analyst | execution | Active | `.steamai-vnext/members/analyst/CLAUDE.md` |\n| bad name | execution | active | `.steamai-vnext/members/bad name/CLAUDE.md` |\n| short row |", 1)
	writeFile(t, markerPath, []byte(broken))
	if note := one("3 行不符合格式", "analyst）Durable state 应为 active", "bad name）成员名", "应为 4 列"); !note.BlocksMembers {
		t.Fatalf("名单行写错应挡成员: %+v", note)
	}
	writeFile(t, markerPath, []byte(strings.Replace(string(marker), limitLine+"4+1`", limitLine+"bad`", 1)))
	if note := one("正式成员上限格式无效"); !note.BlocksMembers {
		t.Fatalf("上限行写错应挡成员: %+v", note)
	}

	// Case 边界缺了授权范围：照常打开，但补齐前不派工、不开成员。
	writeFile(t, markerPath, []byte(strings.Replace(string(marker), "- 授权范围：`"+facts.Authorization+"`", "- 授权范围：``", 1)))
	if note := one("Case 边界缺少「授权范围」"); !note.BlocksMembers {
		t.Fatalf("缺授权范围应挡成员: %+v", note)
	}

	// 认不出项目时仍然拒绝，并且不回显文件内容。
	writeFile(t, markerPath, marker)
	snapshotPath := filepath.Join(caseRoot, filepath.FromSlash(snapshotRel))
	writeFile(t, snapshotPath, []byte("fixture-private-content\n"))
	if _, _, err := InspectLaunch(caseRoot); err == nil || !strings.Contains(CurrentIssue(err), snapshotRel) || strings.Contains(CurrentIssue(err), "fixture-private-content") {
		t.Fatalf("认不出的 snapshot 应拒绝打开且不回显内容: %v", err)
	}
	writeFile(t, snapshotPath, []byte{})
	if _, _, err := InspectLaunch(caseRoot); err == nil {
		t.Fatal("空的 snapshot 应拒绝打开")
	}
}

// 合同文件被改动后仍然能打开；项目说明里有合规的上限行时人数照常核对，没有才是旧项目的 3+1。
func TestLaunchStillChecksCapacityWhenContractsDrift(t *testing.T) {
	git, source := canonicalFixture(t)
	caseRoot := newCaseRoot(t)
	facts := fixtureFacts()
	preview, err := BuildPreview(git, source, caseRoot, facts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(git, source, caseRoot, facts, ConfirmationPrefix+preview.Identity); err != nil {
		t.Fatal(err)
	}
	markerPath := filepath.Join(caseRoot, filepath.FromSlash(caseMarkerRel))
	marker, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	templatePath := filepath.Join(caseRoot, filepath.FromSlash(caseTemplateRel))
	if err := os.Remove(templatePath); err != nil {
		t.Fatal(err)
	}
	id, notes, err := InspectLaunch(caseRoot)
	if err != nil || len(notes) != 1 || !strings.Contains(notes[0].Text, caseTemplateRel) || id.TeamLimit != "4+1" {
		t.Fatalf("项目模板缺失时的说明不对: %+v %v", notes, err)
	}
	// 模板读不到时，项目说明里合规的上限行仍然作数，不会误报成旧项目的 3+1。
	writeFile(t, markerPath, []byte(strings.Replace(string(marker), limitLine+"4+1`", limitLine+"0+0`", 1)))
	id, notes, err = InspectLaunch(caseRoot)
	if err != nil || len(notes) != 2 || id.TeamLimit != "0+0" || !notes[1].BlocksMembers {
		t.Fatalf("模板缺失时没有按项目说明核对人数: %+v %v", notes, err)
	}
}
