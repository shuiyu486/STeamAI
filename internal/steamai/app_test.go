package steamai

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/shuiyu486/STeamAI/internal/steamai/casebootstrap"
)

const (
	memberInitialPrompt = memberInitialTask + memberHandoffGuide
	memberHandoffPrompt = memberHandoffTask + memberHandoffGuide
)

type fakePlatform struct {
	supported        bool
	source           string
	activeExe        string
	installedExe     string
	installedSource  string
	installedVersion string
	update           updateInstall
	updateResult     updateResult
	updateErr        error
	uninstallResult  uninstallResult
	uninstallErr     error
	uninstallCurrent string
	acquireErr       error
	attached         []processSpec
	visible          []processSpec
	visibleErr       error
}

func (f *fakePlatform) Supported() bool { return f.supported }
func (f *fakePlatform) CanonicalSource() (string, error) {
	if f.source == "" {
		return "", errors.New("missing source")
	}
	return f.source, nil
}
func (f *fakePlatform) ActiveExecutable() (string, error) {
	if f.activeExe == "" {
		return "", errors.New("missing active executable")
	}
	return f.activeExe, nil
}
func (f *fakePlatform) Install(exe, source, version string) error {
	f.installedExe, f.installedSource, f.installedVersion = exe, source, version
	return nil
}
func (f *fakePlatform) ActivateUpdate(update updateInstall) (updateResult, error) {
	f.update = update
	return f.updateResult, f.updateErr
}
func (f *fakePlatform) Uninstall(current string) (uninstallResult, error) {
	f.uninstallCurrent = current
	return f.uninstallResult, f.uninstallErr
}
func (f *fakePlatform) CaseIdentity(path string) (string, error) {
	return "fixture:" + path, nil
}
func (f *fakePlatform) AcquireCommander(string) (commanderLease, error) {
	if f.acquireErr != nil {
		return commanderLease{}, f.acquireErr
	}
	return commanderLease{handle: 42, release: func() {}}, nil
}
func (f *fakePlatform) AcquireCanonicalMutation(string) (commanderLease, error) {
	if f.acquireErr != nil {
		return commanderLease{}, f.acquireErr
	}
	return commanderLease{handle: 43, release: func() {}}, nil
}
func (f *fakePlatform) RunAttached(spec processSpec, _ io.Reader, _, _ io.Writer) error {
	f.attached = append(f.attached, spec)
	return nil
}
func (f *fakePlatform) OpenVisible(spec processSpec) error {
	f.visible = append(f.visible, spec)
	return f.visibleErr
}

func TestCommanderLaunchUsesFreshAndCurrentSkillSources(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "1")
	t.Setenv("ANTHROPIC_MODEL", "configured-model")
	root := t.TempDir()
	source := makeCanonicalSource(t)
	claude := makeFakeExecutable(t, "claude.exe")

	for _, test := range []struct {
		name     string
		cliArgs  []string
		prepare  func(string)
		custom   bool
		wantArgs []string
	}{
		{name: "fresh", wantArgs: []string{"/steamai", "--add-dir", source}},
		{name: "current", prepare: func(root string) { materializeCurrentCaseFixture(t, root) }, wantArgs: []string{"/steamai"}},
		{name: "current auxiliary", prepare: func(root string) { materializeCurrentCaseFixtureWithAuxPack(t, root, "aux-pack") }, wantArgs: []string{"/steamai"}},
		{name: "configured current", custom: true, prepare: func(root string) { materializeCurrentCaseFixture(t, root) }, wantArgs: []string{"/steamai"}},
		{name: "pick fresh", cliArgs: []string{"-r"}, wantArgs: []string{"--system-prompt-snapshot", "off", "--resume", "--add-dir", source}},
		{name: "continue fresh", cliArgs: []string{"--continue"}, wantArgs: []string{"--system-prompt-snapshot", "off", "--continue", "--add-dir", source}},
		{name: "pick current", cliArgs: []string{"--resume"}, custom: true, prepare: func(root string) { materializeCurrentCaseFixture(t, root) }, wantArgs: []string{"--system-prompt-snapshot", "off", "--resume"}},
		{name: "continue current", cliArgs: []string{"-c"}, custom: true, prepare: func(root string) { materializeCurrentCaseFixture(t, root) }, wantArgs: []string{"--system-prompt-snapshot", "off", "--continue"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			caseRoot := filepath.Join(root, test.name)
			if err := os.MkdirAll(caseRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			if test.prepare != nil {
				test.prepare(caseRoot)
			}
			p := &fakePlatform{supported: true, source: source}
			a := testApp(t, p, caseRoot, claude)
			model, effort := "sonnet", "default"
			if test.custom {
				model, effort = "haiku", "low"
				useProjectModels(t, caseRoot, casebootstrap.ProjectModelRow{Name: commanderSeat, Model: model, Effort: effort, Recommendation: "opus / max", Reason: "recommendation-only"})
			}
			if err := a.run(test.cliArgs); err != nil {
				t.Fatal(err)
			}
			if len(p.attached) != 1 {
				t.Fatalf("attached launches = %d", len(p.attached))
			}
			got := p.attached[0]
			assertRoleLaunch(t, got.Args, model, effort, test.wantArgs)
			if !strings.Contains(got.Args[3], ".steamai-vnext/CLAUDE.md") || !strings.Contains(got.Args[3], "压缩") {
				t.Fatalf("Commander 启动或续聊缺少压缩后的项目入口: %v", got.Args)
			}
			for _, phrase := range []string{"本会话是 Commander", "遇阻", "交卷或准备等待", "排障前的分工", "采信成员结论前的核验", "连续多轮", "答完一轮", "读 .steamai-vnext/CLAUDE.md 的协作章程和交接", "尚未派出的交付", "开发分工或改派前读本项目 .claude/skills/steamai/SKILL.md 首节", "开发前的复用判断也见该页", "子 agent 按本项目约定使用"} {
				if !strings.Contains(got.Args[3], phrase) {
					t.Fatalf("Commander 启动或续聊缺少章程与未完交付导航 %q: %v", phrase, got.Args)
				}
			}
			wantTakeover := test.prepare != nil && len(test.cliArgs) == 0
			if strings.Contains(got.Args[3], "开新上下文，不是续聊") != wantTakeover || strings.Contains(got.Args[3], "SKILL.md 的「现有项目：接班与换班」") != wantTakeover {
				t.Fatalf("%s 的开新接班导航不符：%q", test.name, got.Args[3])
			}
			if strings.Contains(got.Args[3], "本会话是正式成员") {
				t.Fatalf("Commander 启动混入成员导航: %v", got.Args)
			}
			if got.Dir != caseRoot {
				t.Fatalf("cwd = %s want %s", got.Dir, caseRoot)
			}
			if got.CommanderLock != 42 {
				t.Fatalf("Commander was not handed its mutex handle: %v", got.CommanderLock)
			}
			assertIndependentSessionEnvironment(t, got.Env)
		})
	}
}

func TestCurrentCaseRejectsMalformedSnapshotMarker(t *testing.T) {
	caseRoot := t.TempDir()
	materializeCurrentCaseFixture(t, caseRoot)
	if err := os.WriteFile(filepath.Join(caseRoot, ".steamai-vnext", "pack-snapshot", "snapshot.yml"), []byte("fixture\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	state, err := inspectCase(caseRoot)
	if err != nil {
		t.Fatal(err)
	}
	if state != casePartial {
		t.Fatalf("malformed snapshot state = %v", state)
	}
}

// 固定包内容被改动或损坏时不再把人锁在项目外：Commander 照常打开并拿到具体文件名；
// 需要完全核对的入口（check、learning、评测、框架更新）仍然拒绝。
func TestPackedContentDriftOpensWithNoteAndKeepsStrictChecks(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	for _, pack := range []string{"fixture-pack", "aux-pack"} {
		t.Run(pack, func(t *testing.T) {
			root := t.TempDir()
			materializeCurrentCaseFixtureWithAuxPack(t, root, "aux-pack")
			path := filepath.Join(root, ".steamai-vnext/pack-snapshot/packs", pack, "router.md")
			if err := os.WriteFile(path, []byte("corrupt\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			p := &fakePlatform{supported: true}
			a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
			var out bytes.Buffer
			a.stdout = &out
			for _, args := range [][]string{nil, {"-r"}, {"-c"}} {
				if err := a.run(args); err != nil {
					t.Fatalf("固定包损坏时不该拒绝打开项目 %v: %v", args, err)
				}
				prompt := p.attached[len(p.attached)-1].Args[3]
				for _, want := range []string{"启动器检查：项目照常打开", "packs/" + pack + "/router.md", "处理前不更新框架"} {
					if !strings.Contains(prompt, want) {
						t.Fatalf("启动提示没有指出具体文件 %q: %q", want, prompt)
					}
				}
				if strings.Contains(prompt, "corrupt") || strings.Contains(out.String(), "corrupt") {
					t.Fatal("启动提示带出了文件正文")
				}
			}
			if len(p.attached) != 3 {
				t.Fatalf("固定包损坏时启动次数 = %d", len(p.attached))
			}
			out.Reset()
			if err := a.run([]string{"check"}); err == nil || !strings.Contains(out.String(), "packs/"+pack+"/router.md") || strings.Contains(out.String(), "corrupt") {
				t.Fatalf("check 没有指出被改动的文件: %v\n%s", err, out.String())
			}
			if state, _, err := inspectProject(root); err == nil || state != casePartial {
				t.Fatalf("需要完全核对的入口不应接受被改动的固定包: %v", err)
			}
			if len(p.attached) != 3 {
				t.Fatal("只读检查启动了会话")
			}
		})
	}
}

func TestLaunchSkipsUnverifiedRuleSources(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	const skill = ".claude/skills/steamai/SKILL.md"
	const policy = ".steamai-vnext/pack-snapshot/common/policies/agent-team.md"
	for _, tc := range []struct {
		name          string
		skill, policy bool // 对应文件是否被改动
	}{
		{"skill", true, false}, {"policy", false, true}, {"both", true, true}, {"directory only", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			materializeCurrentCaseFixture(t, root, "worker")
			if err := os.Mkdir(filepath.Join(root, ".steamai-vnext/members/extra"), 0o755); err != nil {
				t.Fatal(err)
			}
			for path, drift := range map[string]bool{skill: tc.skill, policy: tc.policy} {
				if drift {
					if err := os.WriteFile(filepath.Join(root, path), []byte("unverified-body"), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			p := &fakePlatform{supported: true}
			a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
			launch := func(cli ...string) []string {
				t.Helper()
				before := len(p.attached)
				if err := a.run(cli); err != nil || len(p.attached) != before+1 {
					t.Fatalf("%v 应照常启动一次: %v", cli, err)
				}
				args := p.attached[before].Args
				if strings.Contains(args[3], "不采信项目 skill") != tc.skill || strings.Contains(args[3], "不采信固定包") != tc.policy || strings.Contains(strings.Join(args, " "), "unverified-body") {
					t.Fatalf("规则异常提醒与实际校验不符: %q", args)
				}
				return args
			}
			for _, entry := range []struct{ cli, flag string }{{}, {"-c", "--continue"}, {"-r", "--resume"}} {
				var args []string
				if entry.cli == "" {
					args = launch()
					if slices.Contains(args, "/steamai") == tc.skill || (tc.skill && !strings.Contains(args[len(args)-1], "交接")) {
						t.Fatalf("新上下文接班入口不符: %q", args)
					}
				} else {
					args = launch(entry.cli)
					assertRoleLaunch(t, args, "sonnet", "default", []string{"--system-prompt-snapshot", "off", entry.flag})
				}
				if strings.Contains(args[3], "开发分工或改派前读本项目") == tc.skill || strings.Contains(args[3], "SKILL.md 的「现有项目：接班与换班」") != (entry.cli == "" && !tc.skill) {
					t.Fatalf("Commander 规则导航不符: %q", args)
				}
			}
			for _, mode := range []string{"--new-session", memberHandoffMode, "--continue"} {
				args := launch("__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "default", "worker", mode)
				if strings.Contains(args[3], "../../pack-snapshot/common/policies/agent-team.md") == tc.policy || !strings.Contains(args[3], "./CLAUDE.md") {
					t.Fatalf("成员规则导航不符: %q", args)
				}
				if mode == "--continue" {
					assertRoleLaunch(t, args, "sonnet", "default", []string{"--name", "worker", "--system-prompt-snapshot", "off", "--continue", "--add-dir", root})
				} else if prompt := args[6]; strings.Contains(prompt, "SKILL.md") == tc.skill || !strings.Contains(prompt, "断点") || strings.Contains(prompt, "不是首次建员") != (mode == memberHandoffMode) {
					t.Fatalf("成员接班与首次建员入口不符: %q", args)
				}
			}
		})
	}
}

func TestOrphanSkillIsFreshAndCollisionIsDeferredToExactPreview(t *testing.T) {
	caseRoot := t.TempDir()
	path := filepath.Join(caseRoot, ".claude", "skills", "steamai", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("orphan skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	state, err := inspectCase(caseRoot)
	if err != nil {
		t.Fatal(err)
	}
	if state != caseFresh {
		t.Fatalf("orphan skill state = %v", state)
	}
}

func TestPartialCaseAndDuplicateCommanderFailClosed(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	caseRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(caseRoot, ".steamai-vnext"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := &fakePlatform{supported: true, source: makeCanonicalSource(t)}
	a := testApp(t, p, caseRoot, makeFakeExecutable(t, "claude.exe"))
	for _, args := range [][]string{nil, {"-r"}, {"-c"}} {
		if err := a.run(args); !errors.Is(err, errPartialCase) {
			t.Fatalf("partial case %v: %v", args, err)
		}
	}
	if len(p.attached) != 0 {
		t.Fatal("partial case launched Claude")
	}

	fresh := t.TempDir()
	p = &fakePlatform{supported: true, source: makeCanonicalSource(t), acquireErr: errCommanderRunning}
	a = testApp(t, p, fresh, makeFakeExecutable(t, "claude.exe"))
	for _, args := range [][]string{nil, {"--resume"}, {"--continue"}} {
		if err := a.run(args); !errors.Is(err, errCommanderRunning) {
			t.Fatalf("duplicate Commander %v: %v", args, err)
		}
	}
	if len(p.attached) != 0 {
		t.Fatal("duplicate Commander launched Claude")
	}
}

func TestOpenMemberIsVisibleAndBoundToMemberDirectory(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "1")
	t.Setenv("ANTHROPIC_MODEL", "configured-model")
	t.Setenv(memberWindowAddressEnv, "")
	caseRoot, member := prepareTrustedMemberCase(t, "static-analysis")
	claude := makeFakeExecutable(t, "claude.exe")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, caseRoot, claude)
	if err := a.run([]string{"__open-member", "--new-session", "static-analysis"}); err != nil {
		t.Fatal(err)
	}
	if len(p.visible) != 1 {
		t.Fatalf("visible launches = %d", len(p.visible))
	}
	got := p.visible[0]
	if got.Dir != caseRoot || filepath.Base(got.Path) != "steamai.exe" {
		t.Fatalf("member helper path=%q cwd=%q", got.Path, got.Dir)
	}
	if !reflect.DeepEqual(got.Args, []string{"__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "default", "static-analysis", "--new-session"}) {
		t.Fatalf("member args = %#v", got.Args)
	}
	assertIndependentSessionEnvironment(t, got.Env)
	// pane 可能重新继承 server 的 child 标记和不同配置域，helper 必须再次清洗。
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	if err := a.run(got.Args); err != nil {
		t.Fatal(err)
	}
	if len(p.attached) != 1 || p.attached[0].Dir != member || p.attached[0].Path != claude {
		t.Fatal("pane 内 Claude 路径或成员 cwd 不符")
	}
	memberArgs := []string{"--name", "static-analysis", memberInitialPrompt, "--add-dir", caseRoot}
	assertRoleLaunch(t, p.attached[0].Args, "sonnet", "default", memberArgs)
	skillRel, err := filepath.Rel(p.attached[0].Dir, filepath.Join(caseRoot, ".claude", "skills", "steamai", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.attached[0].Args[6], filepath.ToSlash(skillRel)+" 的「现有项目：接班与换班」") {
		t.Fatalf("新成员从实际 cwd 无法定位项目内换班说明：%q", p.attached[0].Args[6])
	}
	hint := p.attached[0].Args[3]
	if !strings.Contains(hint, "本会话是正式成员") || !strings.Contains(hint, "压缩") || !strings.Contains(hint, " ./CLAUDE.md ") || !strings.Contains(hint, " ../../CLAUDE.md ") || !strings.Contains(hint, "多人开发的协作边界和新做功能前的复用判断见 ../../pack-snapshot/common/policies/agent-team.md") {
		t.Fatalf("成员会话缺少压缩后的成员与 case 入口: %s", hint)
	}
	if strings.Contains(hint, "本会话是 Commander") || strings.Contains(hint, "读 .steamai-vnext/CLAUDE.md 的协作章程和交接") {
		t.Fatalf("成员会话混入 Commander 导航: %s", hint)
	}
	assertIndependentSessionEnvironment(t, p.attached[0].Env)
	for _, entry := range p.attached[0].Env {
		if strings.HasPrefix(strings.ToUpper(entry), "CLAUDE_CONFIG_DIR=") {
			t.Fatal("默认配置域被 server 的配置域覆盖")
		}
	}
	configDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", configDir)
	known := casebootstrap.ProjectModelRow{Name: commanderSeat, Model: "opus", Effort: "max"}
	seat := casebootstrap.ProjectModelRow{Name: "static-analysis", Model: "haiku", Effort: "medium", Recommendation: "opus / max", Reason: "recommendation-only"}
	useProjectModels(t, caseRoot, known, seat)
	if err := a.run([]string{"__open-member", "static-analysis"}); err != nil {
		t.Fatal(err)
	}
	if len(p.visible) != 2 || !reflect.DeepEqual(p.visible[1].Args, []string{"__member-session", "--config-dir", configDir, "--model", "haiku", "--effort", "medium", "static-analysis", "--continue"}) {
		t.Fatal("普通重开未按本席已选值和配置域启动")
	}
	assertIndependentSessionEnvironment(t, p.visible[1].Env)
	seat.Model, seat.Effort = "opus", "xhigh"
	useProjectModels(t, caseRoot, known, seat)
	if err := a.run([]string{"__open-member", "--continue", "static-analysis"}); err != nil {
		t.Fatal(err)
	}
	// 标签启动前表已变，mux 另有配置域：两个标签仍须各用父启动器当时冻结的选择。
	seat.Model, seat.Effort = "sonnet", "default"
	useProjectModels(t, caseRoot, known, seat)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	for i, want := range []launchModel{{"haiku", "medium"}, {"opus", "xhigh"}} {
		if err := a.run(p.visible[i+1].Args); err != nil {
			t.Fatal(err)
		}
		spec := p.attached[i+1]
		assertRoleLaunch(t, spec.Args, want.model, want.effort, []string{"--name", "static-analysis", "--system-prompt-snapshot", "off", "--continue", "--add-dir", caseRoot})
		if !strings.Contains(strings.Join(spec.Env, "\n"), "CLAUDE_CONFIG_DIR="+configDir) {
			t.Fatal("pane 内 Claude 未保留所选配置域")
		}
		assertIndependentSessionEnvironment(t, spec.Env)
	}
	for _, args := range [][]string{
		{"__member-session"},
		{"__member-session", "--config-dir", "relative", "--model", "sonnet", "--effort", "high", "static-analysis", "--continue"},
		{"__member-session", "--config-dir", "-", "--model", "high", "--effort", "high", "static-analysis", "--continue"},
		{"__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "--debug", "static-analysis", "--continue"},
		{"__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "high", "../escape", "--continue"},
		{"__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "high", "static-analysis"},
		{"__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "high", "static-analysis", "--trust-workspace"},
		{"__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "high", "static-analysis", "--continue", "--new-session"},
		{"__member-session", "--config-dir", "-", "--model", "sonnet", "--effort", "high", "static-analysis", "--continue", memberHandoffMode},
		{"__open-member", memberHandoffMode, "static-analysis"},
	} {
		if err := a.run(args); err == nil {
			t.Fatalf("invalid pane helper accepted: %v", args)
		}
	}
	if len(p.attached) != 3 {
		t.Fatal("invalid helper options launched a member")
	}

	for _, invalid := range []string{"../escape", "UPPER", "con", "a/b"} {
		if err := a.run([]string{"__open-member", invalid}); err == nil {
			t.Fatalf("invalid member %q accepted", invalid)
		}
	}

	// 父启动器只开当前项目已验证的成员；请求不能自带目录、命令或工作区信任。
	id, _ := p.CaseIdentity(caseRoot)
	open := p.attached[0].OpenMemberWindow // 该成员来自默认配置域，不得借用当前 server 的配置域。
	req := memberWindowRequest{CaseID: id, Name: "static-analysis", Continue: true}
	n := len(p.visible)
	for _, change := range []func(*memberWindowRequest){
		func(r *memberWindowRequest) { r.CaseID = "other" },
		func(r *memberWindowRequest) { r.Name = "../escape" },
		func(r *memberWindowRequest) { r.Name = "missing" },
	} {
		bad := req
		change(&bad)
		if err := open(bad); err == nil || len(p.visible) != n {
			t.Fatal("无效的窗口请求打开了成员")
		}
	}
	stale := a.memberWindowOpener(caseRoot, "old-id", "-")
	old := req
	old.CaseID = "old-id"
	if err := stale(old); err == nil || len(p.visible) != n {
		t.Fatal("绑定的项目物理身份已变，不能打开成员")
	}
	t.Setenv(memberWindowAddressEnv, "stale-parent-route")
	for i, config := range []string{"-", configDir} {
		if err := p.attached[i].OpenMemberWindow(req); err != nil || len(p.visible) != n+i+1 {
			t.Fatalf("父启动器未创建成员窗口: %v", err)
		}
		got := p.visible[n+i]
		if got.Dir != caseRoot || !reflect.DeepEqual(got.Args, []string{"__member-session", "--config-dir", config, "--model", "sonnet", "--effort", "default", "static-analysis", "--continue"}) {
			t.Fatalf("成员窗口未使用收件端绑定的项目、配置域和目标席: %v", got.Args)
		}
		assertIndependentSessionEnvironment(t, got.Env)
	}
	if err := a.run([]string{"__open-member", "static-analysis"}); err == nil || len(p.visible) != n+2 {
		t.Fatal("失效的父会话入口不能回退到本地重复创建窗口")
	}
}

// 本次故障来自 Commander 对已有成员重复使用普通开窗命令（含工作区信任），
// 不是用户显式换班；测试一直走到 pane 内真正传给 Claude 的参数，而不只检查开窗回执。
func TestOrdinaryMemberReopenNeverReplaysFirstTask(t *testing.T) {
	t.Setenv(memberWindowAddressEnv, memberWindowWeztermMux)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	config := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", config)
	if err := os.WriteFile(filepath.Join(config, ".claude.json"), []byte(`{"projects":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	root, _ := prepareTrustedMemberCase(t, "worker")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	for _, flags := range [][]string{{}, {"--trust-workspace"}} {
		args := append([]string{"__open-member", "worker"}, flags...)
		if err := a.run(args); err != nil {
			t.Fatal(err)
		}
		helper := p.visible[len(p.visible)-1]
		if err := a.run(helper.Args); err != nil {
			t.Fatal(err)
		}
		got := p.attached[len(p.attached)-1]
		if got.Dir != filepath.Join(root, ".steamai-vnext", "members", "worker") || !slices.Contains(got.Args, "--continue") || slices.Contains(got.Args, memberInitialPrompt) {
			t.Fatalf("普通重开把旧成员当成首次启动: %q", got.Args)
		}
	}
}

func TestReopenMemberContinuesWithoutSendingInitialTask(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("ANTHROPIC_MODEL", "configured-model")
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "1")
	configDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", configDir)
	t.Setenv(memberWindowAddressEnv, "")
	root, _ := prepareTrustedMemberCase(t, "worker")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	var receipt bytes.Buffer
	a.stdout = &receipt
	if err := a.run([]string{"__open-member", "--continue", "worker"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(receipt.String(), "开窗不代表找到了旧对话") {
		t.Fatalf("窗口请求成功不能报作历史已恢复：%s", &receipt)
	}
	if len(p.visible) != 1 {
		t.Fatalf("恢复成员应只打开一个窗口：%v", p.visible)
	}
	// pane 可能继承了其它配置域；恢复仍必须落到原成员和原来的历史域。
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	if err := a.run(p.visible[0].Args); err != nil {
		t.Fatal(err)
	}
	if len(p.attached) != 1 {
		t.Fatalf("恢复成员应只启动一次 Claude：%v", p.attached)
	}
	spec := p.attached[0]
	assertRoleLaunch(t, spec.Args, "sonnet", "default", []string{"--name", "worker", "--system-prompt-snapshot", "off", "--continue", "--add-dir", root})
	if spec.Dir != filepath.Join(root, ".steamai-vnext", "members", "worker") || !strings.Contains(strings.Join(spec.Env, "\n"), "CLAUDE_CONFIG_DIR="+configDir) {
		t.Fatal("续聊没有绑定原成员目录和原配置域")
	}
	assertIndependentSessionEnvironment(t, spec.Env)
}

func TestOpeningFourthMemberUsesProjectLimit(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv(memberWindowAddressEnv, "")
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root, "one", "two", "three", "four")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	for _, args := range [][]string{{"__open-member", "--new-session", "four"}, {"__open-member", "four"}} {
		if err := a.run(args); err != nil {
			t.Fatal(err)
		}
	}
	if len(p.visible) != 2 {
		t.Fatalf("成员开窗请求 = %d", len(p.visible))
	}
	for _, request := range p.visible {
		if err := a.run(request.Args); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, ".steamai-vnext", "CLAUDE.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tight := bytes.Replace(data, []byte("正式成员上限（执行+审查）：`4+1`"), []byte("正式成员上限（执行+审查）：`3+1`"), 1)
	if err := os.WriteFile(path, tight, 0644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	a.stdout = &out
	if err := a.run([]string{"check"}); err == nil || !strings.Contains(out.String(), "4+0 超过本项目上限 3+1") {
		t.Fatalf("只读检查未说明哪个项目上限被超过：%v\n%s", err, out.String())
	}
	// 超额只挡成员，不挡 Commander：能改名单的主会话必须进得来。
	opened := len(p.attached)
	if err := a.run([]string{"-c"}); err != nil || len(p.attached) != opened+1 {
		t.Fatalf("超额时 Commander 打不开: %v", err)
	}
	if prompt := p.attached[opened].Args[3]; !strings.Contains(prompt, "【暂不启动成员】active 正式成员 4+0 超过本项目上限 3+1") {
		t.Fatalf("Commander 启动提示没有带上超额说明: %q", prompt)
	}
	// 父端新请求与已经拿到命令的 pane 都必须按当前项目的额度重新检查。
	for _, args := range [][]string{{"__open-member", "four"}, {"__open-member", "--continue", "four"}, p.visible[1].Args} {
		if err := a.run(args); err == nil {
			t.Fatalf("超额团队仍可启动 %v", args)
		}
	}
	if len(p.visible) != 2 || len(p.attached) != opened+1 {
		t.Fatal("超额后仍发起了窗口或 Claude 调用")
	}
}

// 名单和成员目录由 Commander 维护，对不上时不再把整个项目判成不可用：Commander 照常打开并拿到
// 逐条说明；成员启动只受名单和人数约束，框架目录缺失也只是提示。
func TestTeamBookkeepingOpensCommanderAndOnlyGatesMembers(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root, "worker")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	var out bytes.Buffer
	a.stdout = &out
	markerPath := filepath.Join(root, ".steamai-vnext", "CLAUDE.md")
	marker, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}

	// 多出一个没登记的成员目录、少一个框架的空目录：照常打开，逐条点名。
	ghost := filepath.Join(root, ".steamai-vnext", "members", "ghost")
	if err := os.Mkdir(ghost, 0o755); err != nil {
		t.Fatal(err)
	}
	reviews := filepath.Join(root, ".steamai-vnext", "reviews")
	if err := os.Remove(reviews); err != nil {
		t.Fatal(err)
	}
	if err := a.run([]string{"-c"}); err != nil {
		t.Fatalf("名单和目录对不上时不该拒绝打开项目: %v", err)
	}
	prompt := p.attached[0].Args[3]
	for _, want := range []string{"members/ghost 没有登记在「当前团队」表", ".steamai-vnext/reviews"} {
		if !strings.Contains(prompt, want) || !strings.Contains(out.String(), want) {
			t.Fatalf("没有点名 %q\n提示: %q\n控制台: %s", want, prompt, out.String())
		}
	}
	if strings.Contains(prompt, "\n【暂不启动成员】") {
		t.Fatalf("成员目录对不上不该挡名单内的成员: %q", prompt)
	}
	if err := a.run([]string{"__open-member", "--continue", "ghost"}); err == nil || !strings.Contains(err.Error(), "ghost 没有登记") {
		t.Fatalf("未登记的目录不应被当成成员启动: %v", err)
	}
	if err := a.run([]string{"__open-member", "--continue", "worker"}); err != nil {
		t.Fatalf("名单内的成员被别的目录问题挡住: %v", err)
	}
	if state, _, err := inspectProject(root); err == nil || state != casePartial {
		t.Fatalf("需要完全核对的入口不应放过名单与目录不一致: %v", err)
	}
	if err := os.Mkdir(reviews, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(ghost); err != nil {
		t.Fatal(err)
	}

	// 名单行写错时人数算不准，所以不开成员；Commander 仍然照常打开，并拿到是哪一行。
	bad := strings.Replace(string(marker), "| worker | execution | active |", "| worker | execution | Active |", 1)
	if bad == string(marker) {
		t.Fatal("夹具里没有 worker 的 active 行")
	}
	if err := os.WriteFile(markerPath, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.run([]string{"__open-member", "--continue", "worker"}); err == nil || !strings.Contains(err.Error(), "worker）Durable state 应为 active") {
		t.Fatalf("名单行有错时不应开成员: %v", err)
	}
	opened := len(p.attached)
	if err := a.run(nil); err != nil || len(p.attached) != opened+1 {
		t.Fatalf("名单行写错时 Commander 打不开: %v", err)
	}
	if prompt := p.attached[opened].Args[3]; !strings.Contains(prompt, "\n【暂不启动成员】") || !strings.Contains(prompt, "worker）Durable state 应为 active") {
		t.Fatalf("启动提示没有指出是哪一行: %q", prompt)
	}

	// 改回来之后一切照旧。
	if err := os.WriteFile(markerPath, marker, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.run([]string{"check"}); err != nil {
		t.Fatalf("改回名单后检查仍不通过: %v", err)
	}
	if err := a.run([]string{"__open-member", "--continue", "worker"}); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidModelSettingsStopBeforeMemberTrustOrLaunch(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv(memberWindowAddressEnv, "")
	profile := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", profile)
	configPath := filepath.Join(profile, ".claude.json")
	const initial = `{"projects":{}}`
	if err := os.WriteFile(configPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	caseRoot, _ := prepareTrustedMemberCase(t, "worker")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, caseRoot, makeFakeExecutable(t, "claude.exe"))
	useProjectModels(t, caseRoot, casebootstrap.ProjectModelRow{Name: commanderSeat, Model: "haiku", Effort: "low"})
	trust := []string{"__open-member", "--trust-workspace", "worker"}
	for _, route := range []string{"", "fixture-parent-route"} {
		t.Setenv(memberWindowAddressEnv, route)
		if err := a.run(trust); !errors.Is(err, casebootstrap.ErrProjectModelRowMissing) {
			t.Fatalf("缺席时应在写信任前停止：%v", err)
		}
	}
	path := filepath.Join(caseRoot, casebootstrap.ProjectModelsRel)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"", "fixture-parent-route"} {
		t.Setenv(memberWindowAddressEnv, route)
		if err := a.run(trust); !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "steamai models --init") {
			t.Fatalf("缺表时应先提示初始化，不写信任：%v", err)
		}
	}
	if err := os.WriteFile(path, []byte("not a table"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"-c"}, trust} {
		if err := a.run(args); err == nil {
			t.Fatal("畸形模型表仍允许启动")
		}
	}
	data, err := os.ReadFile(configPath)
	if err != nil || string(data) != initial || len(p.visible) != 0 || len(p.attached) != 0 {
		t.Fatal("模型选择无效时修改了信任或启动了会话")
	}
}

func TestMemberLaunchOptions(t *testing.T) {
	for _, test := range []struct {
		args       []string
		trust, new bool
	}{
		{[]string{"worker"}, false, false},
		{[]string{"--trust-workspace", "worker"}, true, false},
		{[]string{"worker", "--continue"}, false, false},
		{[]string{"--new-session", "--trust-workspace", "worker"}, true, true},
	} {
		opts, err := memberLaunchOptions(test.args)
		if err != nil || opts != (memberLaunch{name: "worker", trustWorkspace: test.trust, newSession: test.new}) {
			t.Fatalf("%v: opts=%+v err=%v", test.args, opts, err)
		}
	}
	for _, args := range [][]string{
		nil, {"", "worker"}, {"--trust-workspace"}, {"--new-session"},
		{"--tier", "high", "worker"}, {"--model", "opus", "worker"},
		{"--trust-workspace", "--trust-workspace", "worker"}, {"worker", "--continue", "--continue"},
		{"--continue", "worker", "--new-session"}, {"--new-session", "--continue", "worker"}, {"worker", "--new-session", "--new-session"},
		{"--unknown", "worker"}, {"worker", "second"},
	} {
		if _, err := memberLaunchOptions(args); err == nil {
			t.Fatalf("invalid member options accepted: %v", args)
		}
	}
}

func assertRoleLaunch(t *testing.T, args []string, model, effort string, wantTail []string) {
	t.Helper()
	if effort != "default" {
		wantTail = append([]string{"--effort", effort}, wantTail...)
	}
	if len(args) < 4 || args[0] != "--model" || args[1] != model || args[2] != "--append-system-prompt" || !slices.Equal(args[4:], wantTail) {
		t.Fatalf("Claude 启动参数不符: %q", args)
	}
	for _, phrase := range []string{"已选值", "短子 agent 不入表", "继承本席模型和思考强度", "不传 model", "用户有更具体要求时优先"} {
		if !strings.Contains(args[3], phrase) {
			t.Fatalf("角色及子 agent 提示缺少 %q", phrase)
		}
	}
	for _, stale := range []string{"high=", "standard=", "model=sonnet", "opus / max", "recommendation-only"} {
		if strings.Contains(strings.Join(args, "\n"), stale) {
			t.Fatalf("启动请求带入旧分档或推荐值 %q", stale)
		}
	}
}

func assertIndependentSessionEnvironment(t *testing.T, env []string) {
	t.Helper()
	modelPreserved := false
	for _, item := range env {
		key, value, _ := strings.Cut(item, "=")
		switch strings.ToUpper(key) {
		case "CLAUDECODE", "CLAUDE_CODE_CHILD_SESSION", memberWindowAddressEnv:
			t.Fatalf("独立会话继承了父级会话标记：%s", key)
		case "ANTHROPIC_MODEL":
			modelPreserved = value == "configured-model"
		}
	}
	if !modelPreserved {
		t.Fatal("独立会话不得改变用户模型配置")
	}
}

func TestProjectEntrypointsRefuseMemberDirectory(t *testing.T) {
	cwd := filepath.Join(t.TempDir(), ".steamai-vnext", "members", "reader")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	p := &fakePlatform{supported: true, source: makeCanonicalSource(t)}
	a := testApp(t, p, cwd, makeFakeExecutable(t, "claude.exe"))
	for _, args := range [][]string{nil, {"-r"}, {"-c"}, {"check"}, {"models"}, {"models", "--init"}, {"upgrade"}, {"__fresh-preview"}, {"__fresh-apply", "--confirmation", "test"}, {"__archive-handoff"}} {
		if err := a.run(args); err == nil || !strings.Contains(err.Error(), "原项目根目录") {
			t.Errorf("成员目录误作独立项目 %v：%v", args, err)
		}
	}
	if entries, err := os.ReadDir(cwd); err != nil || len(entries) != 0 || len(p.attached) != 0 {
		t.Fatal("不应生成嵌套项目或启动第二个 Commander")
	}
}

func TestHistoryFlagsRejectExtraArgumentsBeforeLaunch(t *testing.T) {
	p := &fakePlatform{supported: true}
	a := testApp(t, p, t.TempDir(), makeFakeExecutable(t, "claude.exe"))
	for _, args := range [][]string{{"-r", "-c"}, {"--continue", "text"}, {"--resume", "other-project"}, {"-c", "--add-dir", "."}} {
		if err := a.run(args); err == nil || !strings.Contains(err.Error(), "不接受其他参数") {
			t.Fatalf("unexpected result for %v: %v", args, err)
		}
	}
	if len(p.attached) != 0 || len(p.visible) != 0 {
		t.Fatal("多余的参数不应启动会话")
	}
}

func TestCommandSurfaceRejectsControlPlaneCommands(t *testing.T) {
	p := &fakePlatform{supported: true}
	a := testApp(t, p, t.TempDir(), makeFakeExecutable(t, "claude.exe"))
	for _, command := range []string{"status", "task", "message", "session", "resume", "repair", "migrate", "sync", "contribute"} {
		if err := a.run([]string{command}); err == nil {
			t.Fatalf("control-plane command %q accepted", command)
		}
	}
	var output bytes.Buffer
	a.stdout = &output
	if err := a.run([]string{"--help"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "status") {
		t.Fatal("help exposed control-plane command")
	}
	for _, flag := range []string{"steamai -r", "--resume", "steamai -c", "--continue", "steamai models ", "steamai models --init"} {
		if !strings.Contains(output.String(), flag) {
			t.Errorf("帮助中缺少入口 %s", flag)
		}
	}
}

func TestWithoutEnvironmentIsCaseInsensitive(t *testing.T) {
	got := withoutEnvironment([]string{"Path=x", "ClaudeCode=nested", "KEEP=yes"}, "CLAUDECODE")
	if !reflect.DeepEqual(got, []string{"Path=x", "KEEP=yes"}) {
		t.Fatalf("environment = %#v", got)
	}
}

func testApp(t *testing.T, p platform, cwd, claude string) *app {
	t.Helper()
	t.Setenv(memberWindowAddressEnv, "") // 测试不能联系运行 go test 的真实会话。
	a := newApp(p, strings.NewReader(""), io.Discard, io.Discard, "test")
	a.cwd = func() (string, error) { return cwd, nil }
	a.lookPath = func(name string) (string, error) {
		if name == "claude.exe" {
			return claude, nil
		}
		return "", errors.New("not found")
	}
	a.executable = func() (string, error) { return makeFakeExecutable(t, "steamai.exe"), nil }
	a.validateSource = validateCanonicalSource
	return a
}

func testGit(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"git.exe", "git"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	t.Skip("git is required")
	return ""
}

func nativeTestGit(t *testing.T) string {
	t.Helper()
	git := testGit(t)
	if strings.EqualFold(filepath.Ext(git), ".exe") {
		return git
	}
	data, err := os.ReadFile(git)
	if err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "git.exe")
	if err := os.WriteFile(alias, data, 0o755); err != nil {
		t.Fatal(err)
	}
	return alias
}

func makeCanonicalSource(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".claude", "skills", "steamai"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+canonicalModule+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude", "skills", "steamai", "SKILL.md"), []byte("# Skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git := testGit(t)
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"config", "user.name", "STeamAI fixture"},
		{"config", "user.email", "fixture@example.invalid"},
		{"add", "--", "go.mod", ".claude/skills/steamai/SKILL.md"},
		{"commit", "--quiet", "-m", "fixture"},
	} {
		cmd := exec.Command(git, args...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, strings.TrimSpace(string(output)))
		}
	}
	return root
}

func makeFakeExecutable(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("fixture executable"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
