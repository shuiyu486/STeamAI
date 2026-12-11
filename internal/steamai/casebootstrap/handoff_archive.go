package casebootstrap

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrHandoffEmpty = errors.New("交接段没有可归档的正文")
	// ErrHandoffChanged：归档期间别的写者改了主档。
	ErrHandoffChanged = errors.New("项目说明在归档期间被改动")
	// ErrHandoffFence：交接正文读完代码块还没闭合，分不清交接段到哪里结束。
	ErrHandoffFence = errors.New("交接段里有没闭合的代码块，分不清交接段到哪里结束，未改动")
)

// archiveStepHook 仅供测试：归档件写好后、替换主档前调用，用来注入并发改动。
var archiveStepHook func()

// archiveNow 给归档件取名用；测试里换成固定时刻来造同名。
var archiveNow = time.Now

// archiveReplaceWait 是主档正被别的进程读取时等待替换的最长时间；测试里调小。
var archiveReplaceWait = 2 * time.Second

// HandoffArchive 是一次交接归档的结果；路径相对项目根，字符数不含 BOM。
type HandoffArchive struct {
	ArchiveRel                             string
	ArchivedChars, BeforeChars, AfterChars int
}

// ArchiveHandoff 把主档「## Commander 交接」段的现有正文逐字挪进 .steamai-vnext/archive/，该段只留一行
// 归档指针。只搬文件、不判断内容：留什么、新交接怎么写由 Commander 决定。先写好归档件并回读核对，
// 再确认主档自读取后没被改动，最后同卷原子替换主档；任何一步不满足都不动主档。
func ArchiveHandoff(caseRoot string) (HandoffArchive, error) {
	var result HandoffArchive
	caseRoot, err := filepath.Abs(caseRoot)
	if err != nil {
		return result, err
	}
	path := filepath.Join(caseRoot, filepath.FromSlash(caseMarkerRel))
	raw, err := readPlainDoc(caseRoot, path)
	if err != nil {
		return result, fmt.Errorf("读不出项目说明 %s（%s）", caseMarkerRel, cause(err))
	}
	head, body, tail, nl, err := splitCommanderHandoff(raw)
	if err != nil {
		return result, err
	}
	if !handoffArchiveable(body) {
		return result, ErrHandoffEmpty
	}
	archive := bytes.Join([][]byte{
		[]byte("# Commander 交接历史归档" + nl + nl),
		[]byte("> 主档 `.steamai-vnext/CLAUDE.md` 的「## Commander 交接」段在归档时的原文，逐字未改。" +
			"现行交接以主档为准；追溯时按关键词检索，不通读。" + nl + nl),
		[]byte("## Commander 交接（归档原文）" + nl),
		body, []byte(nl),
	}, nil)
	archiveDir := filepath.Join(caseRoot, ".steamai-vnext", "archive")
	if err := os.Mkdir(archiveDir, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		return result, fmt.Errorf("建不出归档目录 .steamai-vnext/archive（%s），主档未动", cause(err))
	}
	if err := requirePlainPath(caseRoot, archiveDir, true); err != nil {
		return result, errors.New(".steamai-vnext/archive 不是项目内的普通目录，主档未动")
	}
	// 以独占创建的结果选名，不以「刚才还不存在」判断，也不清理别人的同名文件。
	base := "CLAUDE-交接归档-" + archiveNow().Format("20060102-150405")
	name := base + ".md"
	for n := 2; ; n++ {
		err := writeUpgradeStaged(filepath.Join(archiveDir, name), archive)
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrExist) {
			return result, fmt.Errorf("写不出归档件 %s（%s），主档未动", name, cause(err))
		}
		name = base + "-" + strconv.Itoa(n) + ".md"
	}
	archiveRel := ".steamai-vnext/archive/" + name
	result.ArchiveRel = archiveRel
	pointer := archivePointerPrefix + name + "`；追溯时按关键词检索，不通读。当前交接由 Commander 在本段重新写。）"
	// 指针行之后还有别的段时留一个空行，段与段之间不贴在一起。
	updated := bytes.Join([][]byte{head, []byte(pointer), []byte(nl)}, nil)
	if len(tail) > 0 {
		updated = append(updated, nl...)
	}
	updated = append(updated, tail...)
	staged := filepath.Join(filepath.Dir(path), "CLAUDE.md.archive-"+strconv.FormatInt(time.Now().UnixNano(), 10)+".tmp")
	if err := writeUpgradeStaged(staged, updated); err != nil {
		return result, fmt.Errorf("写不出新的项目说明（%s），主档未动；旧交接原文已在 %s", cause(err), archiveRel)
	}
	if archiveStepHook != nil {
		archiveStepHook()
	}
	// 普通只读句柄可能暂时不共享删除；每一次尝试都重新核对旧内容，不覆盖等待期间的改动。
	until := time.Now().Add(archiveReplaceWait)
	before := hashBytes(raw)
	for {
		var got string
		got, err = upgradeFileHash(path)
		if err == nil {
			if got != before {
				err = ErrHandoffChanged
			} else {
				err = replaceFile(staged, path)
			}
		}
		if err == nil {
			break
		}
		if !replaceRetryable(err) || !time.Now().Before(until) {
			if cleanup := os.Remove(staged); cleanup != nil && !errors.Is(cleanup, os.ErrNotExist) {
				err = errors.Join(err, fmt.Errorf("清理 %s 失败：%s", filepath.Base(staged), cause(cleanup)))
			}
			return result, fmt.Errorf("替换项目说明失败：%w，主档未动；旧交接原文已在 %s", err, archiveRel)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got, err := upgradeFileHash(path); err != nil || got != hashBytes(updated) {
		return result, fmt.Errorf("替换后的项目说明与预期不一致；旧交接原文在 %s", archiveRel)
	}
	result.ArchivedChars, result.BeforeChars, result.AfterChars = utf8.RuneCount(body),
		utf8.RuneCount(bytes.TrimPrefix(raw, utf8BOM)), utf8.RuneCount(bytes.TrimPrefix(updated, utf8BOM))
	return result, nil
}

// archivePointerPrefix 是本工具留在交接段的指针行开头。
const archivePointerPrefix = "（历史交接已逐字归档到 `archive/"

// handoffArchiveable：交接段里除了空行和本工具留下的指针行，还有别的正文才值得归档。
func handoffArchiveable(body []byte) bool {
	for line := range bytes.SplitSeq(body, []byte("\n")) {
		text := strings.TrimSpace(string(line))
		if text != "" && !strings.HasPrefix(text, archivePointerPrefix) {
			return true
		}
	}
	return false
}

// splitCommanderHandoff 把主档分成三段字节：交接段标题行（含）之前、交接段正文、之后的其它段；
// nl 是标题行的换行。三段拼回去就是原文。
func splitCommanderHandoff(raw []byte) (head, body, tail []byte, nl string, err error) {
	start, end := -1, -1
	offset := 0
	fence := ""
	notUnique := errors.New("项目说明里找不到唯一的「## Commander 交接」段，未改动")
	for _, line := range splitMarkerLines(string(raw)) {
		pos := offset
		offset += len(line.text) + len(line.nl)
		s := line.text
		if pos == 0 {
			s = strings.TrimPrefix(s, string(utf8BOM))
		}
		text := strings.TrimLeft(s, " ")
		if len(s)-len(text) > 3 || text == "" {
			continue // 缩进代码不是顶层标题或围栏。
		}
		if text[0] == '`' || text[0] == '~' {
			n := 1
			for n < len(text) && text[n] == text[0] {
				n++
			}
			if n >= 3 {
				switch {
				case fence == "" && (text[0] == '~' || !strings.Contains(text[n:], "`")):
					fence = text[:n]
				case fence != "" && strings.HasPrefix(text[:n], fence) && strings.TrimSpace(text[n:]) == "":
					fence = ""
				}
			}
			continue
		}
		if fence != "" || !(text == "##" || strings.HasPrefix(text, "## ") || strings.HasPrefix(text, "##\t")) {
			continue
		}
		if start >= 0 && end < 0 {
			end = pos
		}
		if strings.TrimSpace(text[2:]) == commanderHandoffHeading {
			if start >= 0 {
				return nil, nil, nil, "", notUnique
			}
			start, nl = offset, line.nl
		}
	}
	if start < 0 {
		return nil, nil, nil, "", notUnique
	}
	if end < 0 {
		if fence != "" {
			return nil, nil, nil, "", ErrHandoffFence
		}
		end = len(raw)
	}
	return raw[:start], raw[start:end], raw[end:], nl, nil
}
