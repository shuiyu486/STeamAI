package vnextcontract

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDay2ContractsKeepRosterTaskAndObservationSeparate(t *testing.T) {
	repo := repoRoot(t)
	caseTemplate := readPrototypeFile(t, repo, "vnext/templates/case/CLAUDE.md")
	for _, required := range []string{
		"durable roster 的唯一 source",
		"`active`：已分配当前正式任务",
		"`completed`：最近正式任务满足退出条件",
		"`inactive`：被暂停、合并或暂时不需要",
		"计入 Case 边界的正式成员上限（执行+审查）",
		"不表示当前存在可见 session",
		"`durable`",
		"`observed-now`",
		"`unknown`",
		"roster `active` 与 session `unknown` 可以同时成立",
		"不建 `status.md` 或 last-seen",
	} {
		assertContains(t, caseTemplate, required, "case day-2 contract")
	}

	memberTemplate := readPrototypeFile(t, repo, "vnext/templates/member/CLAUDE.md")
	for _, required := range []string{
		"首次启动前创建本文件，之后由本成员单写",
		"「旧｜新｜不变」三行", "不能拿本页现值当预期", "保留七项完整",
		"返回 `HOLD_STALE_TASK`",
		"零覆盖",
		"两个可写 session",
		"直到用户直接选择一个 session",
		"本文件不复制 roster",
	} {
		assertContains(t, memberTemplate, required, "member day-2 contract")
	}
	if strings.Contains(memberTemplate, "{{TEAM_ROSTER}}") || strings.Contains(memberTemplate, "{{TEAM_ROSTER_ROWS}}") {
		t.Fatal("member template retains a duplicate durable roster")
	}

	skill := readPrototypeFile(t, repo, ".claude/skills/steamai/SKILL.md")
	for _, required := range []string{
		"roster lifecycle 的唯一 durable source",
		"首次启动后由成员本人单写",
		"`HOLD_STALE_TASK`、零覆盖",
		"`durable (<case-relative source>)`",
		"未观察到不能写 offline/completed",
		"状态回答不写入 `status.md`",
		"## Commander 交接", "/steamai 交接", "不自动退出或开第二个 Commander",
		"紧跟 Snapshot digest 行",
		"经用户明确同意只改那一行，随后运行 `steamai check`",
	} {
		assertContains(t, skill, required, "canonical day-2 behavior")
	}
}

// TestTakeoverAndOwnershipKeepCoreInvariants 只钉住两项用户纠偏的核心不变量：
// case 说明末尾的交接段唯一且不预填进度；canonical skill 给出可核实的接班入口，
// 主动交接先保存对话内断点，直接关窗只能恢复已保存的状态；分工按此刻能交付的工作
// 定 owner，不按预估时长。这里只查 canonical 模板与 skill 的少量关键短语，不绑定
// README/acceptance 的同义措辞，也不证明真实会话会照做：进程与 CLI 行为由 Windows
// 测试覆盖，模型行为由 vnext/acceptance.md 的 live gate 观察。
func TestTakeoverAndOwnershipKeepCoreInvariants(t *testing.T) {
	repo := repoRoot(t)
	skill := readPrototypeFile(t, repo, ".claude/skills/steamai/SKILL.md")
	caseTemplate := readPrototypeFile(t, repo, "vnext/templates/case/CLAUDE.md")

	const heading = "## Commander 交接"
	at := strings.Index(caseTemplate, heading)
	if at < 0 || strings.Count(caseTemplate, heading) != 1 || strings.LastIndex(caseTemplate, "\n## ")+1 != at {
		t.Fatal("case 模板末尾的「Commander 交接」段必须唯一，且是最后一个二级标题")
	}
	roster := strings.Index(caseTemplate, "| Member | Kind | Durable state | Member source |")
	if roster < 0 || roster >= at {
		t.Fatal("roster 必须位于交接段之前，覆盖该段才碰不到它")
	}
	// 模板只留一行说明，不预填任何目标、owner、进度或决定。
	body := strings.TrimSpace(strings.TrimPrefix(caseTemplate[at:], heading))
	if strings.Contains(body, "\n") || !strings.HasPrefix(body, "（") || !strings.HasSuffix(body, "）") || strings.ContainsAny(body, "-`|") {
		t.Fatalf("case 模板预填了交接内容: %q", body)
	}

	for _, required := range []string{"按此刻能交付什么定 owner", "不按预估时长", "保留仍生效的全案决定和各线断点"} {
		assertContains(t, caseTemplate, required, "case template")
	}
	assertContains(t, caseTemplate, "只换该成员", "named member handoff after resume or project upgrade")
	for _, required := range []string{"交接到新会话", "交接已保存", "只能从已保存的事实恢复", "`.steamai-vnext/CLAUDE.md`", heading, "以现有交接为底稿"} {
		assertContains(t, skill, required, "SKILL.md")
	}
}

func TestReviewRoundsAreAppendOnlyAndCurrentnessBound(t *testing.T) {
	repo := repoRoot(t)
	reviewTemplate := readPrototypeFile(t, repo, "vnext/templates/research/review.md")
	roundTemplate := readPrototypeFile(t, repo, "vnext/templates/research/review-round.md")
	reviewerRole := readPrototypeFile(t, repo, "vnext/templates/roles/reviewer.md")
	for _, text := range []string{reviewTemplate, roundTemplate} {
		for _, required := range []string{
			"{{REVIEW_ROUND}}",
			"{{PREVIOUS_REVIEW_ROUND_OR_NONE}}",
			"{{FINDING_REF}}",
			"{{FINDING_SHA256}}",
			"{{REVIEWED_EVIDENCE_REFS_WITH_SHA256}}",
			"{{DECISION}}",
		} {
			assertContains(t, text, required, "review round template")
		}
	}
	for _, required := range []string{
		"只追加连续 round",
		"不覆盖历史",
		"更换 Reviewer 时新建 review 文件",
		"旧 `accepted` 为 stale",
	} {
		assertContains(t, reviewerRole, required, "Reviewer append-only role")
	}

	root := t.TempDir()
	finding := filepath.Join(root, "findings", "F-001.md")
	evidence := filepath.Join(root, "evidence", "E-001.md")
	review := filepath.Join(root, "reviews", "R-001.md")
	writeDay2Fixture(t, finding, "# F-001\n\nClaim bounded by E-001.\n")
	writeDay2Fixture(t, evidence, "# E-001\n\nSynthetic observation.\n")
	findingSHA := day2SHA(readDay2Fixture(t, finding))
	evidenceSHA := day2SHA(readDay2Fixture(t, evidence))
	round1 := renderDay2ReviewRound(roundTemplate, "1", "none", "needs-evidence", findingSHA, evidenceSHA)
	writeDay2Fixture(t, review, round1)
	round1Before := readDay2Fixture(t, review)

	writeDay2Fixture(t, evidence, "# E-001\n\nSynthetic observation with bounded reproduction.\n")
	evidenceSHA2 := day2SHA(readDay2Fixture(t, evidence))
	round2 := renderDay2ReviewRound(roundTemplate, "2", "1", "accepted", findingSHA, evidenceSHA2)
	file, err := os.OpenFile(review, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("\n" + round2); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	got := string(readDay2Fixture(t, review))
	if !strings.HasPrefix(got, string(round1Before)) {
		t.Fatal("Reviewer append rewrote the previous needs-evidence round")
	}
	if !day2ReviewCurrent(got, "reviewer", findingSHA, map[string]string{"../evidence/E-001.md": evidenceSHA2}, "accepted") {
		rounds, ok := parseDay2ReviewRounds(got)
		t.Fatalf("current accepted round did not bind the latest finding/evidence hashes: parsed=%v rounds=%+v\n%s", ok, rounds, got)
	}
	writeDay2Fixture(t, finding, "# F-001\n\nChanged claim after acceptance.\n")
	if day2ReviewCurrent(got, "reviewer", day2SHA(readDay2Fixture(t, finding)), map[string]string{"../evidence/E-001.md": evidenceSHA2}, "accepted") {
		t.Fatal("accepted review stayed current after finding drift")
	}

	malformed := []struct {
		name string
		text string
	}{
		{"missing confidence", strings.Replace(round2, "- Confidence：`high`\n", "", 1)},
		{"skipped round", renderDay2ReviewRound(roundTemplate, "3", "2", "accepted", findingSHA, evidenceSHA2)},
		{"wrong previous", renderDay2ReviewRound(roundTemplate, "2", "none", "accepted", findingSHA, evidenceSHA2)},
		{"reviewer changed", strings.Replace(round2, "- Reviewer：`reviewer`", "- Reviewer：`other-reviewer`", 1)},
		{"hash outside evidence refs", strings.Replace(strings.Replace(round2, "- ../evidence/E-001.md — "+evidenceSHA2, "- ../evidence/E-001.md — "+strings.Repeat("0", 64), 1), "synthetic review", "synthetic review "+evidenceSHA2, 1)},
	}
	for _, test := range malformed {
		t.Run(test.name, func(t *testing.T) {
			candidate := string(round1Before) + "\n" + test.text
			if day2ReviewCurrent(candidate, "reviewer", findingSHA, map[string]string{"../evidence/E-001.md": evidenceSHA2}, "accepted") {
				t.Fatal("malformed review round was treated as current")
			}
		})
	}
}

func TestReviewCurrentnessRequiresArtifactBinding(t *testing.T) {
	root := t.TempDir()
	caseRoot := filepath.Join(root, "case")
	artifactPath := filepath.Join(caseRoot, "fixtures", "primary.bin")
	artifact := []byte("synthetic artifact")
	writeDay2Fixture(t, artifactPath, string(artifact))
	artifactSHA := day2SHA(artifact)
	indexPath := filepath.Join(caseRoot, ".steamai-vnext", "artifacts", "index.md")
	index := "# Artifact Index\n\n## `fixture-primary`\n\n- 相对路径：`fixtures/primary.bin`\n- SHA-256：`" + artifactSHA + "`\n- Bytes：`18`\n- 授权范围：`read-only contract test`\n"
	writeDay2Fixture(t, indexPath, index)
	evidencePath := filepath.Join(caseRoot, ".steamai-vnext", "evidence", "E-001.md")
	evidence := "# E-001\n\n- Artifact alias：`fixture-primary`\n- Artifact path：`fixtures/primary.bin`\n- Artifact SHA-256：`" + artifactSHA + "`\n- Artifact bytes：`18`\n- Authorized use：`read-only contract test`\n"
	writeDay2Fixture(t, evidencePath, evidence)
	if !day2ArtifactBindingCurrent(index, evidence, caseRoot) {
		t.Fatal("current artifact binding was rejected")
	}
	writeDay2Fixture(t, artifactPath, "replacement artifact")
	if day2ArtifactBindingCurrent(index, evidence, caseRoot) {
		t.Fatal("artifact byte drift kept the review binding current")
	}
	writeDay2Fixture(t, artifactPath, string(artifact))
	rebound := strings.Replace(index, "fixtures/primary.bin", "fixtures/other.bin", 1)
	if day2ArtifactBindingCurrent(rebound, evidence, caseRoot) {
		t.Fatal("artifact alias rebinding kept the review binding current")
	}
}

func day2ArtifactBindingCurrent(index, evidence, caseRoot string) bool {
	field := func(name string) string {
		prefix := "- " + name + "：`"
		_, value, ok := strings.Cut(evidence, prefix)
		if !ok {
			return ""
		}
		value, _, ok = strings.Cut(value, "`")
		if !ok {
			return ""
		}
		return value
	}
	alias := field("Artifact alias")
	path := field("Artifact path")
	sha := field("Artifact SHA-256")
	bytesText := field("Artifact bytes")
	authorizedUse := field("Authorized use")
	entry := "## `" + alias + "`"
	if alias == "" || path == "" || sha == "" || bytesText == "" || authorizedUse == "" || !strings.Contains(index, entry) ||
		!strings.Contains(index, "相对路径：`"+path+"`") || !strings.Contains(index, "SHA-256：`"+sha+"`") ||
		!strings.Contains(index, "Bytes：`"+bytesText+"`") || !strings.Contains(index, "授权范围：`"+authorizedUse+"`") {
		return false
	}
	artifactPath := filepath.Clean(filepath.Join(caseRoot, filepath.FromSlash(path)))
	if !pathWithin(artifactPath, caseRoot) {
		return false
	}
	data, err := os.ReadFile(artifactPath)
	return err == nil && fmt.Sprintf("%d", len(data)) == bytesText && day2SHA(data) == sha
}

func TestRepositoryDoesNotAddParallelDay2StateSurfaces(t *testing.T) {
	repo := repoRoot(t)
	for _, rel := range []string{
		"vnext/templates/case/status.md",
		"vnext/templates/case/roster.md",
		"vnext/templates/case/sessions.md",
		"vnext/templates/case/tasks.md",
		"vnext/templates/case/messages.md",
	} {
		if _, err := os.Lstat(filepath.Join(repo, filepath.FromSlash(rel))); err == nil {
			t.Errorf("parallel day-2 state surface exists: %s", rel)
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}

func renderDay2ReviewRound(template, round, previous, decision, findingSHA, evidenceSHA string) string {
	replacements := map[string]string{
		"{{REVIEW_ROUND}}":                       round,
		"{{PREVIOUS_REVIEW_ROUND_OR_NONE}}":      previous,
		"{{REVIEWER}}":                           "reviewer",
		"{{FINDING_REF}}":                        "../findings/F-001.md",
		"{{FINDING_SHA256}}":                     findingSHA,
		"{{DECISION}}":                           decision,
		"{{CONFIDENCE}}":                         "high",
		"{{REVIEW_SUMMARY}}":                     "synthetic review",
		"{{REVIEWED_EVIDENCE_REFS_WITH_SHA256}}": "- ../evidence/E-001.md — " + evidenceSHA,
		"{{RISKS_OR_GAPS}}":                      "synthetic-only scope",
		"{{NEXT_ACTION}}":                        "return to owner or accept",
	}
	for key, value := range replacements {
		template = strings.ReplaceAll(template, key, value)
	}
	return template
}

type day2ReviewRound struct {
	Number       int
	Previous     string
	Reviewer     string
	Finding      string
	FindingSHA   string
	Decision     string
	Confidence   string
	EvidenceRefs map[string]string
	Summary      string
	Risks        string
	NextAction   string
}

func day2ReviewCurrent(review, reviewer, findingSHA string, evidenceRefs map[string]string, decision string) bool {
	rounds, ok := parseDay2ReviewRounds(review)
	if !ok || len(rounds) == 0 {
		return false
	}
	for i, round := range rounds {
		if round.Number != i+1 || round.Reviewer != reviewer || round.Finding == "" || round.FindingSHA == "" ||
			round.Decision == "" || round.Confidence == "" || round.Summary == "" || round.Risks == "" || round.NextAction == "" || len(round.EvidenceRefs) == 0 {
			return false
		}
		wantPrevious := "none"
		if i > 0 {
			wantPrevious = fmt.Sprintf("%d", i)
		}
		if round.Previous != wantPrevious {
			return false
		}
	}
	last := rounds[len(rounds)-1]
	if last.FindingSHA != findingSHA || last.Decision != decision || len(last.EvidenceRefs) != len(evidenceRefs) {
		return false
	}
	for path, sha := range evidenceRefs {
		if last.EvidenceRefs[path] != sha {
			return false
		}
	}
	return true
}

func parseDay2ReviewRounds(review string) ([]day2ReviewRound, bool) {
	const heading = "## Review round `"
	var chunks []string
	for _, part := range strings.Split(review, heading)[1:] {
		chunks = append(chunks, heading+part)
	}
	if len(chunks) == 0 {
		return nil, false
	}
	var rounds []day2ReviewRound
	for _, chunk := range chunks {
		lines := strings.Split(chunk, "\n")
		if len(lines) < 2 || !strings.HasSuffix(lines[0], "`") {
			return nil, false
		}
		numberText := strings.TrimSuffix(strings.TrimPrefix(lines[0], heading), "`")
		number := 0
		if _, err := fmt.Sscanf(numberText, "%d", &number); err != nil || number < 1 {
			return nil, false
		}
		round := day2ReviewRound{Number: number, EvidenceRefs: map[string]string{}}
		sections := map[string][]string{}
		currentSection := ""
		for _, line := range lines[1:] {
			switch line {
			case "### 判断", "### 检查的证据", "### 风险或缺口", "### 下一步":
				currentSection = line
				continue
			}
			if strings.HasPrefix(line, "- ") {
				if key, value, ok := day2ReviewField(line); ok {
					currentSection = ""
					switch key {
					case "Previous round":
						round.Previous = value
					case "Reviewer":
						round.Reviewer = value
					case "Finding":
						round.Finding = value
					case "Finding SHA-256":
						round.FindingSHA = value
					case "Decision":
						round.Decision = value
					case "Confidence":
						round.Confidence = value
					default:
						return nil, false
					}
					continue
				}
			}
			if currentSection != "" {
				if strings.HasPrefix(line, "### ") || (strings.HasPrefix(line, "- ") && currentSection != "### 检查的证据") {
					return nil, false
				}
				sections[currentSection] = append(sections[currentSection], line)
				continue
			}
			key, value, ok := day2ReviewField(line)
			if !ok {
				if strings.TrimSpace(line) != "" {
					return nil, false
				}
				continue
			}
			switch key {
			case "Previous round":
				round.Previous = value
			case "Reviewer":
				round.Reviewer = value
			case "Finding":
				round.Finding = value
			case "Finding SHA-256":
				round.FindingSHA = value
			case "Decision":
				round.Decision = value
			case "Confidence":
				round.Confidence = value
			default:
				return nil, false
			}
		}
		round.Summary = strings.TrimSpace(strings.Join(sections["### 判断"], "\n"))
		round.Risks = strings.TrimSpace(strings.Join(sections["### 风险或缺口"], "\n"))
		round.NextAction = strings.TrimSpace(strings.Join(sections["### 下一步"], "\n"))
		for _, line := range sections["### 检查的证据"] {
			line = strings.Trim(strings.TrimSpace(line), "`")
			if line == "" {
				continue
			}
			path, sha, ok := strings.Cut(strings.TrimPrefix(line, "- "), " — ")
			if !ok || !strings.HasPrefix(line, "- ") || path == "" || len(sha) != 64 || round.EvidenceRefs[path] != "" {
				return nil, false
			}
			round.EvidenceRefs[path] = sha
		}
		rounds = append(rounds, round)
	}
	return rounds, true
}

func day2ReviewField(line string) (string, string, bool) {
	if !strings.HasPrefix(line, "- ") {
		return "", "", false
	}
	key, value, ok := strings.Cut(strings.TrimPrefix(line, "- "), "：`")
	if !ok || !strings.HasSuffix(value, "`") {
		return "", "", false
	}
	return key, strings.TrimSuffix(value, "`"), true
}

func writeDay2Fixture(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readDay2Fixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func day2SHA(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
