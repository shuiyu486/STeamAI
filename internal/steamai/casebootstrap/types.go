package casebootstrap

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const ConfirmationPrefix = "CONFIRM STEAMAI FRESH "

var (
	ErrConfirmationRequired = errors.New("需要与当前预览完全匹配的 Fresh 确认")
	ErrSourceDrift          = errors.New("STeamAI source 在预览后发生变化")
	ErrTargetDrift          = errors.New("case 目标在预览后发生变化")
	ErrPartialCase          = errors.New("当前目录包含不完整或冲突的 STeamAI 状态")
	ErrCollision            = errors.New("Fresh 目标或 source 存在冲突")
	packNamePattern         = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	memberNamePattern       = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	hexIdentityPattern      = regexp.MustCompile(`^[0-9a-f]{40,64}$`)
	shaPattern              = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reviewerMarkdownPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,62}\.md$`)
)

type Facts struct {
	Name          string            `json:"name"`
	Goal          string            `json:"goal"`
	Authorization string            `json:"authorization"`
	Prohibited    string            `json:"prohibited"`
	Stop          string            `json:"stop"`
	Pack          string            `json:"pack"`
	AuxPack       string            `json:"auxPack,omitempty"`
	TeamLimit     string            `json:"teamLimit,omitempty"`
	Members       []MemberFacts     `json:"members"`
	Models        []ProjectModelRow `json:"models,omitempty"`
}

type MemberFacts struct {
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Role           string `json:"role"`
	Responsibility string `json:"responsibility"`
	TaskGoal       string `json:"taskGoal"`
	Inputs         string `json:"inputs"`
	AllowedReads   string `json:"allowedReads"`
	AllowedWrites  string `json:"allowedWrites"`
	Deliverables   string `json:"deliverables"`
	StopOrEscalate string `json:"stopOrEscalate"`
	ExitConditions string `json:"exitConditions"`
}

type SourceRecord struct {
	Path        string `json:"path"`
	GitMode     string `json:"gitMode"`
	HeadBlob    string `json:"headBlob"`
	ContentBlob string `json:"contentBlob"`
	SHA256      string `json:"sha256"`
	Bytes       int    `json:"bytes"`
	Changed     bool   `json:"changed"`
	Data        []byte `json:"-"`
}

type PlannedWrite struct {
	SourceKind      string `json:"sourceKind"`
	SourcePath      string `json:"sourcePath"`
	GitMode         string `json:"gitMode"`
	HeadBlob        string `json:"headBlob"`
	ContentBlob     string `json:"contentBlob"`
	TargetPath      string `json:"targetPath"`
	TargetAction    string `json:"targetAction"`
	TargetPreSHA256 string `json:"targetPreSha256,omitempty"`
	TargetPreBytes  int    `json:"targetPreBytes"`
	SHA256          string `json:"sha256"`
	Bytes           int    `json:"bytes"`
	Data            []byte `json:"-"`
}

type Preview struct {
	SchemaVersion  int               `json:"schemaVersion"`
	CaseRoot       string            `json:"caseRoot"`
	Revision       string            `json:"revision"`
	PackTree       string            `json:"packTree"`
	AuxPackTree    string            `json:"auxPackTree,omitempty"`
	CommonTree     string            `json:"commonTree"`
	SourceDigest   string            `json:"sourceDigest"`
	SnapshotDigest string            `json:"snapshotDigest"`
	Facts          Facts             `json:"facts"`
	SourceRecords  []SourceRecord    `json:"sourceRecords"`
	Writes         []PlannedWrite    `json:"writes"`
	SourceDiff     string            `json:"sourceDiff,omitempty"`
	GeneratedFiles map[string]string `json:"generatedFiles"`
	Identity       string            `json:"identity"`
	HumanPreview   string            `json:"humanPreview"`
}

type frozenSource struct {
	Root        string
	Git         string
	Revision    string
	PackTree    string
	AuxPackTree string
	CommonTree  string
	Digest      string
	Records     []SourceRecord
	ByPath      map[string]SourceRecord
	Diff        string
}

func DecodeFacts(reader io.Reader) (Facts, error) {
	decoder := json.NewDecoder(io.LimitReader(reader, 1<<20))
	var data json.RawMessage
	if err := decoder.Decode(&data); err != nil {
		return Facts{}, fmt.Errorf("解析 Fresh facts: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return Facts{}, errors.New("Fresh facts 后存在额外 JSON")
		}
		return Facts{}, fmt.Errorf("解析 Fresh facts 结尾: %w", err)
	}
	// pack、容量和启动模型不能依赖重复键的最后一个值；大小写别名也算重复。
	selection := json.NewDecoder(bytes.NewReader(data))
	if token, err := selection.Token(); err != nil || token != json.Delim('{') {
		return Facts{}, errors.New("Fresh facts 必须是 JSON object")
	}
	seen := map[string]bool{}
	for selection.More() {
		token, err := selection.Token()
		if err != nil {
			return Facts{}, err
		}
		var value json.RawMessage
		if err := selection.Decode(&value); err != nil {
			return Facts{}, err
		}
		key := strings.ToLower(token.(string))
		switch key {
		case "models":
			if token != key || seen[key] || len(value) == 0 || value[0] != '[' {
				return Facts{}, errors.New("Fresh facts models 必须是唯一的小写键和非空数组")
			}
		case "pack", "auxpack", "teamlimit":
			var s string
			if seen[key] || json.Unmarshal(value, &s) != nil || s == "" || (key != "teamlimit" && !packNamePattern.MatchString(s)) {
				return Facts{}, fmt.Errorf("Fresh facts %s 无效、显式为空或重复", key)
			}
		default:
			continue
		}
		seen[key] = true
	}
	decoder = json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var facts Facts
	if err := decoder.Decode(&facts); err != nil {
		return Facts{}, fmt.Errorf("解析 Fresh facts: %w", err)
	}
	if err := facts.Validate(); err != nil {
		return Facts{}, err
	}
	return facts, nil
}

func (facts Facts) Validate() error {
	for name, value := range map[string]string{
		"name": facts.Name, "goal": facts.Goal, "authorization": facts.Authorization,
		"prohibited": facts.Prohibited, "stop": facts.Stop,
	} {
		if strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\x00\r\n") {
			return fmt.Errorf("Fresh facts 字段 %s 为空、包含换行或无效", name)
		}
	}
	if err := validatePackSelection(facts.Pack, facts.AuxPack); err != nil {
		return err
	}
	seen := map[string]bool{}
	executors, reviewers := 0, 0
	for i, member := range facts.Members {
		if !memberNamePattern.MatchString(member.Name) || seen[member.Name] || windowsReservedName(member.Name) {
			return fmt.Errorf("成员 %d 名称无效、重复或为 Windows 保留名", i+1)
		}
		seen[member.Name] = true
		switch member.Kind {
		case "execution":
			executors++
		case "reviewer":
			reviewers++
		default:
			return fmt.Errorf("成员 %s kind 必须是 execution 或 reviewer", member.Name)
		}
		for field, value := range map[string]string{
			"role": member.Role, "responsibility": member.Responsibility, "taskGoal": member.TaskGoal,
			"inputs": member.Inputs, "allowedReads": member.AllowedReads, "allowedWrites": member.AllowedWrites,
			"deliverables": member.Deliverables, "stopOrEscalate": member.StopOrEscalate,
			"exitConditions": member.ExitConditions,
		} {
			if strings.TrimSpace(value) == "" || strings.ContainsRune(value, '\x00') {
				return fmt.Errorf("成员 %s 字段 %s 为空或无效", member.Name, field)
			}
		}
		if member.Kind == "reviewer" && !reviewerWriteScope(member.AllowedWrites) {
			return fmt.Errorf("Reviewer %s 的 allowedWrites 必须只包含 ../../reviews/ 或 ../../evaluations/attestations/ 下的 exact 文件", member.Name)
		}
	}
	if err := checkTeamLimit(facts.effectiveTeamLimit(), executors, reviewers); err != nil {
		return err
	}
	if facts.Models != nil {
		if err := validateProjectModelRows(facts.Models); err != nil {
			return err
		}
		if len(facts.Models) != len(seen)+1 {
			return errors.New("Fresh models 须为 Commander 和每个已登记成员各列一行")
		}
		for _, row := range facts.Models {
			if row.Name != "Commander" && !seen[row.Name] {
				return fmt.Errorf("Fresh models 成员 %s 不在正式名单中", row.Name)
			}
		}
	}
	return nil
}

func validatePackSelection(pack, auxPack string) error {
	if !packNamePattern.MatchString(pack) {
		return errors.New("selected pack 名称无效")
	}
	if auxPack != "" && (!packNamePattern.MatchString(auxPack) || auxPack == pack) {
		return errors.New("auxiliary pack 名称无效或与 selected pack 相同")
	}
	return nil
}

func reviewerWriteScope(value string) bool {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		switch r {
		case ',', ';', '\n', '\r':
			return true
		default:
			return false
		}
	})
	if len(fields) == 0 {
		return false
	}
	for _, field := range fields {
		path := strings.TrimSpace(field)
		if path == "" || path != field || strings.ContainsAny(path, " `\t") || strings.Contains(path, "\\") {
			return false
		}
		clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
		if clean != path {
			return false
		}
		reviewPath, reviewOK := strings.CutPrefix(clean, "../../reviews/")
		attestationPath, attestationOK := strings.CutPrefix(clean, "../../evaluations/attestations/")
		if reviewOK {
			if !reviewerMarkdownName(reviewPath) {
				return false
			}
			continue
		}
		if !attestationOK || !reviewerMarkdownName(attestationPath) {
			return false
		}
	}
	return true
}

func reviewerMarkdownName(name string) bool {
	if !reviewerMarkdownPattern.MatchString(name) || strings.Contains(name, "/") {
		return false
	}
	stem, _, _ := strings.Cut(name, ".")
	return !windowsReservedName(stem)
}

func windowsReservedName(name string) bool {
	switch strings.ToLower(name) {
	case "con", "prn", "aux", "nul",
		"com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9",
		"lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9":
		return true
	default:
		return false
	}
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func digestRecords(records []SourceRecord) string {
	ordered := append([]SourceRecord(nil), records...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	var lines []string
	for _, record := range ordered {
		lines = append(lines, strings.Join([]string{
			record.Path, record.GitMode, record.HeadBlob, record.ContentBlob,
			record.SHA256, fmt.Sprint(record.Bytes),
		}, "\x00"))
	}
	return "sha256:" + hashBytes([]byte(strings.Join(lines, "\n")+"\n"))
}
