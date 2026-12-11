//go:build windows

package steamai

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	createNewConsole             = 0x00000010
	createUnicodeEnv             = 0x00000400
	fileAttributeReparse         = 0x00000400
	regOptionNonVolatile         = 0
	regCreatedNewKey             = 1
	regOpenExistingKey           = 2
	defaultInstallRegistrySubkey = `Software\STeamAI`
	userEnvironmentSubkey        = `Environment`
	canonicalSourceValue         = `CanonicalSource`
	installedVersionValue        = `InstalledVersion`
	pathAddedValue               = `PathAdded`
	userPathValue                = `Path`
)

var (
	kernel32                              = syscall.NewLazyDLL("kernel32.dll")
	advapi32                              = syscall.NewLazyDLL("advapi32.dll")
	procCreateMutexW                      = kernel32.NewProc("CreateMutexW")
	procCreateJobObjectW                  = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject           = kernel32.NewProc("SetInformationJobObject")
	procResumeThread                      = kernel32.NewProc("ResumeThread")
	procInitializeProcThreadAttributeList = kernel32.NewProc("InitializeProcThreadAttributeList")
	procUpdateProcThreadAttribute         = kernel32.NewProc("UpdateProcThreadAttribute")
	procDeleteProcThreadAttributeList     = kernel32.NewProc("DeleteProcThreadAttributeList")
	procRegCreateKeyExW                   = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValueExW                    = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW                   = advapi32.NewProc("RegDeleteValueW")
	procRegDeleteKeyW                     = advapi32.NewProc("RegDeleteKeyW")
	procSendMessageTimeout                = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageTimeoutW")
)

const (
	createSuspended                 = 0x00000004
	startfUseStdHandles             = 0x00000100
	extendedStartupInfoPresent      = 0x00080000
	procThreadAttributeHandleList   = 0x00020002
	procThreadAttributeJobList      = 0x0002000D
	jobObjectExtendedLimitInfoClass = 9
	jobObjectLimitKillOnJobClose    = 0x00002000
	createNoWindow                  = 0x08000000
)

// STARTUPINFOEX 与 JOBOBJECT_EXTENDED_LIMIT_INFORMATION 的最小本地定义；不为此引入新依赖。
type startupInfoEx struct {
	syscall.StartupInfo
	AttributeList uintptr
}

type jobObjectBasicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type ioCounters struct {
	ReadOperationCount, WriteOperationCount, OtherOperationCount uint64
	ReadTransferCount, WriteTransferCount, OtherTransferCount    uint64
}

type jobObjectExtendedLimitInformation struct {
	Basic                 jobObjectBasicLimitInformation
	Io                    ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

var (
	installRegistrySubkey = defaultInstallRegistrySubkey
	setUpdateVersion      = setRegistryString
	renameUpdatePath      = os.Rename
	removeUpdatePath      = os.Remove
)

type nativePlatform struct{}

// stdin 和显示提示的输出都必须是真实控制台（包括 ConPTY），不能把管道输入当成用户确认。
func isUpgradeConsole(input io.Reader, output io.Writer) bool {
	in, inOK := input.(*os.File)
	out, outOK := output.(*os.File)
	var mode uint32
	return inOK && outOK && syscall.GetConsoleMode(syscall.Handle(in.Fd()), &mode) == nil &&
		syscall.GetConsoleMode(syscall.Handle(out.Fd()), &mode) == nil
}

func (nativePlatform) Supported() bool { return true }

func (nativePlatform) CanonicalSource() (string, error) {
	key, err := openRegistryKey(syscall.HKEY_CURRENT_USER, installRegistrySubkey, syscall.KEY_READ)
	if err != nil {
		return "", err
	}
	defer syscall.RegCloseKey(key)
	return queryRegistryString(key, canonicalSourceValue)
}

func (nativePlatform) ActiveExecutable() (string, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return "", errors.New("LOCALAPPDATA 不可用")
	}
	return filepath.Join(localAppData, "STeamAI", "bin", "steamai.exe"), nil
}

func (nativePlatform) Install(executable, source, version string) error {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return errors.New("LOCALAPPDATA 不可用")
	}
	binDir := filepath.Join(localAppData, "STeamAI", "bin")
	installed := filepath.Join(binDir, "steamai.exe")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	productKey, err := createRegistryKey(syscall.HKEY_CURRENT_USER, installRegistrySubkey, syscall.KEY_READ|syscall.KEY_WRITE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(productKey)
	envKey, err := openRegistryKey(syscall.HKEY_CURRENT_USER, userEnvironmentSubkey, syscall.KEY_READ|syscall.KEY_WRITE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(envKey)
	currentPath, err := queryRegistryString(envKey, userPathValue)
	if err != nil && !errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return err
	}
	oldSource, sourceErr := queryRegistryString(productKey, canonicalSourceValue)
	oldSourceExists := sourceErr == nil
	if sourceErr != nil && !errors.Is(sourceErr, syscall.ERROR_FILE_NOT_FOUND) {
		return sourceErr
	}
	oldVersion, versionErr := queryRegistryString(productKey, installedVersionValue)
	oldVersionExists := versionErr == nil
	if versionErr != nil && !errors.Is(versionErr, syscall.ERROR_FILE_NOT_FOUND) {
		return versionErr
	}
	oldPathAdded, pathAddedErr := queryRegistryString(productKey, pathAddedValue)
	oldPathAddedExists := pathAddedErr == nil
	if pathAddedErr != nil && !errors.Is(pathAddedErr, syscall.ERROR_FILE_NOT_FOUND) {
		return pathAddedErr
	}
	if err := ensureInstallTarget(executable, installed); err != nil {
		return err
	}
	installedExists, err := pathExists(installed)
	if err != nil {
		return err
	}
	if err := installExecutable(executable, installed); err != nil {
		return err
	}
	rollbackExe := !installedExists
	rollbackRegistry := false
	defer func() {
		if rollbackExe {
			_ = os.Remove(installed)
		}
		if rollbackRegistry {
			if oldSourceExists {
				_ = setRegistryString(productKey, canonicalSourceValue, oldSource, syscall.REG_SZ)
			} else {
				_ = deleteRegistryValue(productKey, canonicalSourceValue)
			}
			if oldVersionExists {
				_ = setRegistryString(productKey, installedVersionValue, oldVersion, syscall.REG_SZ)
			} else {
				_ = deleteRegistryValue(productKey, installedVersionValue)
			}
			if oldPathAddedExists {
				_ = setRegistryString(productKey, pathAddedValue, oldPathAdded, syscall.REG_SZ)
			} else {
				_ = deleteRegistryValue(productKey, pathAddedValue)
			}
		}
	}()
	if err := setRegistryString(productKey, canonicalSourceValue, source, syscall.REG_SZ); err != nil {
		return err
	}
	rollbackRegistry = true
	if err := setRegistryString(productKey, installedVersionValue, version, syscall.REG_SZ); err != nil {
		return err
	}
	pathAdded, addPath := setupPathDecision(currentPath, binDir, oldPathAdded, oldPathAddedExists)
	if err := setRegistryString(productKey, pathAddedValue, fmt.Sprint(pathAdded), syscall.REG_SZ); err != nil {
		return err
	}
	if addPath {
		newPath := currentPath
		if newPath != "" && !strings.HasSuffix(newPath, ";") {
			newPath += ";"
		}
		newPath += binDir
		if err := setRegistryString(envKey, userPathValue, newPath, syscall.REG_EXPAND_SZ); err != nil {
			return err
		}
		if err := broadcastEnvironmentChange(); err != nil {
			_ = setRegistryString(envKey, userPathValue, currentPath, syscall.REG_EXPAND_SZ)
			return err
		}
	}
	rollbackExe = false
	rollbackRegistry = false
	return nil
}

func (nativePlatform) ActivateUpdate(update updateInstall) (result updateResult, err error) {
	active, err := (nativePlatform{}).ActiveExecutable()
	if err != nil {
		return updateResult{}, err
	}
	active, err = filepath.Abs(active)
	if err != nil {
		return updateResult{}, err
	}
	if err := requirePlainFile(active); err != nil {
		return updateResult{}, errors.New("已安装的 steamai.exe 缺失或无效")
	}
	if err := requirePlainFile(update.Executable); err != nil {
		return updateResult{}, err
	}
	if update.ExecutableSHA256 == "" {
		return updateResult{}, errors.New("update executable SHA-256 未绑定")
	}
	actualExecutableSHA, err := hashUpdateFile(update.Executable)
	if err != nil || actualExecutableSHA != update.ExecutableSHA256 {
		return updateResult{}, errors.New("staged update executable 在最终切换前发生变化")
	}
	if update.ReplaceSource {
		if err := requirePlainDirectory(update.StagedSource); err != nil {
			return updateResult{}, err
		}
		if update.ExpectedStagedHead == "" || update.ExpectedStagedRefs == "" {
			return updateResult{}, errors.New("staged source pre-state 未完整绑定")
		}
	}
	productKey, err := openRegistryKey(syscall.HKEY_CURRENT_USER, installRegistrySubkey, syscall.KEY_READ|syscall.KEY_WRITE)
	if err != nil {
		return updateResult{}, err
	}
	defer syscall.RegCloseKey(productKey)
	boundSource, err := queryRegistryString(productKey, canonicalSourceValue)
	if err != nil {
		return updateResult{}, err
	}
	boundSource, err = filepath.Abs(boundSource)
	if err != nil || !sameExistingFile(boundSource, update.Source) {
		return updateResult{}, errors.New("canonical source binding 在更新期间发生变化")
	}
	if update.ExpectedHead == "" || update.ExpectedRefs == "" {
		return updateResult{}, errors.New("update source pre-state 未完整绑定")
	}
	git, err := exec.LookPath("git.exe")
	if err != nil {
		return updateResult{}, errors.New("找不到原生 Git，无法执行最终 source pre-state 校验")
	}
	state, err := captureCanonicalUpdateState(git, update.Source)
	if err != nil || state.Head != update.ExpectedHead || state.Status != update.ExpectedStatus || state.Refs != update.ExpectedRefs {
		return updateResult{}, errors.New("canonical checkout 在最终切换前发生变化")
	}
	if update.ReplaceSource {
		stagedState, stagedErr := captureCanonicalUpdateState(git, update.StagedSource)
		if stagedErr != nil || stagedState.Head != update.ExpectedStagedHead || stagedState.Status != update.ExpectedStagedStatus || stagedState.Refs != update.ExpectedStagedRefs {
			return updateResult{}, errors.New("staged canonical source 在最终切换前发生变化")
		}
	}
	backupSource := ""
	sourceBackedUp := false
	sourcePublished := false
	if update.ReplaceSource {
		backupSource = update.Source + ".steamai-update-backup"
		if exists, pathErr := pathExists(backupSource); pathErr != nil || exists {
			return updateResult{}, errors.New("canonical source update backup 已存在")
		}
		if err := renameUpdatePath(update.Source, backupSource); err != nil {
			return updateResult{}, fmt.Errorf("备份 canonical source: %w", err)
		}
		sourceBackedUp = true
		defer func() {
			if err == nil || !sourceBackedUp {
				return
			}
			rollbackErr := rollbackUpdatedSource(update.Source, update.StagedSource, backupSource, sourcePublished)
			if rollbackErr != nil {
				result.PreserveStagedSource = true
				err = errors.Join(err, rollbackErr)
			}
		}()
		if err := renameUpdatePath(update.StagedSource, update.Source); err != nil {
			return updateResult{}, fmt.Errorf("发布 canonical source update: %w", err)
		}
		sourcePublished = true
	}
	activeDir := filepath.Dir(active)
	nextExe := filepath.Join(activeDir, "steamai.next.exe")
	if exists, pathErr := pathExists(nextExe); pathErr != nil || exists {
		return updateResult{}, errors.New("待切换 steamai.next.exe 已存在")
	}
	if err := installExecutable(update.Executable, nextExe); err != nil {
		return updateResult{}, err
	}
	installedSHA, hashErr := hashUpdateFile(nextExe)
	if hashErr != nil || installedSHA != update.ExecutableSHA256 {
		_ = os.Remove(nextExe)
		return updateResult{}, errors.New("copied update executable SHA-256 不匹配")
	}
	oldVersion, oldVersionErr := queryRegistryString(productKey, installedVersionValue)
	oldVersionExists := oldVersionErr == nil
	if oldVersionErr != nil && !errors.Is(oldVersionErr, syscall.ERROR_FILE_NOT_FOUND) {
		_ = os.Remove(nextExe)
		return updateResult{}, oldVersionErr
	}
	previousExe := filepath.Join(activeDir, "steamai.previous.exe")
	if err := os.Remove(previousExe); err != nil && !os.IsNotExist(err) {
		_ = os.Remove(nextExe)
		return updateResult{}, fmt.Errorf("清理旧 steamai.previous.exe: %w", err)
	}
	if err := renameUpdatePath(active, previousExe); err != nil {
		_ = os.Remove(nextExe)
		return updateResult{}, fmt.Errorf("切换当前 steamai.exe: %w", err)
	}
	if err := renameUpdatePath(nextExe, active); err != nil {
		publishErr := fmt.Errorf("发布新版 steamai.exe: %w", err)
		if restoreErr := renameUpdatePath(previousExe, active); restoreErr != nil {
			return updateResult{}, errors.Join(publishErr, fmt.Errorf("恢复旧 steamai.exe 失败；旧版保留于 %s: %w", previousExe, restoreErr))
		}
		return updateResult{}, publishErr
	}
	if err := setUpdateVersion(productKey, installedVersionValue, update.Version, syscall.REG_SZ); err != nil {
		activationErr := fmt.Errorf("写入 installed version: %w", err)
		executableRollbackErr := rollbackUpdatedExecutable(active, previousExe)
		if executableRollbackErr != nil {
			sourceBackedUp = false
			result = updateResult{CleanupPath: backupSource, PreserveStagedSource: update.ReplaceSource}
		}
		var registryRollbackErr error
		if oldVersionExists {
			if restoreErr := setRegistryString(productKey, installedVersionValue, oldVersion, syscall.REG_SZ); restoreErr != nil {
				registryRollbackErr = fmt.Errorf("恢复旧 installed version: %w", restoreErr)
			}
		} else if restoreErr := deleteRegistryValue(productKey, installedVersionValue); restoreErr != nil {
			registryRollbackErr = fmt.Errorf("删除未完成的 installed version: %w", restoreErr)
		}
		return result, errors.Join(activationErr, executableRollbackErr, registryRollbackErr)
	}
	sourceBackedUp = false
	return updateResult{CleanupPath: backupSource}, nil
}

func rollbackUpdatedExecutable(active, previous string) error {
	if err := removeUpdatePath(active); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("移除未完成的新版 steamai.exe %s 失败；新版保留于 %s，旧版保留于 %s: %w", active, active, previous, err)
	}
	if err := renameUpdatePath(previous, active); err != nil {
		return fmt.Errorf("恢复旧 steamai.exe 失败；旧版保留于 %s: %w", previous, err)
	}
	return nil
}

func rollbackUpdatedSource(source, staged, backup string, published bool) error {
	var rollbackErr error
	if published {
		if err := renameUpdatePath(source, staged); err != nil {
			rollbackErr = errors.Join(rollbackErr, fmt.Errorf("保留已发布的新 canonical source %s: %w", staged, err))
			return fmt.Errorf("canonical source rollback 不完整；旧 source 保留于 %s，新 source 保留于 %s: %w", backup, source, rollbackErr)
		}
	}
	if err := renameUpdatePath(backup, source); err != nil {
		rollbackErr = errors.Join(rollbackErr, fmt.Errorf("恢复旧 canonical source %s: %w", source, err))
	}
	if rollbackErr != nil {
		return fmt.Errorf("canonical source rollback 不完整；旧 source 保留于 %s，新 source 保留于 %s: %w", backup, staged, rollbackErr)
	}
	return nil
}

func (nativePlatform) Uninstall(currentExecutable string) (uninstallResult, error) {
	active, err := (nativePlatform{}).ActiveExecutable()
	if err != nil {
		return uninstallResult{}, err
	}
	active, err = filepath.Abs(active)
	if err != nil {
		return uninstallResult{}, err
	}
	currentExecutable, err = filepath.Abs(currentExecutable)
	if err != nil {
		return uninstallResult{}, err
	}
	if !sameExecutablePath(active, currentExecutable) || !sameExistingFile(active, currentExecutable) {
		return uninstallResult{}, errors.New("uninstall 必须由 setup 安装的 steamai.exe 执行")
	}
	productKey, err := openRegistryKey(syscall.HKEY_CURRENT_USER, installRegistrySubkey, syscall.KEY_READ|syscall.KEY_WRITE)
	if err != nil {
		return uninstallResult{}, err
	}
	source, sourceErr := queryRegistryString(productKey, canonicalSourceValue)
	if sourceErr != nil && !errors.Is(sourceErr, syscall.ERROR_FILE_NOT_FOUND) {
		syscall.RegCloseKey(productKey)
		return uninstallResult{}, sourceErr
	}
	envKey, err := openRegistryKey(syscall.HKEY_CURRENT_USER, userEnvironmentSubkey, syscall.KEY_READ|syscall.KEY_WRITE)
	if err != nil {
		syscall.RegCloseKey(productKey)
		return uninstallResult{}, err
	}
	pathValue, pathErr := queryRegistryString(envKey, userPathValue)
	if pathErr != nil && !errors.Is(pathErr, syscall.ERROR_FILE_NOT_FOUND) {
		syscall.RegCloseKey(envKey)
		syscall.RegCloseKey(productKey)
		return uninstallResult{}, pathErr
	}
	installedVersion, versionErr := queryRegistryString(productKey, installedVersionValue)
	if versionErr != nil && !errors.Is(versionErr, syscall.ERROR_FILE_NOT_FOUND) {
		syscall.RegCloseKey(envKey)
		syscall.RegCloseKey(productKey)
		return uninstallResult{}, versionErr
	}
	pathAdded, pathAddedErr := queryRegistryString(productKey, pathAddedValue)
	if pathAddedErr != nil && !errors.Is(pathAddedErr, syscall.ERROR_FILE_NOT_FOUND) {
		syscall.RegCloseKey(envKey)
		syscall.RegCloseKey(productKey)
		return uninstallResult{}, pathAddedErr
	}
	newPath, removedPath := removePathListEntry(pathValue, filepath.Dir(active))
	removedPath = removedPath && pathAdded == "true"
	if removedPath {
		if err := setRegistryString(envKey, userPathValue, newPath, syscall.REG_EXPAND_SZ); err != nil {
			syscall.RegCloseKey(envKey)
			syscall.RegCloseKey(productKey)
			return uninstallResult{}, err
		}
		if err := broadcastEnvironmentChange(); err != nil {
			_ = setRegistryString(envKey, userPathValue, pathValue, syscall.REG_EXPAND_SZ)
			syscall.RegCloseKey(envKey)
			syscall.RegCloseKey(productKey)
			return uninstallResult{}, err
		}
	}
	syscall.RegCloseKey(envKey)
	activeDir := filepath.Dir(active)
	retiredExe := filepath.Join(activeDir, "steamai.uninstalling.exe")
	helperExe := filepath.Join(activeDir, ".steamai-uninstall-helper-"+strconv.Itoa(os.Getpid())+".exe")
	for _, path := range []string{retiredExe, helperExe} {
		if exists, pathErr := pathExists(path); pathErr != nil || exists {
			syscall.RegCloseKey(productKey)
			if removedPath {
				_ = restoreUserPath(pathValue)
			}
			return uninstallResult{}, errors.New("待清理 uninstall 文件已存在")
		}
	}
	if err := installExecutable(active, helperExe); err != nil {
		syscall.RegCloseKey(productKey)
		if removedPath {
			_ = restoreUserPath(pathValue)
		}
		return uninstallResult{}, fmt.Errorf("准备原生 uninstall helper: %w", err)
	}
	if err := os.Rename(active, retiredExe); err != nil {
		_ = os.Remove(helperExe)
		syscall.RegCloseKey(productKey)
		if removedPath {
			_ = restoreUserPath(pathValue)
		}
		return uninstallResult{}, fmt.Errorf("准备卸载当前 steamai.exe: %w", err)
	}
	for _, name := range []string{canonicalSourceValue, installedVersionValue, pathAddedValue} {
		if err := deleteRegistryValue(productKey, name); err != nil {
			_ = os.Rename(retiredExe, active)
			_ = os.Remove(helperExe)
			if removedPath {
				_ = restoreUserPath(pathValue)
			}
			syscall.RegCloseKey(productKey)
			return uninstallResult{}, fmt.Errorf("删除安装定位: %w", err)
		}
	}
	cleanup, err := startUninstallCleanup(helperExe, os.Getpid(), []string{
		retiredExe,
		filepath.Join(activeDir, "steamai.previous.exe"),
		filepath.Join(activeDir, "steamai.next.exe"),
	})
	if err != nil {
		_ = setRegistryString(productKey, canonicalSourceValue, source, syscall.REG_SZ)
		if versionErr == nil {
			_ = setRegistryString(productKey, installedVersionValue, installedVersion, syscall.REG_SZ)
		}
		_ = setRegistryString(productKey, pathAddedValue, pathAdded, syscall.REG_SZ)
		_ = os.Rename(retiredExe, active)
		_ = os.Remove(helperExe)
		if removedPath {
			_ = restoreUserPath(pathValue)
		}
		syscall.RegCloseKey(productKey)
		return uninstallResult{}, err
	}
	syscall.RegCloseKey(productKey)
	_ = deleteRegistryKey(syscall.HKEY_CURRENT_USER, installRegistrySubkey)
	_ = cleanup.Release()
	return uninstallResult{Source: source, CleanupDeferred: true, CleanupHelper: helperExe}, nil
}

func sameExistingFile(left, right string) bool {
	leftInfo, leftErr := os.Stat(left)
	rightInfo, rightErr := os.Stat(right)
	return leftErr == nil && rightErr == nil && os.SameFile(leftInfo, rightInfo)
}

func restoreUserPath(value string) error {
	key, err := openRegistryKey(syscall.HKEY_CURRENT_USER, userEnvironmentSubkey, syscall.KEY_READ|syscall.KEY_WRITE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)
	if err := setRegistryString(key, userPathValue, value, syscall.REG_EXPAND_SZ); err != nil {
		return err
	}
	return broadcastEnvironmentChange()
}

func startUninstallCleanup(executable string, parentPID int, paths []string) (*os.Process, error) {
	args := []string{"__uninstall-cleanup", "--parent-pid", strconv.Itoa(parentPID)}
	for _, path := range paths {
		args = append(args, "--path", path)
	}
	cmd := exec.Command(executable, args...)
	cmd.Dir = filepath.Dir(executable)
	cmd.Env = withoutEnvironment(os.Environ(), "CLAUDECODE")
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createUnicodeEnv}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd.Process, nil
}

func deleteRegistryKey(root syscall.Handle, subkey string) error {
	name, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return err
	}
	result, _, _ := procRegDeleteKeyW.Call(uintptr(root), uintptr(unsafe.Pointer(name)))
	if result != 0 && syscall.Errno(result) != syscall.ERROR_FILE_NOT_FOUND {
		return syscall.Errno(result)
	}
	return nil
}

func (nativePlatform) CaseIdentity(path string) (string, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	handle, err := syscall.CreateFile(
		name,
		0,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(handle)
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		return "", err
	}
	return fmt.Sprintf("%08x:%08x%08x", info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow), nil
}

func (nativePlatform) AcquireCommander(name string) (commanderLease, error) {
	return acquireNamedMutex(name, errCommanderRunning, false)
}

func (nativePlatform) AcquireCanonicalMutation(name string) (commanderLease, error) {
	return acquireNamedMutex(name, errCanonicalMutationRunning, false)
}

func acquireNamedMutex(name string, duplicateErr error, inheritable bool) (commanderLease, error) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return commanderLease{}, err
	}
	security := syscall.SecurityAttributes{Length: uint32(unsafe.Sizeof(syscall.SecurityAttributes{}))}
	if inheritable {
		security.InheritHandle = 1
	}
	handle, _, callErr := procCreateMutexW.Call(uintptr(unsafe.Pointer(&security)), 0, uintptr(unsafe.Pointer(namePtr)))
	if handle == 0 {
		return commanderLease{}, callErr
	}
	if errors.Is(callErr, syscall.ERROR_ALREADY_EXISTS) {
		_ = syscall.CloseHandle(syscall.Handle(handle))
		return commanderLease{}, duplicateErr
	}
	return commanderLease{
		handle:  handle,
		release: func() { _ = syscall.CloseHandle(syscall.Handle(handle)) },
	}, nil
}

// 每个 Commander 或正式成员有自己的 Job。只要本次启动器退出（包括被关窗），
// Windows 就收掉仍在这个 Job 里的会话和工具，不依赖 CLI 执行退出回调。
func (nativePlatform) RunAttached(spec processSpec, stdin io.Reader, stdout, stderr io.Writer) error {
	std, err := standardHandles(stdin, stdout, stderr)
	defer closeHandles(std[:]) // 包括复制部分标准句柄后失败的路径。
	if err != nil {
		return err
	}
	if spec.Env == nil {
		spec.Env = os.Environ()
	}
	spec.Env = withoutEnvironment(spec.Env, memberWindowAddressEnv, memberHandoffEnv)
	var handoff memberHandoff
	pane, socket := sessionEnvValue(spec.Env, weztermPaneEnv), sessionEnvValue(spec.Env, weztermSocketEnv)
	if spec.FormalMember && pane != "" && socket != "" {
		// mux server 的配置域可能不同；入口必须绑定实际传给该成员的环境。
		slot, err := memberHandoffKey(spec.Dir, sessionEnvValue(spec.Env, "CLAUDE_CONFIG_DIR"), socket)
		if err != nil {
			return err
		}
		var closeHandoff func()
		handoff, closeHandoff, err = newMemberHandoff(slot, pane)
		if err != nil {
			return err
		}
		defer closeHandoff()
		spec.Env = append(spec.Env, memberHandoffEnv+"="+handoff.receipt)
	} else if spec.FormalMember {
		// 独立控制台没有可换班的标签，仍是成员；这个标记不是有效回执。
		spec.Env = append(spec.Env, memberHandoffEnv+"=no-pane")
	}
	// 已有 mux 由 WezTerm server 独立建 pane；其它情况只让本启动器代开经过校验的成员窗口。
	if spec.OpenMemberWindow != nil {
		route := memberWindowWeztermMux
		if !sessionUsesWeztermMux(spec.Env) {
			address, closeServer, err := serveMemberWindows(spec.OpenMemberWindow)
			if err != nil {
				return fmt.Errorf("建立本会话成员窗口入口: %w", err)
			}
			defer closeServer()
			route = address
		}
		spec.Env = append(spec.Env, memberWindowAddressEnv+"="+route)
	}
	job, err := createSessionJob()
	if err != nil {
		return fmt.Errorf("建立会话进程组: %w", err)
	}
	defer syscall.CloseHandle(job) // 唯一的 Job 句柄不传给会话；最后关闭时清理其余工具。
	info, err := createSuspendedInJob(spec, std, job)
	if err != nil {
		return fmt.Errorf("启动会话: %w", err)
	}
	process, thread := info.Process, info.Thread
	defer syscall.CloseHandle(thread)
	defer syscall.CloseHandle(process)
	if spec.CommanderLock != 0 {
		self, _ := syscall.GetCurrentProcess()
		var childLock syscall.Handle
		if err := syscall.DuplicateHandle(self, syscall.Handle(spec.CommanderLock), process, &childLock, 0, false, syscall.DUPLICATE_SAME_ACCESS); err != nil {
			return fmt.Errorf("移交 Commander 单实例锁: %w", err)
		}
	}
	if previous, _, callErr := procResumeThread.Call(uintptr(thread)); previous == 0xffffffff {
		return fmt.Errorf("恢复会话运行: %w", callErr)
	}
	if handoff.retire != 0 {
		handles := [...]syscall.Handle{process, handoff.retire}
		state, _, callErr := procMemberWindowWaitForMultiple.Call(2, uintptr(unsafe.Pointer(&handles[0])), 0, uintptr(syscall.INFINITE))
		switch state {
		case syscall.WAIT_OBJECT_0 + 1:
			return nil // 本次旧成员已停笔并确认换班；按原退出路径仅关闭自己的 Job，正常退出该标签。
		case syscall.WAIT_OBJECT_0:
		default:
			return fmt.Errorf("等待成员退出: %w", callErr)
		}
	} else if _, err := syscall.WaitForSingleObject(process, syscall.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := syscall.GetExitCodeProcess(process, &code); err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("exit status %d", code)
	}
	return nil
}

// standardHandles 把 stdio 复制成可继承句柄交给 handle list；nil 连接空设备。
func standardHandles(stdin io.Reader, stdout, stderr io.Writer) ([3]syscall.Handle, error) {
	self, _ := syscall.GetCurrentProcess()
	var (
		handles [3]syscall.Handle
		null    *os.File
	)
	defer func() {
		if null != nil {
			_ = null.Close()
		}
	}()
	for i, target := range []any{stdin, stdout, stderr} {
		var source syscall.Handle
		switch value := target.(type) {
		case nil:
			if null == nil {
				opened, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
				if err != nil {
					return handles, err
				}
				null = opened
			}
			source = syscall.Handle(null.Fd())
		case *os.File:
			source = syscall.Handle(value.Fd())
		default:
			return handles, errors.New("会话的标准输入输出必须是文件")
		}
		if err := syscall.DuplicateHandle(self, source, self, &handles[i], 0, true, syscall.DUPLICATE_SAME_ACCESS); err != nil {
			return handles, err
		}
	}
	return handles, nil
}

func closeHandles(handles []syscall.Handle) {
	for _, handle := range handles {
		if handle != 0 {
			_ = syscall.CloseHandle(handle)
		}
	}
}

func createSessionJob() (syscall.Handle, error) {
	job, _, callErr := procCreateJobObjectW.Call(0, 0)
	if job == 0 {
		return 0, callErr
	}
	limit := jobObjectExtendedLimitInformation{}
	// 不允许 breakaway：否则 Git Bash 等工具可以把自己的子进程留在组外。
	limit.Basic.LimitFlags = jobObjectLimitKillOnJobClose
	ok, _, callErr := procSetInformationJobObject.Call(job, jobObjectExtendedLimitInfoClass, uintptr(unsafe.Pointer(&limit)), unsafe.Sizeof(limit))
	if ok == 0 {
		_ = syscall.CloseHandle(syscall.Handle(job))
		return 0, callErr
	}
	return syscall.Handle(job), nil
}

// createSuspendedInJob 用 STARTUPINFOEX 原子地把新进程挂起创建并放入 job，只继承给定句柄。
func createSuspendedInJob(spec processSpec, std [3]syscall.Handle, job syscall.Handle) (syscall.ProcessInformation, error) {
	var info syscall.ProcessInformation
	attributes, err := newProcAttributeList(2)
	if err != nil {
		return info, err
	}
	// Windows 的属性列表保存了 value 指针，直到 DeleteProcThreadAttributeList 才不再借用。
	var pinned runtime.Pinner
	pinned.Pin(&std[0])
	pinned.Pin(&job)
	defer pinned.Unpin()
	defer attributes.close()
	if err := attributes.set(procThreadAttributeHandleList, unsafe.Pointer(&std[0]), unsafe.Sizeof(std)); err != nil {
		return info, err
	}
	if err := attributes.set(procThreadAttributeJobList, unsafe.Pointer(&job), unsafe.Sizeof(job)); err != nil {
		return info, err
	}
	startup := startupInfoEx{}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	startup.Flags = startfUseStdHandles
	startup.StdInput, startup.StdOutput, startup.StdErr = std[0], std[1], std[2]
	startup.AttributeList = attributes.pointer()
	return createSessionProcess(spec, &startup.StartupInfo, true, createSuspended|extendedStartupInfoPresent)
}

// procAttributeList 是 STARTUPINFOEX 的 PROC_THREAD_ATTRIBUTE_LIST。
type procAttributeList struct {
	data []uintptr
}

func newProcAttributeList(maximum uint32) (*procAttributeList, error) {
	var size uintptr
	procInitializeProcThreadAttributeList.Call(0, uintptr(maximum), 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return nil, errors.New("InitializeProcThreadAttributeList 未返回缓冲区大小")
	}
	list := &procAttributeList{data: make([]uintptr, (size+unsafe.Sizeof(uintptr(0))-1)/unsafe.Sizeof(uintptr(0)))}
	ok, _, callErr := procInitializeProcThreadAttributeList.Call(uintptr(unsafe.Pointer(&list.data[0])), uintptr(maximum), 0, uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return nil, callErr
	}
	return list, nil
}

func (l *procAttributeList) set(attribute uintptr, value unsafe.Pointer, size uintptr) error {
	ok, _, callErr := procUpdateProcThreadAttribute.Call(uintptr(unsafe.Pointer(&l.data[0])), 0, attribute, uintptr(value), size, 0, 0)
	if ok == 0 {
		return callErr
	}
	return nil
}

func (l *procAttributeList) pointer() uintptr { return uintptr(unsafe.Pointer(&l.data[0])) }

func (l *procAttributeList) close() {
	procDeleteProcThreadAttributeList.Call(uintptr(unsafe.Pointer(&l.data[0])))
}

func (nativePlatform) OpenVisible(spec processSpec) error {
	// WezTerm 会话内优先复用当前窗口新标签（其次明确的新窗口）；失败按合同
	// 如实报诊断，不静默换 terminal。无 WezTerm 痕迹时保留原生可见 console 路径。
	if handled, err := openVisibleWezTerm(spec); handled || err != nil {
		return err
	}
	return startIndependentMember(spec, createNewConsole)
}

// 由会话 Job 外的 STeamAI 启动器创建成员窗口，不要求普通工具有脱离 Job 的权限。
func startIndependentMember(spec processSpec, windowFlags uint32) error {
	startup := syscall.StartupInfo{Cb: uint32(unsafe.Sizeof(syscall.StartupInfo{}))}
	process, err := createSessionProcess(spec, &startup, false, windowFlags)
	if err != nil {
		return fmt.Errorf("打开独立成员窗口: %w", err)
	}
	_ = syscall.CloseHandle(process.Thread)
	_ = syscall.CloseHandle(process.Process)
	return nil
}

func createSessionProcess(spec processSpec, startup *syscall.StartupInfo, inherit bool, flags uint32) (syscall.ProcessInformation, error) {
	var info syscall.ProcessInformation
	app, err := syscall.UTF16PtrFromString(spec.Path)
	if err != nil {
		return info, err
	}
	parts := []string{syscall.EscapeArg(spec.Path)}
	for _, arg := range spec.Args {
		parts = append(parts, syscall.EscapeArg(arg))
	}
	command, err := syscall.UTF16PtrFromString(strings.Join(parts, " "))
	if err != nil {
		return info, err
	}
	var dir *uint16
	if spec.Dir != "" {
		if dir, err = syscall.UTF16PtrFromString(spec.Dir); err != nil {
			return info, err
		}
	}
	if spec.Env == nil {
		spec.Env = os.Environ()
	}
	env, err := windowsEnvironmentBlock(spec.Env)
	if err != nil {
		return info, err
	}
	err = syscall.CreateProcess(app, command, nil, nil, inherit, flags|createUnicodeEnv, &env[0], dir, startup, &info)
	return info, err
}

func rejectReparse(path string) error {
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attributes, err := syscall.GetFileAttributes(ptr)
	if err != nil {
		return err
	}
	if attributes&fileAttributeReparse != 0 {
		return errors.New("拒绝 symlink/junction/reparse 路径")
	}
	return nil
}

func ensureInstallTarget(source, target string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if current, err := os.ReadFile(target); err == nil {
		if bytes.Equal(current, data) {
			return nil
		}
		return errors.New("已安装的 steamai.exe 内容不同；setup 不会静默覆盖，请运行 steamai update")
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func installExecutable(source, target string) error {
	if err := ensureInstallTarget(source, target); err != nil {
		return err
	}
	if _, err := os.Stat(target); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	temporaryFile, err := os.CreateTemp(filepath.Dir(target), ".steamai-install-*.new")
	if err != nil {
		return err
	}
	temporary := temporaryFile.Name()
	defer os.Remove(temporary)
	if _, err := temporaryFile.Write(data); err != nil {
		temporaryFile.Close()
		return err
	}
	if err := temporaryFile.Close(); err != nil {
		return err
	}
	if err := os.Chmod(temporary, 0o755); err != nil {
		return err
	}
	if err := os.Link(temporary, target); err != nil {
		return err
	}
	return nil
}

func broadcastEnvironmentChange() error {
	parameter, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return err
	}
	const (
		hwndBroadcast   = 0xffff
		wmSettingChange = 0x001a
		smtoAbortIfHung = 0x0002
	)
	var result uintptr
	ok, _, callErr := procSendMessageTimeout.Call(
		hwndBroadcast,
		wmSettingChange,
		0,
		uintptr(unsafe.Pointer(parameter)),
		smtoAbortIfHung,
		5000,
		uintptr(unsafe.Pointer(&result)),
	)
	if ok == 0 {
		return fmt.Errorf("广播 PATH 更新: %w", callErr)
	}
	return nil
}

func openRegistryKey(root syscall.Handle, subkey string, access uint32) (syscall.Handle, error) {
	name, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return 0, err
	}
	var key syscall.Handle
	if err := syscall.RegOpenKeyEx(root, name, 0, access, &key); err != nil {
		return 0, err
	}
	return key, nil
}

func createRegistryKey(root syscall.Handle, subkey string, access uint32) (syscall.Handle, error) {
	name, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return 0, err
	}
	var key syscall.Handle
	var disposition uint32
	result, _, callErr := procRegCreateKeyExW.Call(
		uintptr(root), uintptr(unsafe.Pointer(name)), 0, 0, regOptionNonVolatile,
		uintptr(access), 0, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&disposition)),
	)
	if result != 0 {
		return 0, syscall.Errno(result)
	}
	if disposition != regCreatedNewKey && disposition != regOpenExistingKey {
		syscall.RegCloseKey(key)
		return 0, errors.New("注册表返回未知创建状态")
	}
	_ = callErr
	return key, nil
}

func queryRegistryString(key syscall.Handle, name string) (string, error) {
	valueName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", err
	}
	var valueType uint32
	var size uint32
	if err := syscall.RegQueryValueEx(key, valueName, nil, &valueType, nil, &size); err != nil {
		return "", err
	}
	if valueType != syscall.REG_SZ && valueType != syscall.REG_EXPAND_SZ {
		return "", errors.New("注册表字符串类型无效")
	}
	if size == 0 {
		return "", nil
	}
	buffer := make([]byte, size)
	if err := syscall.RegQueryValueEx(key, valueName, nil, &valueType, &buffer[0], &size); err != nil {
		return "", err
	}
	values := make([]uint16, len(buffer)/2)
	for i := range values {
		values[i] = binary.LittleEndian.Uint16(buffer[i*2:])
	}
	return syscall.UTF16ToString(values), nil
}

func deleteRegistryValue(key syscall.Handle, name string) error {
	valueName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	result, _, _ := procRegDeleteValueW.Call(uintptr(key), uintptr(unsafe.Pointer(valueName)))
	if result != 0 && syscall.Errno(result) != syscall.ERROR_FILE_NOT_FOUND {
		return syscall.Errno(result)
	}
	return nil
}

func setRegistryString(key syscall.Handle, name, value string, valueType uint32) error {
	valueName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	encoded, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	result, _, _ := procRegSetValueExW.Call(
		uintptr(key), uintptr(unsafe.Pointer(valueName)), 0, uintptr(valueType),
		uintptr(unsafe.Pointer(&encoded[0])), uintptr(len(encoded)*2),
	)
	if result != 0 {
		return syscall.Errno(result)
	}
	return nil
}

func windowsEnvironmentBlock(env []string) ([]uint16, error) {
	env = append([]string(nil), env...)
	sort.Slice(env, func(i, j int) bool {
		leftKey, _, _ := strings.Cut(env[i], "=")
		rightKey, _, _ := strings.Cut(env[j], "=")
		return strings.ToUpper(leftKey) < strings.ToUpper(rightKey)
	})
	block := make([]uint16, 0)
	for _, entry := range env {
		encoded, err := syscall.UTF16FromString(entry)
		if err != nil {
			return nil, err
		}
		block = append(block, encoded...)
	}
	return append(block, 0), nil
}
