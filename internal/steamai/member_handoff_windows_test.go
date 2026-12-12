//go:build windows

package steamai

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/shuiyu486/STeamAI/internal/steamai/casebootstrap"
)

// 真子进程从 RunAttached 提供的环境取回执；父进程模拟持有不同配置域的 mux server。
func TestMemberHandoffUsesChildConfig(t *testing.T) {
	const child = "STEAMAI_TEST_MEMBER_HANDOFF_CHILD"
	if mode := os.Getenv(child); mode != "" {
		if mode == "console" || mode == "commander" {
			if inMemberHandoffSession() != (mode == "console") || validHandoffReceipt(os.Getenv(memberHandoffEnv)) {
				t.Fatalf("%s 的成员标记或换班回执不正确", mode)
			}
			return
		}
		dir, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		receipt, err := prepareMemberHandoff(dir)
		if err != nil {
			t.Fatal(err)
		}
		got, err := handoffReceiptPane(receipt)
		if err != nil || got != 17 {
			t.Fatalf("pane=%d, err=%v", got, err)
		}
		return
	}
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	t.Setenv(weztermPaneEnv, "4")
	t.Setenv(weztermSocketEnv, "server-mux")
	// 非 mux 成员也不能代办 Commander 的归档；Commander 不继承任何父成员的标记。
	for _, role := range []string{"console", "commander"} {
		env := withoutEnvironment(os.Environ(), weztermPaneEnv, weztermSocketEnv, child, memberHandoffEnv)
		env = append(env, child+"="+role, memberHandoffEnv+"="+strings.Repeat("a", 40))
		spec := processSpec{Path: os.Args[0], Args: []string{"-test.run=^TestMemberHandoffUsesChildConfig$"}, Dir: t.TempDir(), Env: env, FormalMember: role == "console"}
		if err := (nativePlatform{}).RunAttached(spec, nil, os.Stdout, os.Stderr); err != nil {
			t.Fatal(err)
		}
	}
	for _, domain := range []string{"", t.TempDir()} {
		env := withoutEnvironment(os.Environ(), "CLAUDE_CONFIG_DIR", weztermPaneEnv, weztermSocketEnv, child)
		env = append(env, child+"=1", weztermPaneEnv+"=17", weztermSocketEnv+"=member-mux")
		if domain != "" {
			env = append(env, "CLAUDE_CONFIG_DIR="+domain)
		}
		spec := processSpec{Path: os.Args[0], Args: []string{"-test.run=^TestMemberHandoffUsesChildConfig$"}, Dir: t.TempDir(), Env: env, FormalMember: true}
		if err := (nativePlatform{}).RunAttached(spec, nil, os.Stdout, os.Stderr); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRetireMemberChecksOriginalTabAndDirectory(t *testing.T) {
	const source = `{"window_id":1,"tab_id":3,"pane_id":4}`
	const target = `{"window_id":1,"tab_id":5,"pane_id":17}`
	const both = `[` + source + `,` + target + `]`
	const finished = `[` + source + `]`
	for _, tc := range []struct {
		name, before, after string
		busy, signalled, ok bool
		cleared             bool // 目录被占，但标签消失后很快放开：这是正常的退出时序，应当等。
	}{
		{"normal", both, finished, false, true, true, false},
		{"old pane absent", finished, finished, false, false, false, false},
		{"old in another window", strings.Replace(both, target, strings.Replace(target, `"window_id":1`, `"window_id":2`, 1), 1), finished, false, false, false, false},
		{"ambiguous commander", `[` + source + `,` + source + `,` + target + `]`, finished, false, false, false, false},
		{"ambiguous old pane", `[` + source + `,` + target + `,` + target + `]`, finished, false, false, false, false},
		{"split old tab", `[` + source + `,` + target + `,{"window_id":1,"tab_id":5,"pane_id":9}]`, finished, false, false, false, false},
		{"observation lost", both, `{}`, false, true, false, false},
		{"directory freed shortly after tab closed", both, finished, true, true, true, true},
		{"other writer still owns directory", both, finished, true, true, false, false},
		{"terminal kept old pane", both, both, false, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearWeztermEnvironment(t)
			cli := installRunningWeztermCLI(t)
			t.Setenv(weztermSocketEnv, "fixture-mux")
			t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
			root := t.TempDir()
			dir := filepath.Join(root, ".steamai-vnext", "members", "worker")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			slot, err := memberHandoffSlot(dir)
			if err != nil {
				t.Fatal(err)
			}
			lease, release, err := newMemberHandoff(slot, "17")
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			t.Setenv(weztermPaneEnv, "17")
			t.Setenv(memberHandoffEnv, lease.receipt)
			if _, err := prepareMemberHandoff(dir); err != nil {
				t.Fatal(err)
			}
			if tc.busy {
				p, err := syscall.UTF16PtrFromString(dir)
				if err != nil {
					t.Fatal(err)
				}
				h, err := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
				if err != nil {
					t.Fatal(err)
				}
				release := sync.OnceFunc(func() { _ = syscall.CloseHandle(h) })
				defer release()
				if tc.cleared {
					time.AfterFunc(300*time.Millisecond, release)
				} else {
					memberDirFreeWait = 250 * time.Millisecond
					t.Cleanup(func() { memberDirFreeWait = 5 * time.Second })
				}
			}
			t.Setenv(weztermPaneEnv, "4")
			t.Setenv(memberHandoffEnv, "")
			installWeztermCLIFake(t, func(i int, call weztermCLICall) (string, string, error) {
				if call.cliPath != cli || !slices.Equal(call.args, []string{"cli", "--no-auto-start", "list", "--format", "json"}) {
					t.Fatalf("unexpected mux call %v", call.args)
				}
				if i == 0 {
					return tc.before, "", nil
				}
				return tc.after, "", nil
			})
			err = retireMemberForHandoff(root, "worker", lease.receipt)
			if (err == nil) != tc.ok {
				t.Fatalf("retire: %v", err)
			}
			if tc.busy && !tc.cleared && (!strings.Contains(fmt.Sprint(err), "仍被占用") || !strings.Contains(fmt.Sprint(err), "换班中断")) {
				t.Fatalf("目录一直被占时应给出自检指引: %v", err)
			}
			state, err := syscall.WaitForSingleObject(lease.retire, 0)
			if err != nil || (state == syscall.WAIT_OBJECT_0) != tc.signalled {
				t.Fatalf("retire event=%d, err=%v", state, err)
			}
		})
	}
}

// 关旧的结果只属于这次换班，不得改变以后普通重开的语义。
func TestMemberHandoffKeepsLaunchModesDistinct(t *testing.T) {
	t.Run("新标签收到接班入口", func(t *testing.T) { checkMemberHandoffLaunch(t, nil) })
	t.Run("开窗失败不补发", func(t *testing.T) { checkMemberHandoffLaunch(t, errors.New("fixture: window not opened")) })
}

func checkMemberHandoffLaunch(t *testing.T, launchErr error) {
	t.Helper()
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	root, dir := prepareTrustedMemberCase(t, "worker")
	p := &fakePlatform{supported: true, visibleErr: launchErr}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	var output bytes.Buffer
	a.stdout = &output
	clearWeztermEnvironment(t)
	installRunningWeztermCLI(t)
	t.Setenv(weztermSocketEnv, "fixture-mux")
	slot, err := memberHandoffSlot(dir)
	if err != nil {
		t.Fatal(err)
	}
	lease, release, err := newMemberHandoff(slot, "17")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	t.Setenv(weztermPaneEnv, "17")
	t.Setenv(memberHandoffEnv, lease.receipt)
	receipt, err := prepareMemberHandoff(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(memberHandoffEnv, "")
	t.Setenv(weztermPaneEnv, "4")
	const commander = `{"window_id":1,"tab_id":3,"pane_id":4}`
	commanderRow := casebootstrap.ProjectModelRow{Name: commanderSeat, Model: "opus", Effort: "high"}
	worker := casebootstrap.ProjectModelRow{Name: "worker", Model: "haiku", Effort: "low", Recommendation: "opus / max", Reason: "recommendation-only"}
	useProjectModels(t, root, commanderRow) // 漏了这席，连关闭动作的第一步都不应尝试。
	calls := installWeztermCLIFake(t, func(i int, call weztermCLICall) (string, string, error) {
		if i == 0 {
			// 已经开始核验旧标签，本次接班选值应已冻结。用户的新值只用于下次启动。
			updated := worker
			updated.Model, updated.Effort = "opus", "max"
			useProjectModels(t, root, commanderRow, updated)
			return `[` + commander + `,{"window_id":1,"tab_id":5,"pane_id":17}]`, "", nil
		}
		if state, e := syscall.WaitForSingleObject(lease.retire, 0); e != nil || state != syscall.WAIT_OBJECT_0 {
			t.Fatalf("未收到旧成员的退出信号: %d, %v", state, e)
		}
		return `[` + commander + `]`, "", nil
	})
	handoff := []string{"__handoff-member", "--ready", receipt, "worker"}
	if err := a.run(handoff); !errors.Is(err, casebootstrap.ErrProjectModelRowMissing) || len(*calls)+len(p.visible) != 0 {
		t.Fatalf("缺本席选择时不应开始关旧或开新: %v", err)
	}
	if err := os.Remove(filepath.Join(root, casebootstrap.ProjectModelsRel)); err != nil {
		t.Fatal(err)
	}
	if err := a.run(handoff); !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "steamai models --init") || len(*calls)+len(p.visible) != 0 {
		t.Fatalf("缺表时应提示初始化，不得尝试关旧或开新: %v", err)
	}
	if state, err := syscall.WaitForSingleObject(lease.retire, 0); err != nil || state == syscall.WAIT_OBJECT_0 {
		t.Fatalf("本席无法启动时误发退出信号: %v, %v", state, err)
	}
	if err := casebootstrap.InitProjectModels(root, []casebootstrap.ProjectModelRow{commanderRow, worker}); err != nil {
		t.Fatal(err)
	}
	err = a.run(handoff)
	if len(*calls) != 2 || len(p.visible) != 1 || !slices.Contains(p.visible[0].Args, memberHandoffMode) || len(p.attached) != 0 {
		t.Fatalf("换班应只请求一次新会话: cli=%d, visible=%v, attached=%v", len(*calls), p.visible, p.attached)
	}
	release()
	if launchErr == nil {
		if err != nil || !strings.Contains(output.String(), "核对新会话接手断点后再报换班完成") {
			t.Fatalf("未准确报告换班进展: %v, %q", err, output.String())
		}
		if err := a.run(p.visible[0].Args); err != nil {
			t.Fatal(err)
		}
		got := p.attached[0]
		assertRoleLaunch(t, got.Args, "haiku", "low", []string{"--name", "worker", memberHandoffPrompt, "--add-dir", root})
		if got.Dir != dir || !slices.Contains(got.Args, memberHandoffPrompt) || !strings.Contains(memberHandoffPrompt, "不是首次建员") || !strings.Contains(memberHandoffPrompt, memberHandoffGuide) || slices.Contains(got.Args, "--continue") || slices.Contains(got.Args, memberInitialPrompt) || slices.Contains(got.Args, memberHandoffMode) {
			t.Fatalf("接班者未从原目录收到独立的接班提示：%q, %q", got.Dir, got.Args)
		}
	} else if !errors.Is(err, launchErr) || !strings.Contains(err.Error(), "旧成员已退出，新标签未确认打开") || output.Len() != 0 {
		t.Fatalf("开窗失败却没有如实报告: %v, %q", err, output.String())
	}
	p.visibleErr = nil
	for _, tc := range []struct {
		args  []string
		fresh bool
	}{
		{[]string{"__open-member", "worker"}, false},
		{[]string{"__open-member", "--new-session", "worker"}, true},
	} {
		if err := a.run(tc.args); err != nil {
			t.Fatal(err)
		}
		if err := a.run(p.visible[len(p.visible)-1].Args); err != nil {
			t.Fatal(err)
		}
		got := p.attached[len(p.attached)-1]
		if got.Dir != dir || slices.Contains(got.Args, "--continue") == tc.fresh || slices.Contains(got.Args, memberInitialPrompt) != tc.fresh || slices.Contains(got.Args, memberHandoffPrompt) {
			t.Fatalf("%q 的实际 Claude 请求与指定模式不符: %q, %q", tc.args, got.Dir, got.Args)
		}
	}
}

func TestMemberHandoffRequiresPreparedExactLaunch(t *testing.T) {
	dir, other := t.TempDir(), t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv(weztermSocketEnv, "fixture-mux")
	slot, err := memberHandoffSlot(dir)
	if err != nil {
		t.Fatal(err)
	}
	lease, closeLease, err := newMemberHandoff(slot, "17")
	if err != nil {
		t.Fatal(err)
	}
	defer closeLease()
	if _, closeSecond, err := newMemberHandoff(slot, "18"); err == nil {
		closeSecond()
		t.Fatal("second live writer accepted for same member")
	}
	t.Setenv(weztermPaneEnv, "4")
	if err := signalMemberHandoff(slot, lease.receipt); err == nil {
		t.Fatal("Commander retired a member before its acknowledgment")
	}
	t.Setenv(memberHandoffEnv, lease.receipt)
	if _, err := prepareMemberHandoff(dir); err == nil {
		t.Fatal("a different pane acknowledged the receipt")
	}
	t.Setenv(weztermPaneEnv, "17")
	if _, err := prepareMemberHandoff(other); err == nil {
		t.Fatal("a different cwd acknowledged for this member")
	}
	got, err := prepareMemberHandoff(dir)
	if err != nil || got != lease.receipt {
		t.Fatalf("receipt = %q, %v", got, err)
	}
	if err := signalMemberHandoff(slot, got); err == nil {
		t.Fatal("member could retire its own active pane through the Commander path")
	}
	t.Setenv(weztermPaneEnv, "4")
	if err := signalMemberHandoff(slot, strings.Repeat("a", 40)); err == nil {
		t.Fatal("different launch accepted")
	}
	for _, override := range []struct{ k, v string }{{"CLAUDE_CONFIG_DIR", filepath.Join(other, "config")}, {weztermSocketEnv, "other-mux"}} {
		t.Run(override.k, func(t *testing.T) {
			t.Setenv(override.k, override.v)
			wrong, e := memberHandoffSlot(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e := signalMemberHandoff(wrong, got); e == nil {
				t.Fatal("foreign launcher scope accepted")
			}
		})
	}
	wrong, err := memberHandoffSlot(other)
	if err != nil {
		t.Fatal(err)
	}
	if err := signalMemberHandoff(wrong, got); err == nil {
		t.Fatal("another target accepted the receipt")
	}
	if state, _ := syscall.WaitForSingleObject(lease.retire, 0); state != syscall.WAIT_TIMEOUT {
		t.Fatal("negative check signalled the old writer")
	}
	if err := signalMemberHandoff(slot, got); err != nil {
		t.Fatal(err)
	}
	if state, _ := syscall.WaitForSingleObject(lease.retire, 0); state != syscall.WAIT_OBJECT_0 {
		t.Fatal("target launcher did not receive its retirement")
	}
	if err := signalMemberHandoff(slot, got); err == nil {
		t.Fatal("replayed retirement accepted")
	}
	closeLease()
	next, closeNext, err := newMemberHandoff(slot, "21")
	if err != nil {
		t.Fatal(err)
	}
	defer closeNext()
	if err := signalMemberHandoff(slot, got); err == nil {
		t.Fatal("stale receipt accepted by replacement")
	}
	if state, _ := syscall.WaitForSingleObject(next.retire, 0); state != syscall.WAIT_TIMEOUT {
		t.Fatal("replacement received old retirement")
	}
}
