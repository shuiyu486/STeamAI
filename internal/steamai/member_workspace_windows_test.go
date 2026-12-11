//go:build windows

package steamai

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// makeJunction 把已存在的空目录 link 变成指向 target 的目录联接（junction），不经过 cmd。
func makeJunction(t *testing.T, link, target string) {
	t.Helper()
	const (
		fsctlSetReparsePoint   = 0x000900A4
		ioReparseTagMountPoint = 0xA0000003
	)
	target, err := filepath.Abs(target)
	if err != nil {
		t.Fatal(err)
	}
	substitute, err := syscall.UTF16FromString(`\??\` + target)
	if err != nil {
		t.Fatal(err)
	}
	printName, err := syscall.UTF16FromString(target)
	if err != nil {
		t.Fatal(err)
	}
	// REPARSE_DATA_BUFFER：8 字节头、名字偏移与长度，然后是两段各自以 NUL 结尾的 UTF-16 路径。
	data := make([]byte, 16+2*(len(substitute)+len(printName)))
	binary.LittleEndian.PutUint32(data[0:], ioReparseTagMountPoint)
	binary.LittleEndian.PutUint16(data[4:], uint16(len(data)-8))
	binary.LittleEndian.PutUint16(data[10:], uint16(2*(len(substitute)-1)))
	binary.LittleEndian.PutUint16(data[12:], uint16(2*len(substitute)))
	binary.LittleEndian.PutUint16(data[14:], uint16(2*(len(printName)-1)))
	for i, unit := range substitute {
		binary.LittleEndian.PutUint16(data[16+2*i:], unit)
	}
	for i, unit := range printName {
		binary.LittleEndian.PutUint16(data[16+2*(len(substitute)+i):], unit)
	}
	name, err := syscall.UTF16PtrFromString(link)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_WRITE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_OPEN_REPARSE_POINT|syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		t.Fatalf("打开待建联接的目录: %v", err)
	}
	defer syscall.CloseHandle(handle)
	var returned uint32
	if err := syscall.DeviceIoControl(handle, fsctlSetReparsePoint, &data[0], uint32(len(data)), nil, 0, &returned, nil); err != nil {
		t.Fatalf("设置目录联接失败: %v", err)
	}
}

// 成员用目录联接读别处的数据是正常工作方式。联接在成员工作区里不该影响任何人；成员目录本身是
// 联接时只挡这一个成员，并且说清楚是哪个目录。
func TestMemberDirectoryJunctionsDoNotLockTheProject(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	root := t.TempDir()
	materializeCurrentCaseFixture(t, root, "worker", "linked")
	p := &fakePlatform{supported: true}
	a := testApp(t, p, root, makeFakeExecutable(t, "claude.exe"))
	var out bytes.Buffer
	a.stdout = &out
	shared := t.TempDir()
	if err := os.WriteFile(filepath.Join(shared, "note.txt"), []byte("shared\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 工作区里的联接：项目完全正常，完全核对也不拦。
	workspaceLink := filepath.Join(root, ".steamai-vnext", "members", "worker", "workspace", "shared")
	if err := os.MkdirAll(workspaceLink, 0o755); err != nil {
		t.Fatal(err)
	}
	makeJunction(t, workspaceLink, shared)
	t.Cleanup(func() { _ = os.Remove(workspaceLink) })
	if err := rejectReparse(workspaceLink); err == nil {
		t.Fatal("夹具没有建成目录联接")
	}
	if data, err := os.ReadFile(filepath.Join(workspaceLink, "note.txt")); err != nil || string(data) != "shared\n" {
		t.Fatalf("联接不可用: %v", err)
	}
	if state, _, err := inspectProject(root); err != nil || state != caseCurrent {
		t.Fatalf("成员工作区里的联接不该让项目变成不可用: %v", err)
	}
	if err := a.run([]string{"check"}); err != nil || !strings.Contains(out.String(), "项目框架完整") {
		t.Fatalf("工作区里有联接时检查应通过: %v\n%s", err, out.String())
	}
	if err := a.run([]string{"-c"}); err != nil {
		t.Fatalf("工作区里有联接时 Commander 打不开: %v", err)
	}
	if strings.Contains(p.attached[0].Args[3], "启动器检查") {
		t.Fatalf("正常项目不该带问题提示: %q", p.attached[0].Args[3])
	}
	if err := a.run([]string{"__open-member", "--continue", "worker"}); err != nil {
		t.Fatalf("工作区里有联接的成员不该打不开: %v", err)
	}

	// 成员目录本身是联接：Commander 照常打开并知道是哪个目录，只挡这一个成员。
	memberLink := filepath.Join(root, ".steamai-vnext", "members", "linked")
	if err := os.Rename(memberLink, filepath.Join(shared, "member")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(memberLink, 0o755); err != nil {
		t.Fatal(err)
	}
	makeJunction(t, memberLink, filepath.Join(shared, "member"))
	t.Cleanup(func() { _ = os.Remove(memberLink) })
	out.Reset()
	if err := a.run([]string{"check"}); err == nil || !strings.Contains(out.String(), "members/linked 不是项目内的普通目录，可能是链接") {
		t.Fatalf("检查没有点名是链接的成员目录: %v\n%s", err, out.String())
	}
	opened := len(p.attached)
	if err := a.run(nil); err != nil || len(p.attached) != opened+1 {
		t.Fatalf("成员目录是联接时 Commander 打不开: %v", err)
	}
	if prompt := p.attached[opened].Args[3]; !strings.Contains(prompt, "members/linked 不是项目内的普通目录") || strings.Contains(prompt, "\n【暂不启动成员】") {
		t.Fatalf("启动提示没有点名将链接的成员目录: %q", prompt)
	}
	if err := a.run([]string{"__open-member", "--continue", "linked"}); err == nil {
		t.Fatal("成员目录是联接时不应从它启动成员")
	}
	before := len(p.visible)
	if err := a.run([]string{"__open-member", "--continue", "worker"}); err != nil || len(p.visible) != before+1 {
		t.Fatalf("别的成员被一个联接目录挡住: %v", err)
	}
}
