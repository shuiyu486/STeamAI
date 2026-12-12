package steamai

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuiyu486/STeamAI/internal/steamai/casebootstrap"
)

// 只改临时 case。通过 production API 生成表，避免测试另写一份 Markdown renderer。
func useProjectModels(t *testing.T, root string, rows ...casebootstrap.ProjectModelRow) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, casebootstrap.ProjectModelsRel)); err != nil {
		t.Fatal(err)
	}
	if err := casebootstrap.InitProjectModels(root, rows); err != nil {
		t.Fatal(err)
	}
}

func TestModelsCommandIsProjectLocalAndInitIsExclusive(t *testing.T) {
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root, "worker", "reviewer")
	path := filepath.Join(root, casebootstrap.ProjectModelsRel)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	// 即使本机文件已损坏，查看、启动和显式建表也不应尝试使用或修复它。
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	machine := filepath.Join(local, "STeamAI", "models.json")
	if err := os.Mkdir(filepath.Dir(machine), 0o755); err != nil {
		t.Fatal(err)
	}
	const untouched = "not project configuration"
	if err := os.WriteFile(machine, []byte(untouched), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	var out strings.Builder
	a.stdout = &out
	if err := a.run([]string{"models"}); err != nil || !strings.Contains(out.String(), path) || !strings.Contains(out.String(), "steamai models --init") {
		t.Fatalf("缺表时应只给建表指引：%s，%v", out.String(), err)
	}
	for _, args := range [][]string{{"models", "--high", "opus", "--standard", "opus"}, {"models", "--init", "--init"}, {"models", "--other"}} {
		if err := a.run(args); err == nil {
			t.Fatalf("接受了无效参数：%q", args)
		}
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("未显式 init 不应有表：%v", err)
	}
	if err := a.run([]string{"models", "--init"}); err != nil {
		t.Fatal(err)
	}
	rows, err := casebootstrap.ReadProjectModels(root)
	if err != nil || len(rows) != 3 {
		t.Fatalf("初始化未覆盖名单：%+v，%v", rows, err)
	}
	expected := map[string]bool{commanderSeat: true, "worker": true, "reviewer": true}
	for i, row := range rows {
		if !expected[row.Name] || row.Model != "sonnet" || row.Effort != "default" {
			t.Fatalf("席位起点不符：%+v", row)
		}
		delete(expected, row.Name)
		if row.Name == "worker" {
			rows[i].Model, rows[i].Effort = "haiku", "medium"
			rows[i].Recommendation, rows[i].Reason = "opus / max", "recommendation-only"
		}
	}
	useProjectModels(t, root, rows...)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := a.run([]string{"models"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{path, "worker\thaiku\tmedium\topus / max\trecommendation-only", "reviewer\tsonnet\tdefault", "不切换已运行的会话"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("查看项目表缺少 %q：%s", want, out.String())
		}
	}
	if err := a.run([]string{"models", "--init"}); err == nil || !strings.Contains(err.Error(), "不会覆盖") {
		t.Fatalf("重复 init 应明确拒绝：%v", err)
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(before) {
		t.Fatalf("原表被改动：%v", err)
	}
	if after, err := os.ReadFile(machine); err != nil || string(after) != untouched {
		t.Fatalf("本机文件被改动：%v", err)
	}
	if len(p.attached) != 0 || len(p.visible) != 0 {
		t.Fatal("查看或初始化模型表不应启动会话")
	}
}

func TestModelsOutsideCaseDoesNotCreateState(t *testing.T) {
	root := t.TempDir()
	a := testApp(t, &fakePlatform{supported: true}, root, makeFakeExecutable(t, "claude.exe"))
	for _, args := range [][]string{{"models"}, {"models", "--init"}} {
		if err := a.run(args); err == nil || !strings.Contains(err.Error(), "已建") {
			t.Fatalf("尚未建 case 却未引导去项目根：%v", err)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, ".steamai-vnext")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("models 在没有项目时创建了目录：%v", err)
	}
}

func TestCurrentSessionsRequireProjectModelTable(t *testing.T) {
	t.Setenv(memberWindowAddressEnv, "")
	root, _ := prepareTrustedMemberCase(t, "worker")
	path := filepath.Join(root, casebootstrap.ProjectModelsRel)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	for _, args := range [][]string{nil, {"-c"}, {"-r"}, {"__open-member", "worker"}, {"__open-member", "--new-session", "worker"}, {"__handoff-member", "--ready", strings.Repeat("1", 40), "worker"}} {
		if err := a.run(args); err == nil || !strings.Contains(err.Error(), "steamai models --init") {
			t.Fatalf("缺表时 %q 没有停止并给出建表指引：%v", args, err)
		}
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) || len(p.attached)+len(p.visible) != 0 {
		t.Fatal("缺表的项目被隐式建表或启动了会话")
	}
}
