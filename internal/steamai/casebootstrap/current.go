package casebootstrap

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type snapshotMetadata struct {
	Schema         string
	Pack           string
	AuxPack        string
	Revision       string
	PackTree       string
	AuxPackTree    string
	CommonTree     string
	SourceDigest   string
	PayloadDigest  string
	Files          []SourceRecord
	ImmutableFiles []PlannedWrite
}

type CurrentIdentity struct {
	Pack          string
	AuxPack       string
	Revision      string
	PackTree      string
	AuxPackTree   string
	CommonTree    string
	SourceDigest  string
	PayloadDigest string
	TeamLimit     string // 当前项目的有效上限，按 execution+reviewer 表示。
	Roster        []RosterMember
}

// 升级使用刚经深验的同一份清单和项目说明，不重新读取一份可能不同的文件。
type currentSnapshot struct {
	metadata snapshotMetadata
	manifest []byte
	marker   []byte
	template []byte // 来自本次已验证的 immutable-files；最早的项目可以没有。
}

type RosterMember struct {
	Name  string
	Kind  string
	State string
	Ref   string
}

func ValidateCurrent(caseRoot string) error {
	_, err := InspectCurrent(caseRoot)
	return err
}

type currentIssue struct {
	section string
	err     error
	// reason 是直接给用户看的补充说明，只放固定文字；文件正文不进错误信息。
	reason string
	// note 表示项目仍然可用：启动器照常打开，把 err 的说明交给 Commander 处理。
	note bool
	// blocksMembers 表示名单或人数本身不可靠，修正前不从本项目启动成员。
	blocksMembers bool
}

func (e *currentIssue) Error() string { return e.err.Error() }
func (e *currentIssue) Unwrap() error { return e.err }

const (
	packSection      = ".steamai-vnext/pack-snapshot"
	immutableSection = "项目 skill 或 .steamai-vnext/contracts"
)

// LaunchNote 是启动时查到、但不阻止打开项目的问题。
type LaunchNote struct {
	// Text 可以直接给用户或 Commander 看：只有相对路径、成员名和固定文字。
	Text string
	// BlocksMembers 为 true 时名单或人数不可靠，修正前不从本项目启动成员。
	BlocksMembers bool
	// 两组核对各自在首个错误处停止，不能假定组内其他文件已经验过。
	UnverifiedSkill bool // 项目 skill 与合同
	UnverifiedPack  bool // 含 common 的固定包
}

// currentDirectories 与 currentFiles 是完整项目应有的框架目录和文件。缺了它们项目仍然可以打开，
// 只提示；snapshot.yml 例外，认不出它就无法确认这是哪个项目。
var (
	currentDirectories = []string{
		"contracts", "pack-snapshot", "members", "artifacts", "evidence", "findings", "reviews",
		"learnings/candidates", "learnings/patches",
	}
	currentFiles = []string{
		".steamai-vnext/CLAUDE.md", ".steamai-vnext/contracts/learning-feedback.md", snapshotRel,
		".steamai-vnext/artifacts/index.md", ".claude/skills/steamai/SKILL.md",
	}
)

// CurrentIssue 指出检查位置；容量诊断只含规范数字或固定格式说明，不带文件正文或业务内容。
func CurrentIssue(err error) string {
	issue, ok := errors.AsType[*currentIssue](err)
	if !ok {
		return "项目根目录或框架文件"
	}
	if capacity, ok := errors.AsType[teamLimitError](issue.err); ok {
		return issue.section + "：" + capacity.Error()
	}
	if issue.reason != "" {
		return issue.section + "（" + issue.reason + "）"
	}
	if pathErr, ok := errors.AsType[*os.PathError](issue.err); ok {
		return issue.section + "（" + pathErr.Err.Error() + "）"
	}
	return issue.section
}

// IssueDetail 是同一条问题的具体说明；不携带细节的检查仍只给出位置。
func IssueDetail(err error) string {
	if issue, ok := errors.AsType[*currentIssue](err); ok && issue.note {
		return issue.err.Error()
	}
	return CurrentIssue(err)
}

func InspectCurrent(caseRoot string) (CurrentIdentity, error) {
	return inspectCurrent(caseRoot, false, nil)
}

// InspectLaunch 供启动器和 check 使用：认得出本项目、也没有做到一半的更新，就返回 current；
// 其余问题不拦启动，逐条点名交给 Commander。更新、learning 与评测仍用 InspectCurrent 完全核对。
func InspectLaunch(caseRoot string) (CurrentIdentity, []LaunchNote, error) {
	result, err := inspectState(caseRoot, false)
	if err != nil {
		return CurrentIdentity{}, nil, err
	}
	notes := make([]LaunchNote, 0, len(result.issues))
	for _, issue := range result.issues {
		notes = append(notes, LaunchNote{
			Text: issue.err.Error(), BlocksMembers: issue.blocksMembers,
			UnverifiedSkill: issue.section == immutableSection, UnverifiedPack: issue.section == packSection,
		})
	}
	return result.id, notes, nil
}

type inspection struct {
	id       CurrentIdentity
	snapshot currentSnapshot
	issues   []*currentIssue
}

// inspectCurrent 是完全核对：任何一条待处理问题都算失败，按检查顺序返回第一条。
func inspectCurrent(caseRoot string, publishing bool, checked *currentSnapshot) (CurrentIdentity, error) {
	result, err := inspectState(caseRoot, publishing)
	if err != nil {
		return CurrentIdentity{}, err
	}
	if len(result.issues) > 0 {
		return CurrentIdentity{}, result.issues[0]
	}
	if checked != nil {
		*checked = result.snapshot
	}
	return result.id, nil
}

// inspectState 先确认这个目录是本版认得的 STeamAI 项目：框架状态目录和 snapshot 清单完好，也没有
// 做到一半的更新；认不出才返回错误。认出之后，文件内容、项目说明、名单和成员目录的问题只记进
// issues。这些内容由 Commander 维护，STeamAI 不写入也不清理，拦住启动只会拦住能修它的人。
func inspectState(caseRoot string, publishing bool) (inspection, error) {
	var result inspection
	caseRoot, err := filepath.Abs(caseRoot)
	if err != nil {
		return result, err
	}
	if err := requirePlainDirectory(caseRoot); err != nil {
		return result, err
	}
	stateRoot := filepath.Join(caseRoot, ".steamai-vnext")
	if err := requirePlainPath(caseRoot, stateRoot, true); err != nil {
		return result, &currentIssue{section: ".steamai-vnext", err: err}
	}
	if !publishing {
		if pending, err := exists(filepath.Join(stateRoot, upgradePendingDir)); err != nil || pending {
			return result, &currentIssue{section: ".steamai-vnext/.upgrade-pending", reason: "上次更新未收尾，请保留原件", err: errors.New("项目更新尚未收尾")}
		}
	}
	manifestPath := filepath.Join(caseRoot, filepath.FromSlash(snapshotRel))
	if err := requirePlainPath(caseRoot, manifestPath, false); err != nil {
		return result, &currentIssue{section: snapshotRel, err: err}
	}
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return result, &currentIssue{section: snapshotRel, err: err}
	}
	metadata, err := parseSnapshotBytes(manifest)
	if err != nil {
		return result, &currentIssue{section: snapshotRel, reason: "不是本版 STeamAI 认得的 snapshot 格式", err: err}
	}
	if metadata.Schema != "steamai-case-snapshot-v2" || !packNamePattern.MatchString(metadata.Pack) ||
		!hexIdentityPattern.MatchString(metadata.Revision) || !hexIdentityPattern.MatchString(metadata.PackTree) ||
		!hexIdentityPattern.MatchString(metadata.CommonTree) || !prefixedSHA256(metadata.SourceDigest) ||
		!prefixedSHA256(metadata.PayloadDigest) {
		return result, &currentIssue{section: snapshotRel, reason: "snapshot 的身份字段无效", err: errors.New("current snapshot identity 无效")}
	}

	var missing []string
	for _, rel := range currentDirectories {
		if err := requirePlainPath(caseRoot, filepath.Join(stateRoot, filepath.FromSlash(rel)), true); err != nil {
			missing = append(missing, ".steamai-vnext/"+rel)
		}
	}
	for _, rel := range currentFiles {
		if rel == snapshotRel {
			continue
		}
		if err := requirePlainPath(caseRoot, filepath.Join(caseRoot, filepath.FromSlash(rel)), false); err != nil {
			missing = append(missing, rel)
		}
	}
	if len(missing) > 0 {
		result.issues = append(result.issues, &currentIssue{section: "框架目录或文件", err: fmt.Errorf("框架目录或文件缺失、或不是普通目录和文件：%s", strings.Join(missing, "、")), note: true})
	}
	if err := validateSnapshotPayload(caseRoot, metadata); err != nil {
		result.issues = append(result.issues, &currentIssue{section: packSection, err: err, note: true})
	}
	template, immutableErr := validateImmutableFiles(caseRoot, metadata.ImmutableFiles)
	if immutableErr != nil {
		result.issues = append(result.issues, &currentIssue{section: immutableSection, err: immutableErr, note: true})
	}
	marker, err := os.ReadFile(filepath.Join(caseRoot, filepath.FromSlash(caseMarkerRel)))
	var limit string
	var roster []RosterMember
	switch {
	case err != nil:
		marker = nil
		result.issues = append(result.issues, &currentIssue{section: caseMarkerRel, err: fmt.Errorf("读不出项目说明 %s，没有核对名单与人数", caseMarkerRel), note: true, blocksMembers: true})
	case len(bytes.TrimSpace(marker)) == 0:
		result.issues = append(result.issues, &currentIssue{section: caseMarkerRel, err: errors.New("项目说明是空文件：名单、规则和交接都要先恢复"), note: true, blocksMembers: true})
	default:
		if immutableErr != nil {
			template = launchTeamLimitTemplate(caseRoot, marker)
		}
		if limit, err = markerTeamLimit(string(marker), template); err != nil {
			result.issues = append(result.issues, &currentIssue{section: caseMarkerRel, err: err, note: true, blocksMembers: true})
		}
		var markerIssues []*currentIssue
		var rosterRead bool
		roster, markerIssues, rosterRead = parseCaseMarker(string(marker), metadata, limit)
		result.issues = append(result.issues, markerIssues...)
		if rosterRead {
			if err := memberIssues(caseRoot, roster); err != nil {
				result.issues = append(result.issues, &currentIssue{section: ".steamai-vnext/members", err: err, note: true})
			}
		}
	}
	result.id = CurrentIdentity{
		Pack: metadata.Pack, AuxPack: metadata.AuxPack, Revision: metadata.Revision,
		PackTree: metadata.PackTree, AuxPackTree: metadata.AuxPackTree,
		CommonTree: metadata.CommonTree, SourceDigest: metadata.SourceDigest, PayloadDigest: metadata.PayloadDigest,
		TeamLimit: limit, Roster: roster,
	}
	result.snapshot = currentSnapshot{metadata: metadata, manifest: manifest, marker: marker, template: template}
	return result, nil
}

// launchTeamLimitTemplate 只在合同校验没通过时使用：模板可能被改动、损坏或缺失，而读上限行要知道
// 这一代项目有没有这一行。磁盘上的模板仍带占位符就用它；否则项目说明的 Case 边界里有合规的上限行
// 也按新模板处理；两处都没有才是没有上限行的旧项目，返回 nil。
func launchTeamLimitTemplate(caseRoot string, marker []byte) []byte {
	template := readableCaseTemplate(caseRoot)
	if templateHasTeamLimit(template) {
		return template
	}
	if _, err := markerTeamLimit(string(marker), []byte(teamLimitPlaceholder)); err == nil {
		return []byte(teamLimitPlaceholder)
	}
	return nil
}

// readableCaseTemplate 按磁盘现状读项目模板，读不到或不是普通文件时返回 nil。
func readableCaseTemplate(caseRoot string) []byte {
	path := filepath.Join(caseRoot, filepath.FromSlash(caseTemplateRel))
	if err := requirePlainPath(caseRoot, path, false); err != nil {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}

// cause 去掉系统错误里的绝对路径，只留原因。
func cause(err error) string {
	if pathErr, ok := errors.AsType[*os.PathError](err); ok {
		return pathErr.Err.Error()
	}
	return err.Error()
}

func prefixedSHA256(value string) bool {
	digest, ok := strings.CutPrefix(value, "sha256:")
	return ok && shaPattern.MatchString(digest)
}

// validateCaseMarkerText 是同一份解析的完全核对形态：Fresh 预览和升级要求项目说明毫无问题。
func validateCaseMarkerText(text string, metadata snapshotMetadata, limit string) ([]RosterMember, error) {
	roster, issues, _ := parseCaseMarker(text, metadata, limit)
	if len(issues) > 0 {
		return nil, issues[0].err
	}
	return roster, nil
}

// parseCaseMarker 核对项目说明顶部的身份行、Case 边界和「当前团队」表。身份行只是 snapshot.yml 的
// 转写，名单由 Commander 维护，STeamAI 不改它们，所以问题只逐条报出。limit 为空时不核对人数。
// 名单表本身读不出来时 rosterRead 为 false：此时拿残缺的名单去对照成员目录只会多报一串假问题。
func parseCaseMarker(text string, metadata snapshotMetadata, limit string) (roster []RosterMember, issues []*currentIssue, rosterRead bool) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.TrimSpace(text) == "" {
		return nil, []*currentIssue{{section: caseMarkerRel, err: errors.New("项目说明是空文件：名单、规则和交接都要先恢复"), note: true, blocksMembers: true}}, false
	}
	fields := map[string]string{}
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "- ") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(line, "- "), "：`")
		if ok && strings.HasSuffix(value, "`") {
			if _, exists := fields[key]; exists && (key == "Selected pack" || key == "Pack tree" || key == "Auxiliary pack" || key == "Auxiliary pack tree") {
				issues = append(issues, &currentIssue{section: caseMarkerRel, err: fmt.Errorf("项目说明里的 %s 出现了多次", key), note: true})
				continue
			}
			if fields[key] == "" {
				fields[key] = strings.TrimSuffix(value, "`")
			}
		}
	}
	mismatch := func(key string) *currentIssue {
		return &currentIssue{section: caseMarkerRel, err: fmt.Errorf("项目说明里的 %s 与 snapshot.yml 记录不一致", key), note: true}
	}
	for _, field := range [][2]string{
		{"Selected pack", metadata.Pack}, {"Source revision", metadata.Revision}, {"Pack tree", metadata.PackTree},
		{"Common tree", metadata.CommonTree}, {"Snapshot digest", metadata.PayloadDigest},
	} {
		if fields[field[0]] != field[1] {
			issues = append(issues, mismatch(field[0]))
		}
	}
	for _, field := range [][2]string{{"Auxiliary pack", metadata.AuxPack}, {"Auxiliary pack tree", metadata.AuxPackTree}} {
		value, present := fields[field[0]]
		if (metadata.AuxPack != "") != present || value != field[1] {
			issues = append(issues, mismatch(field[0]))
		}
	}
	var missing []string
	for _, key := range []string{"Case 名称", "授权范围", "禁止事项", "全局停止条件"} {
		if strings.TrimSpace(fields[key]) == "" {
			missing = append(missing, key)
		}
	}
	// 目标字段：现行模板为 "Case 目标"（研究/开发双交付），历史 case 物化为
	// "研究目标"；深验接受任一非空形态，不重写旧 case 文件。
	if strings.TrimSpace(fields["Case 目标"]) == "" && strings.TrimSpace(fields["研究目标"]) == "" {
		missing = append(missing, "Case 目标")
	}
	if len(missing) > 0 {
		issues = append(issues, &currentIssue{section: caseMarkerRel, err: fmt.Errorf("项目说明的 Case 边界缺少「%s」；补齐并经用户确认前不派工", strings.Join(missing, "、")), note: true, blocksMembers: true})
	}
	if strings.ContainsAny(fields["Case 名称"], "\r\n\x00") {
		issues = append(issues, &currentIssue{section: caseMarkerRel, err: errors.New("项目说明里的 Case 名称含有换行或空字符"), note: true})
	}
	lines := strings.Split(text, "\n")
	header := slices.IndexFunc(lines, func(line string) bool { return strings.TrimSpace(line) == markerRosterHeader })
	if header < 0 {
		issues = append(issues, &currentIssue{section: caseMarkerRel, err: errors.New("项目说明里找不到「当前团队」表"), note: true, blocksMembers: true})
		return nil, issues, false
	}
	var rows []string
	seen := map[string]bool{}
	activeExecution, activeReviewer := 0, 0
	for index, line := range lines[header+1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		// 表头之后第一条非表格行结束这张表；后文里的其它表格不是名单。
		if !strings.HasPrefix(trimmed, "|") {
			break
		}
		if strings.HasPrefix(trimmed, "|---") {
			continue
		}
		number := header + index + 2 // 在文件里的行号，从 1 数
		parts := strings.Split(trimmed, "|")
		if len(parts) != 6 {
			rows = append(rows, fmt.Sprintf("第 %d 行应为 4 列", number))
			continue
		}
		member := RosterMember{
			Name: strings.TrimSpace(parts[1]), Kind: strings.TrimSpace(parts[2]), State: strings.TrimSpace(parts[3]),
			Ref: strings.Trim(strings.TrimSpace(parts[4]), "`"),
		}
		if member.Name == "none" && member.Kind == "execution" && member.State == "inactive" && member.Ref == "none" {
			continue
		}
		problem := ""
		switch {
		case member.Name == "":
			problem = "缺少成员名"
		case !memberNamePattern.MatchString(member.Name) || windowsReservedName(member.Name):
			problem = "成员名只能用小写字母、数字和连字符，且不能是 Windows 保留名"
		case seen[member.Name]:
			problem = "成员名重复"
		case member.Kind != "execution" && member.Kind != "reviewer":
			problem = "Kind 应为 execution 或 reviewer"
		case member.State != "active" && member.State != "completed" && member.State != "inactive":
			problem = "Durable state 应为 active、completed 或 inactive"
		case member.Ref != ".steamai-vnext/members/"+member.Name+"/CLAUDE.md":
			problem = "Member source 应为 `.steamai-vnext/members/<成员名>/CLAUDE.md`"
		}
		if problem != "" {
			rows = append(rows, fmt.Sprintf("第 %d 行（%s）%s", number, briefCell(member.Name), problem))
			continue
		}
		seen[member.Name] = true
		if member.State == "active" {
			if member.Kind == "execution" {
				activeExecution++
			} else {
				activeReviewer++
			}
		}
		roster = append(roster, member)
	}
	if len(rows) > 0 {
		issues = append(issues, &currentIssue{section: caseMarkerRel, err: fmt.Errorf("「当前团队」表有 %d 行不符合格式（四列依次为 Member、Kind、Durable state、Member source）：%s", len(rows), strings.Join(rows, "；")), note: true, blocksMembers: true})
		return roster, issues, false
	}
	if limit != "" {
		if err := checkTeamLimit(limit, activeExecution, activeReviewer); err != nil {
			issues = append(issues, &currentIssue{section: caseMarkerRel, err: err, note: true, blocksMembers: true})
		}
	}
	return roster, issues, true
}

func briefCell(name string) string {
	if name == "" {
		return "?"
	}
	if utf8.RuneCountInString(name) > 32 {
		return string([]rune(name)[:32]) + "…"
	}
	return name
}

// memberIssues 对照「当前团队」表和成员目录。两者都由 Commander 维护，STeamAI 不写入也不清理；
// 成员工作区里放什么（包括指向别处的目录联接）不影响框架，所以这里不遍历工作区，只点名对不上的地方。
func memberIssues(caseRoot string, roster []RosterMember) error {
	membersRoot := filepath.Join(caseRoot, ".steamai-vnext", "members")
	entries, err := os.ReadDir(membersRoot)
	if err != nil {
		return fmt.Errorf("读不出 .steamai-vnext/members（%s）", cause(err))
	}
	declared := make(map[string]bool, len(roster))
	for _, member := range roster {
		declared[member.Name] = true
	}
	var problems []string
	for _, entry := range entries {
		if !declared[entry.Name()] {
			problems = append(problems, "members/"+entry.Name()+" 没有登记在「当前团队」表")
		}
	}
	for _, member := range roster {
		memberRoot := filepath.Join(membersRoot, member.Name)
		err := requirePlainPath(caseRoot, memberRoot, true)
		switch {
		case err != nil && os.IsNotExist(err):
			problems = append(problems, "「当前团队」表里的 "+member.Name+" 没有目录 members/"+member.Name)
		case err != nil:
			problems = append(problems, "members/"+member.Name+" 不是项目内的普通目录，可能是链接")
		default:
			if err := requirePlainPath(caseRoot, filepath.Join(memberRoot, "CLAUDE.md"), false); err != nil {
				problems = append(problems, "成员 "+member.Name+" 缺少身份文件 members/"+member.Name+"/CLAUDE.md")
			}
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("成员目录与「当前团队」表有 %d 处对不上：%s", len(problems), strings.Join(problems, "；"))
}

func validateSnapshotPayload(caseRoot string, metadata snapshotMetadata) error {
	expected := make(map[string]SourceRecord, len(metadata.Files))
	localRecords := make([]SourceRecord, 0, len(metadata.Files))
	for _, record := range metadata.Files {
		clean, err := cleanRelativePath(record.Path)
		if err != nil || clean != record.Path || expected[record.Path].Path != "" ||
			!snapshotPayloadPath(record.Path, metadata.Pack, metadata.AuxPack) {
			return errors.New("snapshot.yml 的 files 列表有重复或越界的路径")
		}
		expected[record.Path] = record
		path := filepath.Join(caseRoot, ".steamai-vnext", "pack-snapshot", filepath.FromSlash(record.Path))
		if err := requirePlainPath(caseRoot, path, false); err != nil {
			return fmt.Errorf("固定包里的 %s 不是普通文件（%s）", record.Path, cause(err))
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("读不出固定包里的 %s（%s）", record.Path, cause(err))
		}
		if len(data) != record.Bytes || hashBytes(data) != record.SHA256 {
			return fmt.Errorf("固定包里的 %s 与 snapshot.yml 记录的大小或 SHA-256 不一致", record.Path)
		}
		record.Data = data
		localRecords = append(localRecords, record)
	}
	for _, pack := range []string{metadata.Pack, metadata.AuxPack} {
		if pack != "" {
			if err := validateSelectedPack(localRecords, pack); err != nil {
				return fmt.Errorf("固定包 %s 的文件组成与记录不符：%w", pack, err)
			}
		}
	}
	actual, err := regularFiles(filepath.Join(caseRoot, ".steamai-vnext", "pack-snapshot"), []string{"snapshot.yml"})
	if err != nil {
		return fmt.Errorf("固定包目录有问题：%s", err)
	}
	if len(actual) != len(expected) {
		return errors.New("固定包的文件数与 snapshot.yml 记录不一致")
	}
	for _, rel := range actual {
		if _, ok := expected[rel]; !ok {
			return fmt.Errorf("固定包里有 snapshot.yml 未登记的文件：%s", rel)
		}
	}
	if payloadDigest(localRecords) != metadata.PayloadDigest {
		return errors.New("固定包内容总摘要与 snapshot.yml 记录不一致")
	}
	return nil
}

func SupportsVerifiedLearning(caseRoot string) (bool, error) {
	caseRoot, err := filepath.Abs(caseRoot)
	if err != nil {
		return false, err
	}
	var checked currentSnapshot
	if _, err := inspectCurrent(caseRoot, false, &checked); err != nil {
		return false, err
	}
	if !slices.ContainsFunc(checked.metadata.ImmutableFiles, func(f PlannedWrite) bool { return f.TargetPath == ".steamai-vnext/contracts/verified-learning.md" }) {
		return false, nil
	}
	// 旧布局显式更新可以收到新合同文本，但不因此自动拥有评测工作区或升级历史记录。
	for _, dir := range []string{"specs", "runs", "attestations", "outcomes", "work"} {
		if err := requirePlainPath(caseRoot, filepath.Join(caseRoot, ".steamai-vnext", "evaluations", dir), true); err != nil {
			if os.IsNotExist(err) {
				return false, nil
			}
			return false, errors.New("评测工作目录无效")
		}
	}
	return true, nil
}

func validateImmutableFiles(caseRoot string, records []PlannedWrite) ([]byte, error) {
	if len(records) == 0 {
		return nil, errors.New("snapshot 缺少 immutable-files")
	}
	var caseTemplate []byte
	expectedContracts := map[string]bool{}
	seen := map[string]bool{}
	for _, record := range records {
		clean, err := cleanRelativePath(record.TargetPath)
		if err != nil || clean != record.TargetPath || seen[record.TargetPath] || record.Bytes < 0 || !shaPattern.MatchString(record.SHA256) {
			return nil, errors.New("immutable file record 无效")
		}
		seen[record.TargetPath] = true
		if record.TargetPath != ".claude/skills/steamai/SKILL.md" && !strings.HasPrefix(record.TargetPath, ".steamai-vnext/contracts/") {
			return nil, errors.New("immutable file record 越出 skill/contracts")
		}
		path := filepath.Join(caseRoot, filepath.FromSlash(record.TargetPath))
		if err := requirePlainPath(caseRoot, path, false); err != nil {
			return nil, fmt.Errorf("项目的 %s 不是普通文件（%s）", record.TargetPath, cause(err))
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读不出项目的 %s（%s）", record.TargetPath, cause(err))
		}
		if len(data) != record.Bytes || hashBytes(data) != record.SHA256 {
			return nil, fmt.Errorf("项目的 %s 与本项目固定的版本不一致", record.TargetPath)
		}
		if record.TargetPath == caseTemplateRel {
			caseTemplate = data
		}
		if rel, ok := strings.CutPrefix(record.TargetPath, ".steamai-vnext/contracts/"); ok {
			expectedContracts[rel] = true
		}
	}
	actualContracts, err := regularFiles(filepath.Join(caseRoot, ".steamai-vnext", "contracts"), nil)
	if err != nil {
		return nil, fmt.Errorf("合同的目录结构有问题：%s", err)
	}
	if len(actualContracts) != len(expectedContracts) {
		return nil, errors.New("contracts 目录的文件数与 snapshot.yml 记录不一致")
	}
	for _, rel := range actualContracts {
		if !expectedContracts[rel] {
			return nil, fmt.Errorf("contracts 目录里有 snapshot.yml 未登记的文件：%s", rel)
		}
	}
	if !seen[".claude/skills/steamai/SKILL.md"] || !expectedContracts["learning-feedback.md"] {
		return nil, errors.New("current immutable files 缺少 canonical skill 或 learning contract")
	}
	return caseTemplate, nil
}

func cleanRelativePath(path string) (string, error) {
	if path == "" || strings.Contains(path, "\\") || filepath.IsAbs(filepath.FromSlash(path)) {
		return "", errors.New("相对路径无效")
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errors.New("相对路径越界")
	}
	return clean, nil
}

func regularFiles(root string, excluded []string) ([]string, error) {
	exclude := map[string]bool{}
	for _, rel := range excluded {
		exclude[filepath.ToSlash(rel)] = true
	}
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if walkErr != nil {
			return fmt.Errorf("%s 读不出（%s）", rel, cause(walkErr))
		}
		if err := rejectReparse(path); err != nil {
			return fmt.Errorf("%s 是链接（symlink/junction）", rel)
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("读不出 %s（%s）", rel, cause(err))
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s 不是普通文件", rel)
		}
		if !exclude[rel] {
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func parseSnapshot(path string) (snapshotMetadata, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return snapshotMetadata{}, err
	}
	return parseSnapshotBytes(data)
}

func parseSnapshotBytes(data []byte) (snapshotMetadata, error) {
	var err error
	lines := strings.SplitSeq(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var metadata snapshotMetadata
	packFields := map[string]bool{}
	section := ""
	var source *SourceRecord
	var immutable *PlannedWrite
	flush := func() {
		if source != nil {
			metadata.Files = append(metadata.Files, *source)
			source = nil
		}
		if immutable != nil {
			metadata.ImmutableFiles = append(metadata.ImmutableFiles, *immutable)
			immutable = nil
		}
	}
	for line := range lines {
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, " ") {
			flush()
			key, value, ok := strings.Cut(line, ": ")
			if !ok {
				if line == "files:" {
					section = "files"
					continue
				}
				if line == "immutable-files:" {
					section = "immutable"
					continue
				}
				return snapshotMetadata{}, fmt.Errorf("snapshot 顶层行无效: %s", line)
			}
			if key == "pack" || key == "pack-tree" || key == "aux-pack" || key == "aux-pack-tree" {
				if packFields[key] || strings.TrimSpace(value) == "" {
					return snapshotMetadata{}, fmt.Errorf("snapshot %s 为空或重复", key)
				}
				packFields[key] = true
			}
			switch key {
			case "schema":
				metadata.Schema = value
			case "pack":
				metadata.Pack = value
			case "revision":
				metadata.Revision = value
			case "pack-tree":
				metadata.PackTree = value
			case "aux-pack":
				metadata.AuxPack = value
			case "aux-pack-tree":
				metadata.AuxPackTree = value
			case "common-tree":
				metadata.CommonTree = value
			case "source-digest":
				metadata.SourceDigest = value
			case "payload-digest":
				metadata.PayloadDigest = value
			default:
				return snapshotMetadata{}, fmt.Errorf("snapshot 顶层字段未知: %s", key)
			}
			continue
		}
		if value, ok := strings.CutPrefix(line, "  - path: "); ok {
			flush()
			switch section {
			case "files":
				source = &SourceRecord{Path: value}
			case "immutable":
				immutable = &PlannedWrite{TargetPath: value}
			default:
				return snapshotMetadata{}, errors.New("snapshot record 位于未知 section")
			}
			continue
		}
		// 新增 tracked 文件没有 HEAD blob；先保留分隔符，再规范化值。
		key, value, ok := strings.Cut(strings.TrimLeft(line, " \t"), ": ")
		if !ok {
			return snapshotMetadata{}, fmt.Errorf("snapshot record 行无效: %s", line)
		}
		value = strings.TrimSpace(value)
		switch {
		case source != nil:
			switch key {
			case "git-mode":
				source.GitMode = value
			case "head-blob":
				source.HeadBlob = value
			case "content-blob":
				source.ContentBlob = value
			case "sha256":
				source.SHA256 = value
			case "bytes":
				source.Bytes, err = strconv.Atoi(value)
			default:
				return snapshotMetadata{}, fmt.Errorf("snapshot file 字段未知: %s", key)
			}
		case immutable != nil:
			switch key {
			case "sha256":
				immutable.SHA256 = value
			case "bytes":
				immutable.Bytes, err = strconv.Atoi(value)
			default:
				return snapshotMetadata{}, fmt.Errorf("immutable file 字段未知: %s", key)
			}
		default:
			return snapshotMetadata{}, errors.New("snapshot record 字段没有 record")
		}
		if err != nil {
			return snapshotMetadata{}, err
		}
	}
	flush()
	if err := validatePackSelection(metadata.Pack, metadata.AuxPack); err != nil {
		return snapshotMetadata{}, err
	}
	if packFields["aux-pack"] != packFields["aux-pack-tree"] ||
		(packFields["aux-pack-tree"] && !hexIdentityPattern.MatchString(metadata.AuxPackTree)) {
		return snapshotMetadata{}, errors.New("snapshot auxiliary pack identity 缺半或无效")
	}
	if len(metadata.Files) == 0 || len(metadata.ImmutableFiles) == 0 {
		return snapshotMetadata{}, errors.New("snapshot records 为空")
	}
	if !sort.SliceIsSorted(metadata.Files, func(i, j int) bool { return metadata.Files[i].Path < metadata.Files[j].Path }) ||
		!sort.SliceIsSorted(metadata.ImmutableFiles, func(i, j int) bool {
			return metadata.ImmutableFiles[i].TargetPath < metadata.ImmutableFiles[j].TargetPath
		}) {
		return snapshotMetadata{}, errors.New("snapshot records 未按路径排序")
	}
	for _, record := range metadata.Files {
		if (record.GitMode != "100644" && record.GitMode != "100755") || (record.HeadBlob != "" && !hexIdentityPattern.MatchString(record.HeadBlob)) || !hexIdentityPattern.MatchString(record.ContentBlob) || !shaPattern.MatchString(record.SHA256) || record.Bytes < 0 {
			return snapshotMetadata{}, errors.New("snapshot file record identity 无效")
		}
	}
	return metadata, nil
}
