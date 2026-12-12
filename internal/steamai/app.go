package steamai

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/shuiyu486/STeamAI/internal/steamai/casebootstrap"
	"github.com/shuiyu486/STeamAI/internal/steamai/learningbatch"
)

const canonicalModule = "github.com/shuiyu486/STeamAI"

var (
	errUnsupportedPlatform      = errors.New("STeamAI 原生入口当前只支持 Windows 10/11 x64")
	errPartialCase              = errors.New("当前目录包含不完整或冲突的 STeamAI 状态")
	errCommanderRunning         = errors.New("当前项目的 Commander 锁仍被占用。原窗口还在请切回；若已退出，请核实旧版遗留的后台进程。未启动第二个 Commander")
	errCanonicalMutationRunning = errors.New("canonical checkout 正用于另一项更新或 learning apply；请稍后重试")
	memberNamePattern           = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	gitIdentityPattern          = regexp.MustCompile(`^[0-9a-f]{40,64}$`)
	sha256Pattern               = regexp.MustCompile(`^[0-9a-f]{64}$`)
	windowsReservedNames        = map[string]struct{}{
		"con": {}, "prn": {}, "aux": {}, "nul": {},
		"com1": {}, "com2": {}, "com3": {}, "com4": {}, "com5": {}, "com6": {}, "com7": {}, "com8": {}, "com9": {},
		"lpt1": {}, "lpt2": {}, "lpt3": {}, "lpt4": {}, "lpt5": {}, "lpt6": {}, "lpt7": {}, "lpt8": {}, "lpt9": {},
	}
)

const (
	memberFiles        = "读取当前目录 CLAUDE.md 与项目规则 ../../CLAUDE.md。"
	memberHandoffGuide = "接班入口：../../../.claude/skills/steamai/SKILL.md 的「现有项目：接班与换班」。"
	memberInitialTask  = memberFiles + "接替旧班时，核对本成员断点并回报；首次建员按本单办理。"
	memberHandoffTask  = "这是原成员的接班，不是首次建员。" + memberFiles + "找到本席获准的断点并回报；找不到就说明缺口，换班不解除暂停。"
	// 仅供关旧成功后的内部标签启动，不是 __open-member 或窗口管道的选项。
	memberHandoffMode = "--after-handoff"
	// 只指向该项目自己的文件，不把某一版分工规则或批量上限写进启动器；成员提示末尾「回报用跨会话消息」
	// 这一句是唯一例外：成员只打印在自己终端时没有任何人收得到，它与项目规则的版本无关。
	commanderRoleHint  = "本会话是 Commander。项目建成后，接班、续聊、压缩、遇阻、交卷或准备等待，或就同一细节连续多轮、答完一轮时，读 .steamai-vnext/CLAUDE.md 的协作章程和交接，核对尚未派出的交付。子 agent 按本项目约定使用。"
	commanderSkillHint = "开发分工或改派前读本项目 .claude/skills/steamai/SKILL.md 首节，已读且未变不重读；排障前的分工、采信成员结论前的核验及开发前的复用判断也见该页。"
	memberRoleHint     = "本会话是正式成员。上下文压缩或续聊后动手前，按 ./CLAUDE.md 核对当前任务，子 agent 约定见 ../../CLAUDE.md 的协作章程。"
	memberPolicyHint   = "多人开发的协作边界和新做功能前的复用判断见 ../../pack-snapshot/common/policies/agent-team.md。"
	memberReportHint   = "回报用跨会话消息发给收件人，只输出在本终端不算回报。"
)

type caseState uint8

const (
	caseFresh caseState = iota
	caseCurrent
	casePartial
)

const (
	memberWindowAddressEnv = "STEAMAI_MEMBER_WINDOW_PIPE"
	memberWindowWeztermMux = "wezterm-mux" // 只能由既有 mux 开标签，不是管道地址。
)

// 窗口请求只指定本项目的成员和启动方式；模型、强度、命令、目录、配置域与信任均不能由请求指定。
type memberWindowRequest struct {
	CaseID     string `json:"caseId"`
	Name       string `json:"name"`
	Continue   bool   `json:"continue,omitempty"`
	NewSession bool   `json:"newSession,omitempty"`
}

type processSpec struct {
	Path string
	Args []string
	Dir  string
	Env  []string
	// 只有直属 Commander 获得不可继承的锁副本。
	CommanderLock    uintptr
	OpenMemberWindow func(memberWindowRequest) error
	FormalMember     bool // 仅本次正式成员的启动器接收换班回执。
}

type commanderLease struct {
	handle  uintptr
	release func()
}

type updateInstall struct {
	Source               string
	StagedSource         string
	ReplaceSource        bool
	Executable           string
	ExecutableSHA256     string
	Version              string
	ExpectedHead         string
	ExpectedStatus       string
	ExpectedRefs         string
	ExpectedStagedHead   string
	ExpectedStagedStatus string
	ExpectedStagedRefs   string
}

type updateResult struct {
	CleanupPath          string
	PreserveStagedSource bool
}

type uninstallResult struct {
	Source          string
	CleanupDeferred bool
	CleanupHelper   string
}

type platform interface {
	Supported() bool
	CanonicalSource() (string, error)
	ActiveExecutable() (string, error)
	Install(executable, source, version string) error
	ActivateUpdate(updateInstall) (updateResult, error)
	Uninstall(currentExecutable string) (uninstallResult, error)
	CaseIdentity(path string) (string, error)
	AcquireCommander(name string) (commanderLease, error)
	AcquireCanonicalMutation(name string) (commanderLease, error)
	RunAttached(processSpec, io.Reader, io.Writer, io.Writer) error
	OpenVisible(processSpec) error
}

type app struct {
	platform       platform
	stdin          io.Reader
	stdout         io.Writer
	stderr         io.Writer
	version        string
	cwd            func() (string, error)
	executable     func() (string, error)
	lookPath       func(string) (string, error)
	validateSource func(string) error
	upgradeConsole func(io.Reader, io.Writer) bool
}

func Main(args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	a := newApp(nativePlatform{}, stdin, stdout, stderr, version)
	if err := a.run(args); err != nil {
		fmt.Fprintln(stderr, "steamai:", err)
		return 1
	}
	return 0
}

func newApp(p platform, stdin io.Reader, stdout, stderr io.Writer, version string) *app {
	a := &app{
		platform:       p,
		stdin:          stdin,
		stdout:         stdout,
		stderr:         stderr,
		version:        version,
		cwd:            os.Getwd,
		executable:     os.Executable,
		lookPath:       exec.LookPath,
		upgradeConsole: isUpgradeConsole,
	}
	a.validateSource = func(source string) error {
		if err := validateCanonicalSource(source); err != nil {
			return err
		}
		git, err := a.resolveNativeExecutable("git.exe")
		if err != nil {
			return fmt.Errorf("找不到原生 Git: %w", err)
		}
		return validateCanonicalGitSource(git, source)
	}
	return a
}

func (a *app) run(args []string) error {
	if !a.platform.Supported() {
		return errUnsupportedPlatform
	}
	if len(args) == 0 {
		return a.openCommander("/steamai")
	}
	switch args[0] {
	case "-r", "--resume", "-c", "--continue":
		if len(args) != 1 {
			return fmt.Errorf("%s 不接受其他参数；用 steamai -r 选择历史对话，或用 steamai -c 继续最近的对话", args[0])
		}
		if args[0] == "-r" || args[0] == "--resume" {
			return a.openCommander("--resume")
		}
		return a.openCommander("--continue")
	case "help", "--help", "-h":
		fmt.Fprint(a.stdout, usageText)
		return nil
	case "version", "--version", "-v":
		fmt.Fprintln(a.stdout, a.version)
		return nil
	case "check":
		return a.checkProject(args[1:])
	case "upgrade":
		return a.upgradeProject(args[1:])
	case "setup":
		return a.setup(args[1:])
	case "update":
		return a.update(args[1:])
	case "uninstall":
		return a.uninstall(args[1:])
	case "__uninstall-cleanup":
		if len(args) < 5 {
			return errors.New("内部 uninstall cleanup 参数无效")
		}
		return runUninstallCleanup(args[1:])
	case "__fresh-preview":
		if len(args) != 1 {
			return errors.New("内部 Fresh preview 参数无效")
		}
		return a.freshPreview()
	case "__fresh-apply":
		return a.freshApply(args[1:])
	case "__learning-batch-preview":
		if len(args) != 1 {
			return errors.New("内部 learning batch preview 参数无效")
		}
		return a.learningBatchPreview()
	case "__learning-batch-apply":
		return a.learningBatchApply(args[1:])
	case "__evaluation-suite-prepare":
		if len(args) != 1 {
			return errors.New("内部 evaluation suite prepare 参数无效")
		}
		return a.evaluationSuitePrepare()
	case "__evaluation-run":
		if len(args) != 1 {
			return errors.New("内部 evaluation run 参数无效")
		}
		return a.evaluationRun()
	case "__evaluation-suite-finalize":
		if len(args) != 1 {
			return errors.New("内部 evaluation suite finalize 参数无效")
		}
		return a.evaluationSuiteFinalize()
	case "models":
		return a.modelsCommand(args[1:])
	case "__open-member":
		opts, err := memberLaunchOptions(args[1:])
		if err != nil {
			return err
		}
		if err := a.openMember(opts); err != nil {
			return err
		}
		if !opts.newSession {
			fmt.Fprintf(a.stdout, "已请求在成员 %s 的原目录续聊；开窗不代表找到了旧对话。请先核对原断点，不要重发首次任务或结果未知的操作。\n", opts.name)
		}
		return nil
	case "__handoff-ready":
		if len(args) != 1 {
			return errors.New("交接回执只从旧成员自己的目录取得，不接受目标参数")
		}
		dir, err := a.cwd()
		if err != nil {
			return err
		}
		receipt, err := prepareMemberHandoff(dir)
		if err == nil {
			fmt.Fprintln(a.stdout, receipt)
			// 回执之后是工具量出的实量：Commander 和接班成员不必采信自报的数字。
			fmt.Fprint(a.stdout, handoffDocReport(dir))
		}
		return err
	case "__archive-handoff":
		if len(args) != 1 {
			return errors.New("交接归档只从项目根运行，不接受参数")
		}
		return a.archiveHandoff()
	case "__handoff-member":
		return a.handoffMember(args[1:])
	case "__member-session":
		return a.memberSession(args[1:])
	default:
		return fmt.Errorf("未知命令 %q；运行 steamai --help 查看支持的入口", args[0])
	}
}

const usageText = `STeamAI Windows 原生入口

用法：
  steamai                         在当前项目打开新的 Commander 对话；有框架更新时可选择采用
  steamai -r                      选择历史对话（--resume）
  steamai -c                      继续当前目录最近一次对话（--continue）
  steamai -h                      查看命令用法（--help）
  steamai models                  只读查看本项目每席的已选模型、强度、推荐和表的位置
  steamai models --init           为尚无模型表的旧项目建立起始表；不会覆盖或改本机配置
  steamai check                   只检查当前目录的项目框架是否完整
  steamai upgrade                 预览此项目采用本机框架的差异，不改项目
  steamai upgrade --apply ID      只应用刚刚预览并确认的更新
  steamai setup [--source PATH]   安装并绑定 canonical STeamAI checkout
  steamai update                  更新到最新正式版 exe 与 canonical checkout
  steamai uninstall               卸载入口并保留 checkout 与 case
  steamai --version               显示版本
`

func (a *app) freshPreview() error {
	git, source, caseRoot, facts, err := a.freshInputs()
	if err != nil {
		return err
	}
	preview, err := casebootstrap.BuildPreview(git, source, caseRoot, facts)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(a.stdout, preview.HumanPreview)
	return err
}

func (a *app) freshApply(args []string) error {
	if len(args) != 2 || args[0] != "--confirmation" || strings.TrimSpace(args[1]) == "" {
		return errors.New("内部 Fresh apply 参数无效")
	}
	git, source, caseRoot, facts, err := a.freshInputs()
	if err != nil {
		return err
	}
	preview, err := casebootstrap.Apply(git, source, caseRoot, facts, args[1])
	if err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "STeamAI case 已创建：%s\n", preview.Identity)
	return nil
}

func (a *app) learningBatchPreview() error {
	git, source, caseRoot, request, err := a.learningBatchInputs()
	if err != nil {
		return err
	}
	preview, err := learningbatch.BuildPreview(git, source, caseRoot, request)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(a.stdout, preview.HumanPreview)
	return err
}

func (a *app) learningBatchApply(args []string) error {
	if len(args) != 2 || args[0] != "--confirmation" || strings.TrimSpace(args[1]) == "" {
		return errors.New("内部 learning batch apply 参数无效")
	}
	git, source, caseRoot, request, err := a.learningBatchInputs()
	if err != nil {
		return err
	}
	lease, err := a.acquireCanonicalMutation(source)
	if err != nil {
		return err
	}
	defer lease.release()
	preview, err := learningbatch.Apply(git, source, caseRoot, request, args[1])
	if err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "STeamAI learning batch 已应用到本机 canonical working tree：%s\n", preview.Identity)
	return nil
}

func (a *app) learningBatchInputs() (git, source, caseRoot string, request learningbatch.Request, err error) {
	caseRoot, err = a.cwd()
	if err != nil {
		return "", "", "", request, err
	}
	caseRoot, err = filepath.Abs(caseRoot)
	if err != nil {
		return "", "", "", request, err
	}
	state, err := inspectCase(caseRoot)
	if err != nil {
		return "", "", "", request, err
	}
	if state != caseCurrent {
		return "", "", "", request, errPartialCase
	}
	source, err = a.platform.CanonicalSource()
	if err != nil {
		return "", "", "", request, fmt.Errorf("尚未完成 STeamAI setup: %w", err)
	}
	if err = a.validateSource(source); err != nil {
		return "", "", "", request, err
	}
	git, err = a.resolveNativeExecutable("git.exe")
	if err != nil {
		return "", "", "", request, fmt.Errorf("找不到原生 Git: %w", err)
	}
	request, err = learningbatch.DecodeRequest(a.stdin)
	return git, source, caseRoot, request, err
}

func (a *app) freshInputs() (git, source, caseRoot string, facts casebootstrap.Facts, err error) {
	caseRoot, err = a.projectRoot()
	if err != nil {
		return "", "", "", facts, err
	}
	state, err := inspectCase(caseRoot)
	if err != nil {
		return "", "", "", facts, err
	}
	if state != caseFresh {
		return "", "", "", facts, errPartialCase
	}
	source, err = a.platform.CanonicalSource()
	if err != nil {
		return "", "", "", facts, fmt.Errorf("尚未完成 STeamAI setup: %w", err)
	}
	if err = a.validateSource(source); err != nil {
		return "", "", "", facts, err
	}
	if err = rejectCaseInsideSource(caseRoot, source); err != nil {
		return "", "", "", facts, err
	}
	git, err = a.resolveNativeExecutable("git.exe")
	if err != nil {
		return "", "", "", facts, fmt.Errorf("找不到原生 Git: %w", err)
	}
	facts, err = casebootstrap.DecodeFacts(a.stdin)
	return git, source, caseRoot, facts, err
}

func (a *app) openCommander(entry string) error {
	caseRoot, err := a.projectRoot()
	if err != nil {
		return err
	}
	identity, err := a.platform.CaseIdentity(caseRoot)
	if err != nil {
		return fmt.Errorf("读取 case 物理身份: %w", err)
	}
	lease, err := a.platform.AcquireCommander(commanderMutexName(identity))
	if err != nil {
		if errors.Is(err, errCommanderRunning) {
			return err
		}
		return fmt.Errorf("建立 Commander 单实例保护: %w", err)
	}
	defer lease.release()
	state, current, notes, err := inspectLaunch(caseRoot)
	if err != nil {
		return err
	}
	choice := launchModel{casebootstrap.DefaultProjectModel, casebootstrap.DefaultProjectEffort}
	if state == caseCurrent {
		// 没有可用的 Commander 席位，不能先让用户更新框架再报无法启动。
		choice, err = resolveLaunchModel(caseRoot, commanderSeat)
		if err != nil {
			return err
		}
	}
	claude, err := a.resolveNativeExecutable("claude.exe")
	if err != nil {
		return fmt.Errorf("找不到原生 Claude Code: %w", err)
	}
	unverified := inspectRuleNotes(notes)
	hint := commanderRoleHint
	if !unverified.skill {
		hint += commanderSkillHint
	}
	if state == caseCurrent && entry == "/steamai" {
		hint += " 本次从已建项目开新上下文，不是续聊。"
		if unverified.skill {
			entry = "核对 .steamai-vnext/CLAUDE.md 的交接和启动检查结果，报告能确认的现状和缺口，不重放未明动作。"
		} else {
			hint += "接班入口在本项目 .claude/skills/steamai/SKILL.md 的「现有项目：接班与换班」。"
		}
	}
	hint += unverified.warning()
	if len(notes) > 0 {
		hint += launchNotesHint(notes)
	}
	var sizes []casebootstrap.DocSize
	if state == caseCurrent {
		sizes = casebootstrap.DocSizes(caseRoot, current.Roster)
		hint += docSizeHint(sizes)
	}
	var source string
	if state == caseFresh {
		source, err = a.platform.CanonicalSource()
		if err != nil {
			return fmt.Errorf("尚未完成 STeamAI setup: %w", err)
		}
		if err := rejectCaseInsideSource(caseRoot, source); err != nil {
			return err
		}
		if err := a.validateSource(source); err != nil {
			return err
		}
	} else if len(notes) > 0 {
		// 有待处理问题时项目照常打开。框架更新要求完全核对通过，所以这次不比较、不提问。
		if err := reportLaunchNotes(a.stdout, notes); err != nil {
			return err
		}
	} else if a.upgradeConsole(a.stdin, a.stdout) {
		if err := a.offerProjectUpgrade(caseRoot, identity, current.Roster); err != nil {
			return err
		}
		// 用户可以在预览期间编辑表；本次启动不能沿用提示前的选择。
		choice, err = resolveLaunchModel(caseRoot, commanderSeat)
		if err != nil {
			return err
		}
	}
	if err := reportDocSizes(a.stdout, sizes); err != nil {
		return err
	}
	args := choice.claudeArgs(hint)
	if entry == "--continue" || entry == "--resume" {
		args = append(args, "--system-prompt-snapshot", "off")
	}
	args = append(args, entry)
	if state == caseFresh {
		args = append(args, "--add-dir", source)
	}
	return a.platform.RunAttached(processSpec{
		Path:             claude,
		Args:             args,
		Dir:              caseRoot,
		Env:              withoutEnvironment(os.Environ(), "CLAUDECODE", "CLAUDE_CODE_CHILD_SESSION", memberWindowAddressEnv),
		CommanderLock:    lease.handle,
		OpenMemberWindow: a.memberWindowOpener(caseRoot, identity, os.Getenv("CLAUDE_CONFIG_DIR")),
	}, a.stdin, a.stdout, a.stderr)
}

type unverifiedRules struct{ skill, pack bool }

func inspectRuleNotes(notes []casebootstrap.LaunchNote) unverifiedRules {
	var bad unverifiedRules
	for _, note := range notes {
		bad.skill = bad.skill || note.UnverifiedSkill
		bad.pack = bad.pack || note.UnverifiedPack
	}
	return bad
}

func (bad unverifiedRules) warning() string {
	var text string
	if bad.skill {
		text += "不采信项目 skill 和合同。"
	}
	if bad.pack {
		text += "不采信固定包（含 common 协作规则）。"
	}
	if text == "" {
		return ""
	}
	return "\n以下规则未通过核对，即使其他文件或旧会话引用也" + text + "仅在已确认的授权和任务内处理不受影响的部分。"
}

// 启动时查到的问题不拦门：打印在控制台并写进本次会话提示，由 Commander 对照处理。
func launchNotesHint(notes []casebootstrap.LaunchNote) string {
	var text strings.Builder
	fmt.Fprintf(&text, "\n启动器检查：项目照常打开，但有 %d 处问题（见下）。它们不耽误回答用户；处理前不更新框架、不回流经验、不做评测，标【暂不启动成员】的修正前不要启动成员。名单和人数按 .steamai-vnext/CLAUDE.md 的「当前团队」核对，改完运行 steamai check 确认。\n", len(notes))
	for _, note := range notes {
		if note.BlocksMembers {
			fmt.Fprintf(&text, "【暂不启动成员】%s\n", note.Text)
		} else {
			fmt.Fprintf(&text, "%s\n", note.Text)
		}
	}
	return text.String()
}

func reportLaunchNotes(out io.Writer, notes []casebootstrap.LaunchNote) error {
	if _, err := fmt.Fprintf(out, "项目照常打开。启动时查到 %d 处需要 Commander 处理的问题，已写进本次会话提示；处理前不检查框架更新：\n", len(notes)); err != nil {
		return err
	}
	for _, note := range notes {
		if _, err := fmt.Fprintf(out, " - %s\n", note.Text); err != nil {
			return err
		}
	}
	return nil
}

// 说明文件超预算只提醒：写进本次会话提示并打印在控制台。不拦打开，也不影响框架更新。
func docSizeHint(sizes []casebootstrap.DocSize) string {
	var text strings.Builder
	for _, size := range sizes {
		if size.OverBudget() {
			if text.Len() == 0 {
				text.WriteString("\n启动器检查：说明文件超过字符预算。项目照常打开，也不影响框架更新；但相关会话每次启动都会全文加载它们，先按下面的办法瘦身，再往里写新内容。\n")
			}
			fmt.Fprintf(&text, "- %s\n", size.Note())
		}
	}
	return text.String()
}

func reportDocSizes(out io.Writer, sizes []casebootstrap.DocSize) error {
	for _, size := range sizes {
		if size.OverBudget() {
			if _, err := fmt.Fprintf(out, " - 提醒：%s\n", size.Note()); err != nil {
				return err
			}
		}
	}
	return nil
}

type memberLaunch struct {
	name           string
	trustWorkspace bool
	newSession     bool
}

func memberLaunchOptions(args []string) (memberLaunch, error) {
	var opts memberLaunch
	seenMode := false
	invalid := func() (memberLaunch, error) {
		return memberLaunch{}, errors.New("内部成员启动参数无效：__open-member [--continue|--new-session] [--trust-workspace] <member-name>")
	}
	for _, arg := range args {
		switch arg {
		case "--continue", "--new-session":
			if seenMode {
				return invalid()
			}
			seenMode = true
			opts.newSession = arg == "--new-session"
		case "--trust-workspace":
			if opts.trustWorkspace {
				return invalid()
			}
			opts.trustWorkspace = true
		default:
			if opts.name != "" || arg == "" || strings.HasPrefix(arg, "-") {
				return invalid()
			}
			opts.name = arg
		}
	}
	if opts.name == "" {
		return invalid()
	}
	return opts, nil
}

func (a *app) openMember(opts memberLaunch) error {
	caseRoot, member, _, err := a.memberProcess(opts.name)
	if err != nil {
		return err
	}
	if err := reportDocSizes(a.stdout, casebootstrap.DocSizes(caseRoot, []casebootstrap.RosterMember{{Name: opts.name}})); err != nil {
		return err
	}
	req := memberWindowRequest{Name: opts.name, Continue: !opts.newSession, NewSession: opts.newSession}
	address := os.Getenv(memberWindowAddressEnv)
	viaPipe := address != "" && address != memberWindowWeztermMux
	var choice launchModel
	if !viaPipe || opts.trustWorkspace {
		// 管道由收件端选值；请求方若要写信任，则必须先确认本席有有效选择。
		choice, err = resolveLaunchModel(caseRoot, opts.name)
		if err != nil {
			return err
		}
	}
	if opts.trustWorkspace {
		if _, err := prepareMemberWorkspaceTrust(member.Dir, caseRoot); err != nil {
			return fmt.Errorf("自动信任成员工作区失败: %w", err)
		}
	}
	if viaPipe {
		req.CaseID, err = a.platform.CaseIdentity(caseRoot)
		if err != nil {
			return err
		}
		return requestMemberWindow(address, req)
	}
	return a.launchValidatedMember(caseRoot, member, req, choice, os.Getenv("CLAUDE_CONFIG_DIR"))
}

// 只接受已停笔的那一次旧会话的回执；关旧失败或结果不明时绝不开新写者。
func (a *app) handoffMember(args []string) error {
	if len(args) != 3 || args[0] != "--ready" || !validHandoffReceipt(args[1]) {
		return errors.New("内部换班用法：__handoff-member --ready <旧成员回执> <成员>")
	}
	name := args[2]
	root, err := a.projectRoot()
	if err != nil {
		return err
	}
	member, _, err := a.memberProcessAt(root, name)
	if err != nil {
		return err
	}
	choice, err := resolveLaunchModel(root, name)
	if err != nil {
		return fmt.Errorf("换班模型无效，旧会话未关闭：%w", err)
	}
	spec, err := a.memberWindowSpec(root, member, name, memberHandoffMode, choice, os.Getenv("CLAUDE_CONFIG_DIR"))
	if err != nil {
		return err
	}
	if err := retireMemberForHandoff(root, name, args[1]); err != nil {
		return err
	}
	if err := a.platform.OpenVisible(spec); err != nil {
		return fmt.Errorf("旧成员已退出，新标签未确认打开；先核对现状，不要重放换班：%w", err)
	}
	fmt.Fprintf(a.stdout, "成员 %s 的旧会话已退出，已请求新标签；核对新会话接手断点后再报换班完成。\n", name)
	return reportDocSizes(a.stdout, casebootstrap.DocSizes(root, []casebootstrap.RosterMember{{Name: name}}))
}

func validHandoffReceipt(value string) bool {
	if len(value) != 40 {
		return false
	}
	for _, c := range value {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// 非 mux 成员窗口由自己的 STeamAI 启动器创建：只接受此项目该成员，不接受任意命令或动作授权。
func (a *app) memberWindowOpener(root, id, configDir string) func(memberWindowRequest) error {
	return func(r memberWindowRequest) error {
		if r.CaseID != id {
			return errors.New("成员窗口请求与当前项目不符")
		}
		if currentID, err := a.platform.CaseIdentity(root); err != nil || currentID != id {
			return errors.New("成员窗口所属项目已改变")
		}
		member, _, err := a.memberProcessAt(root, r.Name)
		if err != nil {
			return err
		}
		choice, err := resolveLaunchModel(root, r.Name)
		if err != nil {
			return err
		}
		return a.launchValidatedMember(root, member, r, choice, configDir)
	}
}

func (a *app) launchValidatedMember(root string, member processSpec, req memberWindowRequest, choice launchModel, configDir string) error {
	mode := "--continue"
	if req.NewSession {
		mode = "--new-session"
	}
	spec, err := a.memberWindowSpec(root, member, req.Name, mode, choice, configDir)
	if err != nil {
		return err
	}
	return a.platform.OpenVisible(spec)
}

func (a *app) memberWindowSpec(caseRoot string, member processSpec, name, mode string, choice launchModel, configDir string) (processSpec, error) {
	exe, err := a.executable()
	if err != nil {
		return processSpec{}, err
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return processSpec{}, err
	}
	if err := validateNativeExecutablePath(exe); err != nil {
		return processSpec{}, err
	}
	if configDir == "" {
		configDir = "-"
	} else if configDir != "-" {
		configDir, err = filepath.Abs(configDir)
		if err != nil {
			return processSpec{}, fmt.Errorf("解析 Claude Code 配置目录: %w", err)
		}
	}
	args := []string{"__member-session", "--config-dir", configDir, "--model", choice.model, "--effort", choice.effort, name, mode}
	return processSpec{Path: exe, Args: args, Dir: caseRoot, Env: member.Env}, nil
}

// WezTerm tab 从 server 继承环境；在 pane 内重新清洗，避免正式会话被判为嵌套。
// 此内部入口只启动已校验的成员，不接受任意命令或环境变量载荷。
func (a *app) memberSession(args []string) error {
	if len(args) != 8 || args[0] != "--config-dir" || (args[1] != "-" && !filepath.IsAbs(args[1])) ||
		args[2] != "--model" || args[4] != "--effort" || !casebootstrap.ValidProjectModelChoice(args[3], args[5]) {
		return errors.New("内部成员会话参数无效")
	}
	var prompt string
	switch args[7] {
	case "--continue":
	case "--new-session":
		prompt = memberInitialTask
	case memberHandoffMode:
		prompt = memberHandoffTask
	default:
		return errors.New("内部成员会话参数无效")
	}
	// 父启动器已按席位冻结模型与强度，不从 WezTerm server 环境或磁盘再次取值。
	choice, name := launchModel{args[3], args[5]}, args[6]
	caseRoot, spec, notes, err := a.memberProcess(name)
	if err != nil {
		return err
	}
	unverified := inspectRuleNotes(notes)
	hint := memberRoleHint
	if !unverified.pack {
		hint += memberPolicyHint
	}
	hint += memberReportHint + unverified.warning()
	if prompt != "" && !unverified.skill {
		prompt += memberHandoffGuide
	}
	// 自己的任务文件超预算，只有本人能瘦身；主档归 Commander 管，不在这里提醒成员。
	for _, size := range casebootstrap.DocSizes(caseRoot, []casebootstrap.RosterMember{{Name: name}}) {
		if !size.IsCaseDoc() && size.OverBudget() {
			hint += "\n" + size.SelfNote()
		}
	}
	spec.Args = append(choice.claudeArgs(hint), "--name", name)
	if prompt != "" {
		spec.Args = append(spec.Args, prompt)
	} else {
		spec.Args = append(spec.Args, "--system-prompt-snapshot", "off", "--continue")
	}
	spec.Args = append(spec.Args, "--add-dir", caseRoot)
	spec.Env = withoutEnvironment(spec.Env, "CLAUDE_CONFIG_DIR")
	if args[1] != "-" {
		spec.Env = append(spec.Env, "CLAUDE_CONFIG_DIR="+filepath.Clean(args[1]))
	}
	id, err := a.platform.CaseIdentity(caseRoot)
	if err != nil {
		return err
	}
	spec.OpenMemberWindow = a.memberWindowOpener(caseRoot, id, args[1])
	spec.FormalMember = true
	return a.platform.RunAttached(spec, a.stdin, a.stdout, a.stderr)
}

func (a *app) memberProcess(name string) (string, processSpec, []casebootstrap.LaunchNote, error) {
	root, err := a.cwd()
	if err != nil {
		return "", processSpec{}, nil, err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return "", processSpec{}, nil, err
	}
	spec, notes, err := a.memberProcessAt(root, name)
	return root, spec, notes, err
}

func (a *app) memberProcessAt(caseRoot, name string) (processSpec, []casebootstrap.LaunchNote, error) {
	fail := func(err error) (processSpec, []casebootstrap.LaunchNote, error) { return processSpec{}, nil, err }
	if !memberNamePattern.MatchString(name) {
		return fail(errors.New("成员名称无效"))
	}
	if _, reserved := windowsReservedNames[strings.ToLower(name)]; reserved {
		return fail(errors.New("成员名称是 Windows 保留名称"))
	}
	state, current, notes, err := inspectLaunch(caseRoot)
	if err != nil {
		return fail(err)
	}
	if state != caseCurrent {
		return fail(errors.New("只能从已建的 STeamAI 项目启动成员"))
	}
	// 名单或人数不可靠时不开成员。规则文件的问题只影响会话导航，不挡启动。
	for _, note := range notes {
		if note.BlocksMembers {
			return fail(fmt.Errorf("%s；修正前不启动成员", note.Text))
		}
	}
	if !slices.ContainsFunc(current.Roster, func(member casebootstrap.RosterMember) bool { return member.Name == name }) {
		return fail(fmt.Errorf("成员 %s 没有登记在 .steamai-vnext/CLAUDE.md 的「当前团队」表；先由 Commander 登记", name))
	}
	memberRoot := filepath.Join(caseRoot, ".steamai-vnext", "members", name)
	if !pathWithin(memberRoot, filepath.Join(caseRoot, ".steamai-vnext", "members")) {
		return fail(errors.New("成员路径越出 current case"))
	}
	if err := requirePlainPath(caseRoot, memberRoot, true); err != nil {
		return fail(fmt.Errorf("成员目录无效: %w", err))
	}
	if err := requirePlainPath(caseRoot, filepath.Join(memberRoot, "CLAUDE.md"), false); err != nil {
		return fail(fmt.Errorf("成员身份文件无效: %w", err))
	}
	claude, err := a.resolveNativeExecutable("claude.exe")
	if err != nil {
		return fail(fmt.Errorf("找不到原生 Claude Code: %w", err))
	}
	return processSpec{
		Path: claude,
		Dir:  memberRoot,
		Env:  withoutEnvironment(os.Environ(), "CLAUDECODE", "CLAUDE_CODE_CHILD_SESSION", memberWindowAddressEnv),
	}, notes, nil
}

func rejectCaseInsideSource(caseRoot, source string) error {
	caseRoot, err := filepath.Abs(caseRoot)
	if err != nil {
		return err
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return err
	}
	caseInfo, err := os.Stat(caseRoot)
	if err != nil {
		return err
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return err
	}
	if os.SameFile(caseInfo, sourceInfo) {
		return errors.New("框架源码目录（canonical source）不能作为项目；请在独立的项目目录运行 steamai")
	}
	current := caseRoot
	for {
		info, statErr := os.Stat(current)
		if statErr != nil {
			return statErr
		}
		if os.SameFile(info, sourceInfo) {
			return errors.New("项目不能建在框架源码目录（canonical source）内；请在源码之外的项目目录运行 steamai")
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return nil
}

// inspectCase 是 Fresh、learning 和评测入口用的完全核对：项目有任何待处理问题都按 partial 处理。
func inspectCase(root string) (caseState, error) {
	state, _, err := inspectProject(root)
	if errors.Is(err, errPartialCase) {
		return casePartial, nil
	}
	return state, err
}

// statePresent 判断目录里有没有 STeamAI 状态目录；完全不存在才是 fresh，其余交给各自的深验。
func statePresent(root string) (bool, error) {
	if err := requirePlainDirectory(root); err != nil {
		return false, fmt.Errorf("case 根目录无效: %w", err)
	}
	return pathExists(filepath.Join(root, ".steamai-vnext"))
}

// inspectProject 完全核对：Fresh、learning 和评测入口用它，任何一条待处理问题都按 partial 处理。
func inspectProject(root string) (caseState, casebootstrap.CurrentIdentity, error) {
	var id casebootstrap.CurrentIdentity
	present, err := statePresent(root)
	if err != nil {
		return casePartial, id, err
	}
	if !present {
		// 孤立 skill 的冲突仍由 Fresh exact preview 裁决。
		return caseFresh, id, nil
	}
	id, err = casebootstrap.InspectCurrent(root)
	if err != nil {
		return casePartial, id, partialIssue(err)
	}
	return caseCurrent, id, nil
}

// inspectLaunch 供打开 Commander、成员和 check 使用：认得出本项目就放行，其余问题点名交给 Commander。
func inspectLaunch(root string) (caseState, casebootstrap.CurrentIdentity, []casebootstrap.LaunchNote, error) {
	var id casebootstrap.CurrentIdentity
	present, err := statePresent(root)
	if err != nil {
		return casePartial, id, nil, err
	}
	if !present {
		return caseFresh, id, nil, nil
	}
	var notes []casebootstrap.LaunchNote
	id, notes, err = casebootstrap.InspectLaunch(root)
	if err != nil {
		return casePartial, id, nil, partialIssue(err)
	}
	return caseCurrent, id, notes, nil
}

func partialIssue(err error) error {
	return fmt.Errorf("%w：%s", errPartialCase, casebootstrap.CurrentIssue(err))
}

func pathExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func validateCanonicalSource(source string) error {
	source, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	if err := requirePlainDirectory(source); err != nil {
		return fmt.Errorf("canonical source 目录无效 %s: %w", source, err)
	}
	for _, path := range []string{
		filepath.Join(source, ".claude", "skills", "steamai"),
	} {
		if err := requirePlainDirectory(path); err != nil {
			return fmt.Errorf("canonical source 目录无效 %s: %w", path, err)
		}
	}
	for _, path := range []string{
		filepath.Join(source, ".git"),
		filepath.Join(source, ".claude", "skills", "steamai", "SKILL.md"),
		filepath.Join(source, "go.mod"),
	} {
		if err := requirePlainFileOrDirectory(path); err != nil {
			return fmt.Errorf("canonical source 文件无效 %s: %w", path, err)
		}
	}
	module, err := os.ReadFile(filepath.Join(source, "go.mod"))
	if err != nil {
		return err
	}
	if !strings.HasPrefix(string(module), "module "+canonicalModule+"\n") {
		return errors.New("canonical source identity 不匹配")
	}
	if exists, err := pathExists(filepath.Join(source, ".steamai-vnext")); err != nil || exists {
		return errors.New("canonical source 不能同时是一个 STeamAI case")
	}
	return nil
}

func validateCanonicalGitSource(git, source string) error {
	cmd := exec.Command(git, "rev-parse", "--show-toplevel")
	cmd.Dir = source
	cmd.Env = withoutEnvironment(os.Environ(), "CLAUDECODE")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("读取 canonical Git root: %w", err)
	}
	top, err := filepath.Abs(strings.TrimSpace(string(output)))
	if err != nil {
		return err
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return err
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return err
	}
	topInfo, err := os.Stat(top)
	if err != nil {
		return err
	}
	if !os.SameFile(sourceInfo, topInfo) {
		return errors.New("canonical source 不是 Git worktree 根目录")
	}
	if err := runGitCheck(git, source, "rev-parse", "--verify", "HEAD^{commit}"); err != nil {
		return errors.New("canonical source 没有有效 HEAD commit")
	}
	skillRel := ".claude/skills/steamai/SKILL.md"
	if err := runGitCheck(git, source, "ls-files", "--error-unmatch", "--stage", "--", skillRel); err != nil {
		return errors.New("canonical skill 不是 tracked stage-0 文件")
	}
	cmd = exec.Command(git, "ls-files", "--unmerged", "--", skillRel)
	cmd.Dir = source
	cmd.Env = withoutEnvironment(os.Environ(), "CLAUDECODE")
	unmerged, err := cmd.Output()
	if err != nil || len(bytes.TrimSpace(unmerged)) != 0 {
		return errors.New("canonical skill 存在 unmerged index 状态")
	}
	return nil
}

func runGitCheck(git, dir string, args ...string) error {
	cmd := exec.Command(git, args...)
	cmd.Dir = dir
	cmd.Env = withoutEnvironment(os.Environ(), "CLAUDECODE")
	return cmd.Run()
}

func requirePlainPath(root, path string, directory bool) error {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	if !pathWithin(path, root) {
		return errors.New("路径越出允许范围")
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	current := root
	if err := requirePlainDirectory(current); err != nil {
		return err
	}
	parts := strings.Split(rel, string(filepath.Separator))
	for index, part := range parts {
		if part == "." || part == "" {
			continue
		}
		current = filepath.Join(current, part)
		last := index == len(parts)-1
		if last && !directory {
			if err := requirePlainFile(current); err != nil {
				return err
			}
			continue
		}
		if err := requirePlainDirectory(current); err != nil {
			return err
		}
	}
	return nil
}

func requirePlainFileOrDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && !info.Mode().IsRegular()) {
		return errors.New("不是普通文件或目录")
	}
	return rejectReparse(path)
}

func requirePlainDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("不是普通目录")
	}
	return rejectReparse(path)
}

func requirePlainFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return errors.New("不是普通文件")
	}
	return rejectReparse(path)
}

func pathWithin(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func commanderMutexName(caseIdentity string) string {
	sum := sha256.Sum256([]byte(caseIdentity))
	return `Local\STeamAI.Commander.` + hex.EncodeToString(sum[:16])
}

func canonicalMutationMutexName(source string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(source))))
	return `Local\STeamAI.CanonicalMutation.` + hex.EncodeToString(sum[:16])
}

func (a *app) acquireCanonicalMutation(source string) (commanderLease, error) {
	lease, err := a.platform.AcquireCanonicalMutation(canonicalMutationMutexName(source))
	if err != nil {
		if errors.Is(err, errCanonicalMutationRunning) {
			return commanderLease{}, err
		}
		return commanderLease{}, fmt.Errorf("建立 canonical mutation 互斥: %w", err)
	}
	return lease, nil
}

func withoutEnvironment(env []string, names ...string) []string {
	blocked := make(map[string]struct{}, len(names))
	for _, name := range names {
		blocked[strings.ToUpper(name)] = struct{}{}
	}
	out := make([]string, 0, len(env))
	for _, item := range env {
		key, _, ok := strings.Cut(item, "=")
		if ok {
			if _, found := blocked[strings.ToUpper(key)]; found {
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

func (a *app) resolveNativeExecutable(name string) (string, error) {
	path, err := a.lookPath(name)
	if err != nil {
		return "", err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if err := validateNativeExecutablePath(path); err != nil {
		return "", err
	}
	return path, nil
}

func validateNativeExecutablePath(path string) error {
	if !strings.EqualFold(filepath.Ext(path), ".exe") {
		return errors.New("拒绝脚本或非原生可执行入口")
	}
	return requirePlainFile(path)
}
