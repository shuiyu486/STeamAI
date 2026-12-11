//go:build windows

package steamai

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/shuiyu486/STeamAI/internal/steamai/casebootstrap"
)

// 两个短命的本机事件只属于这一次成员启动，不记录 PID、会话清单、交接正文或任务状态。
// 旧成员在安全断点置 ready；Commander 只凭该次回信使原启动器退出自己的 Job。
const memberHandoffEnv = "STEAMAI_MEMBER_HANDOFF"

// inMemberHandoffSession：本进程由正式成员的启动器拉起。成员不代办只属于 Commander 的项目级操作。
func inMemberHandoffSession() bool { return os.Getenv(memberHandoffEnv) != "" }

var procOpenHandoffEvent = kernel32.NewProc("OpenEventW")

func memberHandoffSlot(dir string) (string, error) {
	return memberHandoffKey(dir, os.Getenv("CLAUDE_CONFIG_DIR"), os.Getenv(weztermSocketEnv))
}

// helper 和 Claude 可以来自不同的环境（WezTerm server / 启动时指定的配置域）。
func memberHandoffKey(dir, configDir, socket string) (string, error) {
	if socket == "" {
		return "", errors.New("无法绑定当前 WezTerm mux，未操作任何会话")
	}
	id, err := (nativePlatform{}).CaseIdentity(dir)
	if err != nil {
		return "", err
	}
	config, err := claudeConfigPath(configDir)
	if err != nil {
		return "", err
	}
	config, err = filepath.Abs(config)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(id + "\x00" + strings.ToLower(config) + "\x00" + socket))
	return fmt.Sprintf(`Local\STeamAI.MemberHandoff.%x`, digest[:16]), nil
}

func handoffReceiptPane(receipt string) (uint32, error) {
	if !validHandoffReceipt(receipt) {
		return 0, errors.New("成员换班回执无效")
	}
	n, err := strconv.ParseUint(receipt[:8], 16, 32)
	return uint32(n), err
}

func handoffPane(value string) (uint32, error) {
	n, err := strconv.ParseUint(value, 10, 32)
	if err != nil || strconv.FormatUint(n, 10) != value {
		return 0, errors.New("无法确认当前 WezTerm pane，未操作会话")
	}
	return uint32(n), nil
}

type memberHandoff struct {
	receipt       string
	ready, retire syscall.Handle
}

func newMemberHandoff(slot, pane string) (memberHandoff, func(), error) {
	id, err := handoffPane(pane)
	if err != nil {
		return memberHandoff{}, nil, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return memberHandoff{}, nil, err
	}
	guard, err := acquireNamedMutex(slot, errors.New("同一成员目录在此配置域与 mux 已有 STeamAI 会话；未启动第二个写者"), false)
	if err != nil {
		return memberHandoff{}, nil, err
	}
	h := memberHandoff{receipt: fmt.Sprintf("%08x%s", id, hex.EncodeToString(nonce[:]))}
	closeAll := func() {
		closeHandles([]syscall.Handle{h.ready, h.retire})
		h.ready, h.retire = 0, 0
		if guard.handle != 0 {
			guard.release()
			guard.handle = 0
		}
	}
	for _, event := range []struct {
		name   string
		handle *syscall.Handle
	}{{"ready", &h.ready}, {"retire", &h.retire}} {
		name, _ := syscall.UTF16PtrFromString(slot + "." + h.receipt + "." + event.name)
		r, _, e := procMemberWindowCreateEvent.Call(0, 1, 0, uintptr(unsafe.Pointer(name)))
		if r == 0 {
			closeAll()
			return memberHandoff{}, nil, e
		}
		*event.handle = syscall.Handle(r)
		if errors.Is(e, syscall.ERROR_ALREADY_EXISTS) {
			closeAll()
			return memberHandoff{}, nil, errors.New("换班事件已存在，未接管")
		}
	}
	return h, closeAll, nil
}

func openHandoffEvent(slot, receipt, which string, access uintptr) (syscall.Handle, error) {
	name, err := syscall.UTF16PtrFromString(slot + "." + receipt + "." + which)
	if err != nil {
		return 0, err
	}
	r, _, e := procOpenHandoffEvent.Call(access, 0, uintptr(unsafe.Pointer(name)))
	if r == 0 {
		return 0, fmt.Errorf("此目录、配置域和 mux 没有匹配的旧会话回执：%w", e)
	}
	return syscall.Handle(r), nil
}

func prepareMemberHandoff(dir string) (string, error) {
	receipt := os.Getenv(memberHandoffEnv)
	id, err := handoffReceiptPane(receipt)
	if err != nil {
		return "", errors.New("此旧成员没有可核对的本次启动回执；只保留交接，不自动关窗")
	}
	current, err := handoffPane(os.Getenv(weztermPaneEnv))
	if err != nil || current != id {
		return "", errors.New("回执不属于当前成员标签")
	}
	slot, err := memberHandoffSlot(dir)
	if err != nil {
		return "", err
	}
	ready, err := openHandoffEvent(slot, receipt, "ready", 0x0002)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(ready)
	if ok, _, e := procMemberWindowSetEvent.Call(uintptr(ready)); ok == 0 {
		return "", e
	}
	return receipt, nil
}

func signalMemberHandoff(slot, receipt string) error {
	id, err := handoffReceiptPane(receipt)
	if err != nil {
		return err
	}
	me, err := handoffPane(os.Getenv(weztermPaneEnv))
	if err != nil || id == me {
		return errors.New("不能用当前标签替换自己")
	}
	ready, err := openHandoffEvent(slot, receipt, "ready", syscall.SYNCHRONIZE)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(ready)
	if s, e := syscall.WaitForSingleObject(ready, 0); e != nil || s != syscall.WAIT_OBJECT_0 {
		return errors.New("旧成员未从自己的标签确认已保存并停笔，未关闭")
	}
	retire, err := openHandoffEvent(slot, receipt, "retire", syscall.SYNCHRONIZE|0x0002)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(retire)
	if s, e := syscall.WaitForSingleObject(retire, 0); e != nil || s != syscall.WAIT_TIMEOUT {
		return errors.New("本次换班已发起或结果未知，不再发起")
	}
	if ok, _, e := procMemberWindowSetEvent.Call(uintptr(retire)); ok == 0 {
		return e
	}
	return nil
}

type handoffPaneRow struct {
	Pane   *uint32 `json:"pane_id"`
	Window *uint32 `json:"window_id"`
	Tab    *uint32 `json:"tab_id"`
}

// 只核对 mux 的数字标识。用户若拆分或移动了旧标签，不关闭其中其它 pane。
func observeHandoffPane(cli string, me, old uint32) (target *handoffPaneRow, tabs map[uint32]int, err error) {
	text, _, err := runWeztermCLI(cli, []string{"cli", "--no-auto-start", "list", "--format", "json"}, os.Environ())
	if err != nil {
		return nil, nil, fmt.Errorf("无法核对原 mux 的标签：%w", err)
	}
	var rows []handoffPaneRow
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		return nil, nil, fmt.Errorf("无法解析原 mux 的标签：%w", err)
	}
	var src *uint32
	tabs = make(map[uint32]int)
	for i := range rows {
		p := &rows[i]
		if p.Pane == nil || p.Window == nil || p.Tab == nil {
			return nil, nil, errors.New("终端未提供标签标识")
		}
		tabs[*p.Tab]++
		switch *p.Pane {
		case me:
			if src != nil {
				return nil, nil, errors.New("当前标签不唯一")
			}
			src = p.Window
		case old:
			if target != nil {
				return nil, nil, errors.New("旧标签不唯一")
			}
			target = p
		}
	}
	if src == nil || (target != nil && (*src != *target.Window || tabs[*target.Tab] != 1)) {
		return nil, nil, errors.New("无法核准同一窗口内独占标签的旧成员，不关闭也不开新")
	}
	return target, tabs, nil
}

func retireMemberForHandoff(root, name, receipt string) error {
	if inMemberHandoffSession() {
		return errors.New("换班由 Commander 在项目根发起，不由正式成员代办")
	}
	me, err := handoffPane(os.Getenv(weztermPaneEnv))
	if err != nil {
		return err
	}
	old, err := handoffReceiptPane(receipt)
	if err != nil || me == old {
		return errors.New("旧成员回执无效或指向当前标签")
	}
	slot, err := memberHandoffSlot(filepath.Join(root, ".steamai-vnext", "members", name))
	if err != nil {
		return err
	}
	cli, err := resolveWeztermCLI(strconv.FormatUint(uint64(me), 10))
	if err != nil {
		return err
	}
	guard, err := acquireNamedMutex(slot+".switch", errors.New("该成员已有换班操作，未重复执行"), false)
	if err != nil {
		return err
	}
	defer guard.release()
	target, _, err := observeHandoffPane(cli, me, old)
	if err != nil {
		return err
	}
	if target == nil {
		return errors.New("回执中的旧标签已经消失，不重放换班")
	}
	if err := signalMemberHandoff(slot, receipt); err != nil {
		return err
	}
	// 只观测这一次退出；不重新发关窗信号。终端若保留 dead pane，不能把它报成关闭。
	until := time.Now().Add(8 * time.Second)
	for {
		seen, tabs, err := observeHandoffPane(cli, me, old)
		if err != nil {
			return fmt.Errorf("已提交旧会话退出，未确认关闭，不开新：%w", err)
		}
		if seen == nil && tabs[*target.Tab] == 0 {
			if err := waitMemberDirFree(root, name); err != nil {
				return err
			}
			return nil
		}
		if !time.Now().Before(until) {
			return errors.New("旧标签尚未消失，未开新会话；检查该标签，不重发或强关")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// memberDirFreeWait 是标签消失后等旧进程放开成员目录的最长时间；测试里调小。
var memberDirFreeWait = 5 * time.Second

// 标签先消失、旧会话名下的进程稍后才全部退出，是正常时序；只在这一小段时间内重复探测，不结束任何进程。
func waitMemberDirFree(root, name string) error {
	until := time.Now().Add(memberDirFreeWait)
	for {
		err := casebootstrap.CheckUpgradeMembers(root, []casebootstrap.RosterMember{{Name: name}})
		if err == nil {
			return nil
		}
		if !errors.Is(err, casebootstrap.ErrUpgradeMembersBusy) {
			return fmt.Errorf("无法确认成员目录是否空闲，不开新：%w", err)
		}
		if !time.Now().Before(until) {
			return fmt.Errorf("旧标签已关闭，但成员目录 members/%s 仍被占用，不开新；"+
				"先确认旧写者已退出、该成员启动的后台进程也已结束，再按项目 skill 的「换班中断」处理，不重放换班", name)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
