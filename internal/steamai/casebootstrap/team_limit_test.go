package casebootstrap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func teamFacts(execution, reviewer int) Facts {
	facts := fixtureFacts()
	member := facts.Members[0]
	facts.Members = nil
	for i := range execution + reviewer {
		m := member
		m.Name = fmt.Sprintf("member-%d", i+1)
		m.AllowedWrites = "../../evidence/" + m.Name + ".md"
		if i >= execution {
			m.Kind = "reviewer"
			m.AllowedWrites = "../../reviews/" + m.Name + ".md"
		}
		facts.Members = append(facts.Members, m)
	}
	return facts
}

func decodeTeamFacts(t *testing.T, facts Facts, fields string) (Facts, error) {
	t.Helper()
	data, err := json.Marshal(facts)
	if err != nil {
		t.Fatal(err)
	}
	return DecodeFacts(strings.NewReader(strings.TrimSuffix(string(data), "}") + fields + "}"))
}

func TestFreshTeamLimit(t *testing.T) {
	for _, tc := range []struct {
		name                string
		execution, reviewer int
		fields              string
		ok                  bool
	}{
		{"default", 4, 1, "", true}, {"fifth execution", 5, 0, "", false}, {"second reviewer", 0, 2, "", false},
		{"expanded", 5, 2, `,"teamLimit":"5+2"`, true}, {"expanded full", 6, 0, `,"teamLimit":"5+2"`, false},
		{"no reviewers", 1, 1, `,"teamLimit":"2+0"`, false}, {"no members", 0, 0, `,"teamLimit":"0+0"`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeTeamFacts(t, teamFacts(tc.execution, tc.reviewer), tc.fields)
			if (err == nil) != tc.ok {
				t.Fatalf("DecodeFacts: %v", err)
			}
		})
	}
	for _, value := range []string{`""`, `null`, `5`, `"-1+1"`, `"4"`, `"04+1"`, `"4+-1"`, `"4+1+0"`, `"4+ 1"`, `"4+99999999999999999999"`, `"4+1","TEAMLIMIT":"5+2"`} {
		if _, err := decodeTeamFacts(t, teamFacts(0, 0), `,"teamLimit":`+value); err == nil {
			t.Errorf("接受了无效容量 %s", value)
		}
	}
}

func TestUpgradeAdoptsCapacityOnlyOnConfirmation(t *testing.T) {
	git, source := canonicalFixture(t)
	path := filepath.Join(source, "vnext", "templates", "case", "CLAUDE.md")
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := strings.Replace(markerLF(string(current)), limitLine+"{{TEAM_LIMIT}}`\n", "", 1)
	writeFile(t, path, []byte(old))
	root := newCaseRoot(t)
	freshForUpgrade(t, git, source, root, teamFacts(3, 1))
	if _, err := BuildPreview(git, source, newCaseRoot(t), teamFacts(4, 0)); err == nil {
		t.Fatal("旧模板允许第四名执行成员")
	}
	writeFile(t, path, current)
	marker := filepath.Join(root, filepath.FromSlash(caseMarkerRel))
	live, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	const note = "\r\n## 合成项目备注\r\n仅保留已交付的文件。\r\n## Commander 交接\r\n核对上次断点。\r\n"
	writeFile(t, marker, append(live, note...))
	before := upgradeTree(t, root)
	preview, err := PreviewUpgrade(git, source, root, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	transition := "3+1 → 4+1"
	if !strings.Contains(preview.Summary, transition) || !strings.Contains(preview.Details, transition) {
		t.Fatal("升级前未说明额度变化")
	}
	if err := ApplyUpgrade(git, source, root, "fixture", "not-confirmed"); err == nil {
		t.Fatal("未确认也升级了")
	}
	id, err := InspectCurrent(root)
	if err != nil || id.TeamLimit != "3+1" || !sameTree(before, upgradeTree(t, root)) {
		t.Fatalf("未升级时容量或文件发生变化: %v", err)
	}
	if err := ApplyUpgrade(git, source, root, "fixture", preview.Confirmation); err != nil {
		t.Fatal(err)
	}
	id, err = InspectCurrent(root)
	if err != nil || id.TeamLimit != "4+1" || len(id.Roster) != 4 {
		t.Fatalf("确认升级后的上限/roster 错误: %v", err)
	}
	data, err := os.ReadFile(marker)
	if err != nil || !strings.HasSuffix(string(data), note) {
		t.Fatalf("升级未保留项目备注与交接: %v", err)
	}
	// 后续升级必须保留用户对这个项目的收紧或扩容，不从新模板重置。
	writeFile(t, marker, []byte(strings.Replace(string(data), limitLine+"4+1`", limitLine+"6+2`", 1)))
	writeFile(t, filepath.Join(source, "common", "policy.md"), []byte("next synthetic policy\n"))
	preview, err = PreviewUpgrade(git, source, root, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyUpgrade(git, source, root, "fixture", preview.Confirmation); err != nil {
		t.Fatal(err)
	}
	id, err = InspectCurrent(root)
	if err != nil || id.TeamLimit != "6+2" || len(id.Roster) != 4 {
		t.Fatalf("后续升级重置了自定额度或 roster: %v", err)
	}
}

func TestLegacyCapacityLineIsNotSilentlyOverwritten(t *testing.T) {
	old, newer := upgradeTemplates()
	const anchor = "- Snapshot digest：`{{SNAPSHOT_DIGEST}}`"
	newer = strings.Replace(newer, anchor, anchor+"\n"+limitLine+"{{TEAM_LIMIT}}`", 1)
	from, to := upgradeSnapshot(0, false), upgradeSnapshot(5, false)
	for _, tc := range []struct {
		value string
		ok    bool
	}{{"5+2", true}, {"0+0", false}, {"bad", false}} {
		live := renderCaseTemplate(old, upgradeFacts(false), upgradeSource(from), from.PayloadDigest)
		line := limitLine + tc.value + "`"
		live = strings.Replace(live, "\n## Commander\n", "\n"+line+"\n\n## Commander\n", 1)
		got, err := upgradeMarker([]byte(live), []byte(old), []byte(newer), from, to)
		if (err == nil) != tc.ok || (tc.ok && strings.Count(string(got), line) != 1) || (!tc.ok && got != nil) {
			t.Errorf("原项目的设置 %q 未被原样保留或拒绝: %v", tc.value, err)
		}
	}
}

const limitLine = "- 正式成员上限（执行+审查）：`"

func TestCurrentTeamLimitIsPerCase(t *testing.T) {
	git, source := canonicalFixture(t)
	for _, tc := range []struct{ name, fields, limit string }{
		{"default", "", "4+1"}, {"expanded", `,"teamLimit":"5+2"`, "5+2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCaseRoot(t)
			facts, err := decodeTeamFacts(t, teamFacts(4, 1), tc.fields)
			if err != nil {
				t.Fatal(err)
			}
			preview, err := BuildPreview(git, source, root, facts)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Apply(git, source, root, facts, ConfirmationPrefix+preview.Identity); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, filepath.FromSlash(caseMarkerRel))
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			id, err := InspectCurrent(root)
			if err != nil || id.TeamLimit != tc.limit {
				t.Fatalf("项目上限 = %q，%v", id.TeamLimit, err)
			}
			line := limitLine + tc.limit + "`"
			if strings.Count(string(data), line) != 1 {
				t.Fatalf("Fresh 没有唯一生成 %s", line)
			}
			check := func(marker string, ok bool) {
				t.Helper()
				writeFile(t, path, []byte(marker))
				if err := ValidateCurrent(root); (err == nil) != ok {
					t.Fatalf("ValidateCurrent（应通过=%v）: %v", ok, err)
				}
			}
			// 从默认或显式额度开始，仿照 Commander 在同一项目增加/重新激活已有成员。
			base := string(data)
			last := "| member-5 | reviewer | active | `.steamai-vnext/members/member-5/CLAUDE.md` |"
			for _, kind := range []string{"execution", "reviewer"} {
				name := "extra-" + kind
				writeFile(t, filepath.Join(root, ".steamai-vnext", "members", name, "CLAUDE.md"), []byte("# Fixture member\n"))
				row := fmt.Sprintf("| %s | %s | inactive | `.steamai-vnext/members/%s/CLAUDE.md` |", name, kind, name)
				base = strings.Replace(base, last, last+"\n"+row, 1)
				check(base, true)
				check(strings.Replace(base, row, strings.Replace(row, "inactive", "active", 1), 1), tc.name == "expanded")
				check(strings.Replace(base, row, strings.Replace(row, "inactive", "completed", 1), 1), true)
			}
			both := strings.ReplaceAll(base, " | inactive | ", " | active | ")
			check(strings.Replace(both, line, limitLine+"5+2`", 1), true)
			check(strings.Replace(both, line, limitLine+"4+1`", 1), false)
			for _, bad := range []string{"", limitLine + "bad`", line + "\n" + line} {
				check(strings.Replace(base, line, bad, 1), false)
			}
			// 交接段里的旧值或样例不是设置，也不能代替 Case 边界里被删除的行。
			check(base+"\n## Commander 交接\n"+limitLine+"0+0`\n", true)
			check(strings.Replace(base, line, "", 1)+"\n## Commander 交接\n"+line+"\n", false)
		})
	}
}
