package casebootstrap

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestProjectModelChoicesAndExactFreshRoster(t *testing.T) {
	for _, model := range []string{"haiku", "sonnet", "opus"} {
		for _, effort := range []string{"default", "low", "medium", "high", "xhigh", "max"} {
			if !ValidProjectModelChoice(model, effort) {
				t.Errorf("合法选择被拒：%s / %s", model, effort)
			}
		}
	}
	const commander = `{"name":"Commander","model":"sonnet","effort":"default","recommendation":"opus / high","reason":"本地建议"}`
	const member = `{"name":"analyst","model":"haiku","effort":"low"}`
	const good = `,"models":[` + member + `,` + commander + `]`
	f, err := decodeTeamFacts(t, fixtureFacts(), good)
	if err != nil || len(f.Models) != 2 || f.Models[0].Name != "analyst" || f.Models[1].Recommendation != "opus / high" {
		t.Fatalf("按姓名接收任意行序：%+v, %v", f.Models, err)
	}
	for label, fields := range map[string]string{
		"null": `,"models":null`, "empty": `,"models":[]`, "not array": `,"models":{}`,
		"missing member": `,"models":[` + commander + `]`, "missing Commander": `,"models":[` + member + `]`,
		"duplicate member": strings.Replace(good, commander, member, 1), "extra seat": strings.Replace(good, `]`, `,{"name":"short-agent","model":"sonnet","effort":"default"}]`, 1),
		"unknown member": strings.Replace(good, "analyst", "unused", 1), "wrong case": strings.Replace(good, "Commander", "commander", 1),
		"windows reserved": strings.Replace(good, "analyst", "aux", 1), "path": strings.Replace(good, "analyst", "../analyst", 1),
		"old tier": strings.Replace(good, "haiku", "standard", 1), "upper alias": strings.Replace(good, "haiku", "HAIKU", 1),
		"empty effort": strings.Replace(good, `"low"`, `""`, 1), "flag as effort": strings.Replace(good, "low", "--model opus", 1),
		"unknown field": strings.Replace(good, `"reason"`, `"prompt"`, 1), "null note": strings.Replace(good, `"本地建议"`, `null`, 1),
		"duplicate model key": strings.Replace(good, `"haiku"`, `"haiku","model":"opus"`, 1),
		"duplicate alias":     strings.Replace(good, `"haiku"`, `"haiku","Model":"opus"`, 1),
		"duplicate array":     good + good, "uppercase alias": strings.Replace(good, `"models"`, `"MODELS"`, 1),
	} {
		t.Run(label, func(t *testing.T) {
			if _, err := decodeTeamFacts(t, fixtureFacts(), fields); err == nil {
				t.Fatal("接受了无效的 Fresh models")
			}
		})
	}
	for _, bad := range []string{"x\n| Commander | opus | max | - | - |", "x\r# 标题", "x" + string(rune(0x2028)) + "text", "a\x1bb", "a" + string(rune(0x202e)) + "b", "a | b", "a\\|b", "`text`", "<br>", "[link](local)", "&#124;", "**text**", "not end ", "x\x00b"} {
		for _, field := range []string{"推荐", "理由"} {
			facts := fixtureFacts()
			facts.Models = DefaultProjectModelRows([]string{"analyst"})
			if field == "推荐" {
				facts.Models[1].Recommendation = bad
			} else {
				facts.Models[1].Reason = bad
			}
			data, err := json.Marshal(facts)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := DecodeFacts(bytes.NewReader(data)); err == nil {
				t.Errorf("%s 接受了跨行/列或标记：%q", field, bad)
			}
		}
	}
}

func TestProjectModelsReadAndExclusiveInit(t *testing.T) {
	root := newCaseRoot(t)
	path := filepath.Join(root, filepath.FromSlash(ProjectModelsRel))
	state := filepath.Dir(path)
	rows := DefaultProjectModelRows([]string{"analyst", "commander"})
	rows[0].Model, rows[1].Model, rows[2].Model = "opus", "haiku", "haiku"
	rows[0].Recommendation, rows[0].Reason = "sonnet / medium", "供人比较"
	if err := InitProjectModels(root, rows); err == nil {
		t.Fatal("没有 state 目录也能初始化")
	}
	if _, err := os.Lstat(state); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("补建了 state 目录")
	}
	if _, err := ReadProjectModel(root, "Commander"); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("缺 state 目录被当成旧项目缺表：%v", err)
	}
	if err := os.Mkdir(state, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadProjectModels(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("缺表错误：%v", err)
	}
	if err := InitProjectModels(root, append(slices.Clone(rows), rows[1])); err == nil {
		t.Fatal("写入重复席位")
	}
	if err := InitProjectModels(root, rows); err != nil {
		t.Fatal(err)
	}
	if err := InitProjectModels(root, DefaultProjectModelRows(nil)); !errors.Is(err, os.ErrExist) {
		t.Fatalf("覆盖或未报告已有表：%v", err)
	}
	if got, err := ReadProjectModels(root); err != nil || !slices.Equal(got, rows) {
		t.Fatalf("独占初始化后内容不符：%+v，%v", got, err)
	}
	if got, err := ReadProjectModel(root, "commander"); err != nil || got != rows[2] {
		t.Fatalf("小写正式成员与 Commander 混淆：%+v，%v", got, err)
	}
	if _, err := ReadProjectModel(root, "missing"); !errors.Is(err, ErrProjectModelRowMissing) || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("已有表缺行：%v", err)
	}
	if _, err := ReadProjectModel(root, "../analyst"); err == nil {
		t.Fatal("接受了非法查找名")
	}

	// 手改后没有排序或固定空格要求，Windows 编辑器保存的 BOM / CRLF 也能读取。
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "| Commander | opus | default |", "|Commander|sonnet|max|", 1)
	text = strings.ReplaceAll(text, "\n", "\r\n")
	writeFile(t, path, append(bytes.Clone(utf8BOM), []byte(text)...))
	row := rows[0]
	row.Model, row.Effort = "sonnet", "max"
	if got, err := ReadProjectModel(root, "Commander"); err != nil || got != row {
		t.Fatalf("没有读到手工选值：%+v，%v", got, err)
	}
}

func TestProjectModelsConcurrentInitHasOneWinner(t *testing.T) {
	root := newCaseRoot(t)
	if err := os.Mkdir(filepath.Dir(filepath.Join(root, filepath.FromSlash(ProjectModelsRel))), 0o755); err != nil {
		t.Fatal(err)
	}
	type result struct {
		model string
		err   error
	}
	start, done := make(chan struct{}), make(chan result, 2)
	for _, model := range []string{"opus", "haiku"} {
		go func() {
			<-start
			rows := DefaultProjectModelRows(nil)
			rows[0].Model = model
			done <- result{model, InitProjectModels(root, rows)}
		}()
	}
	close(start)
	winner := ""
	for range 2 {
		r := <-done
		if r.err == nil && winner == "" {
			winner = r.model
		} else if !errors.Is(r.err, os.ErrExist) {
			t.Fatalf("只应成功新建一次：%v", r.err)
		}
	}
	if row, err := ReadProjectModel(root, "Commander"); err != nil || row.Model != winner {
		t.Fatalf("读到的选值不是唯一成功的写入：%+v，%v", row, err)
	}
}

func TestProjectModelOneSeatDoesNotDependOnOtherSeats(t *testing.T) {
	root := newCaseRoot(t)
	path := filepath.Join(root, filepath.FromSlash(ProjectModelsRel))
	const c = "| Commander | haiku | low | opus / max | 仅供人读 |\n"
	const a = "| analyst | sonnet | high | 未评估 | |\n"
	const header = "# 随手说明\n\n" + modelTableHeader + "\n|:---|---:|:---:|---|---|\n"
	for label, bad := range map[string]string{
		"illegal model": strings.Replace(a, "sonnet", "--secret-option", 1), "illegal effort": strings.Replace(a, "high", "--secret-option", 1),
		"broken note": strings.Replace(a, "未评估", "secret-option|extra column", 1), "duplicate": a + a,
		"missing leading pipe": strings.TrimPrefix(a, "| "), "malformed duplicate": a + strings.TrimPrefix(a, "| "),
	} {
		t.Run(label, func(t *testing.T) {
			writeFile(t, path, []byte(header+bad+c))
			if got, err := ReadProjectModel(root, "Commander"); err != nil || got.Model != "haiku" || got.Effort != "low" {
				t.Fatalf("别席挡住了 Commander 或推荐变成了选值：%+v，%v", got, err)
			}
			if _, err := ReadProjectModel(root, "analyst"); err == nil || errors.Is(err, ErrProjectModelRowMissing) || strings.Contains(err.Error(), "secret-option") {
				t.Fatalf("坏行被忽略、当成缺行或泄露了正文：%v", err)
			}
			if got, err := ReadProjectModels(root); err == nil || got != nil {
				t.Fatalf("全表读取交还了不可靠的行：%v", err)
			}
		})
	}
	writeFile(t, path, []byte(header+a))
	if _, err := ReadProjectModels(root); !errors.Is(err, ErrProjectModelRowMissing) {
		t.Fatalf("全表没有 Commander 仍有效：%v", err)
	}
	if got, err := ReadProjectModel(root, "analyst"); err != nil || got.Model != "sonnet" {
		t.Fatalf("缺别席影响了已有合法成员：%+v，%v", got, err)
	}
	for _, damaged := range []string{"", a, modelTableHeader + "\n" + a, strings.Replace(header, "启动模型", "推荐模型", 1) + c, header + a + modelTableHeader + "\n" + modelTableSeparator + "\n" + c} {
		writeFile(t, path, []byte(damaged))
		if _, err := ReadProjectModel(root, "Commander"); err == nil || errors.Is(err, os.ErrNotExist) || errors.Is(err, ErrProjectModelRowMissing) {
			t.Fatalf("坏表头被当成缺表或缺行：%v", err)
		}
	}
}

func TestProjectModelsRejectNonFilesAndLinks(t *testing.T) {
	rows := DefaultProjectModelRows(nil)
	for _, problem := range []string{"state file", "directory", "case alias", "file symlink", "dangling symlink", "state symlink"} {
		t.Run(problem, func(t *testing.T) {
			root := newCaseRoot(t)
			path := filepath.Join(root, filepath.FromSlash(ProjectModelsRel))
			state := filepath.Dir(path)
			outside := t.TempDir()
			if problem != "state file" && problem != "state symlink" {
				if err := os.Mkdir(state, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			var err error
			switch problem {
			case "state file":
				writeFile(t, state, []byte("not a directory"))
			case "directory":
				err = os.Mkdir(path, 0o755)
			case "case alias":
				writeFile(t, filepath.Join(state, "Models.md"), []byte("保留"))
			case "state symlink":
				err = os.Symlink(outside, state)
			case "file symlink", "dangling symlink":
				target := filepath.Join(outside, "external.md")
				if problem == "file symlink" {
					writeFile(t, target, []byte("不可读取"))
				}
				err = os.Symlink(target, path)
			}
			if err != nil {
				if strings.Contains(problem, "symlink") && errors.Is(err, os.ErrPermission) {
					t.Skipf("不能建测试链接：%v", err)
				}
				t.Fatal(err)
			}
			before := treeDigest(t, outside)
			if _, err := ReadProjectModel(root, "Commander"); err == nil || errors.Is(err, os.ErrNotExist) {
				t.Fatalf("文件类型冲突被当成可用或缺表：%v", err)
			}
			if err := InitProjectModels(root, rows); err == nil || !sameTree(before, treeDigest(t, outside)) {
				t.Fatalf("错误使用或覆盖同名条目：%v", err)
			}
		})
	}
}

func TestFreshProjectModelsBindExactBytesAndRemainLocal(t *testing.T) {
	git, source := canonicalFixture(t)
	root := newCaseRoot(t)
	facts := fixtureFacts()
	defaults, err := BuildPreview(git, source, root, facts)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Commander", "analyst"} {
		if !strings.Contains(string(writeForTarget(t, defaults, ProjectModelsRel).Data), "| "+name+" | sonnet | default | 未评估 |") {
			t.Fatalf("未指定 models 时没有为 %s 准备 sonnet/default", name)
		}
	}
	facts.Models = DefaultProjectModelRows([]string{"analyst"})
	facts.Models[0].Model, facts.Models[1].Model = "opus", "haiku"
	facts.Models[0].Effort = "xhigh"
	facts.Models[1].Recommendation, facts.Models[1].Reason = "sonnet / medium", "只给读者看的独立选择依据"
	p, err := BuildPreview(git, source, root, facts)
	if err != nil {
		t.Fatal(err)
	}
	w := writeForTarget(t, p, ProjectModelsRel)
	if w.TargetAction != "create" || w.SHA256 != hashBytes(w.Data) || !strings.Contains(p.HumanPreview, string(w.Data)) || p.GeneratedFiles["models"] != ProjectModelsRel {
		t.Fatal("Fresh 未展示并绑定实际写入的整张模型表")
	}
	for _, other := range p.Writes {
		if other.TargetPath != ProjectModelsRel && bytes.Contains(other.Data, []byte(facts.Models[1].Reason)) {
			t.Fatalf("人读理由进入 %s", other.TargetPath)
		}
	}
	if p.Identity == defaults.Identity || p.SourceDigest != defaults.SourceDigest || p.SnapshotDigest != defaults.SnapshotDigest || bytes.Contains(writeForTarget(t, p, snapshotRel).Data, []byte(ProjectModelsRel)) {
		t.Fatal("模型表没有独立于快照，或未进入 Fresh 确认")
	}
	for _, change := range []func(*ProjectModelRow){
		func(r *ProjectModelRow) { r.Model = "sonnet" }, func(r *ProjectModelRow) { r.Effort = "medium" },
		func(r *ProjectModelRow) { r.Recommendation = "opus / high" }, func(r *ProjectModelRow) { r.Reason += "。" },
	} {
		altered := facts
		altered.Models = slices.Clone(facts.Models)
		change(&altered.Models[1])
		if _, err := Apply(git, source, root, altered, ConfirmationPrefix+p.Identity); !errors.Is(err, ErrConfirmationRequired) {
			t.Fatalf("旧确认可替换选值、建议或理由：%v", err)
		}
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal("预览或拒绝确认写入了目标")
	}
	if _, err = Apply(git, source, root, facts, ConfirmationPrefix+p.Identity); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, filepath.FromSlash(ProjectModelsRel))
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, w.Data) {
		t.Fatalf("实际字节不同于预览：%v", err)
	}
	if got, err := ReadProjectModels(root); err != nil || !slices.Equal(got, facts.Models) {
		t.Fatalf("实际席位：%+v，%v", got, err)
	}
	changed := bytes.Replace(w.Data, []byte("| haiku | default |"), []byte("| sonnet | high |"), 1)
	writeFile(t, path, changed)
	if err := ValidateCurrent(root); err != nil {
		t.Fatalf("手改模型表使项目漂移：%v", err)
	}
	applyFrameworkUpdate := func() {
		t.Helper()
		upgrade, err := PreviewUpgrade(git, source, root, "fixture-id")
		if err != nil || upgrade.Confirmation == "" || strings.Contains(upgrade.Details, ProjectModelsRel) {
			t.Fatalf("项目框架升级错误地绑定本地模型表：%v", err)
		}
		if err := ApplyUpgrade(git, source, root, "fixture-id", upgrade.Confirmation); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(source, "common/policy.md"), []byte("framework v2\n"))
	applyFrameworkUpdate()
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, changed) {
		t.Fatalf("升级覆盖了本地选值：%v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCurrent(root); err != nil {
		t.Fatalf("项目缺少可变模型表不应误报为框架快照损坏：%v", err)
	}
	writeFile(t, filepath.Join(source, "common/policy.md"), []byte("framework v3\n"))
	applyFrameworkUpdate()
	if _, err := ReadProjectModel(root, "analyst"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("升级给旧项目补建了表：%v", err)
	}
}
