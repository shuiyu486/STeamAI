package casebootstrap

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultTeamLimit     = "4+1"
	legacyTeamLimit      = "3+1"
	teamLimitLabel       = "- 正式成员上限（执行+审查）"
	teamLimitPlaceholder = "{{TEAM_LIMIT}}"
)

type teamLimitError string

func (e teamLimitError) Error() string { return string(e) }

func (facts Facts) effectiveTeamLimit() string {
	if facts.TeamLimit == "" {
		return defaultTeamLimit
	}
	return facts.TeamLimit
}

func checkTeamLimit(limit string, execution, reviewer int) error {
	a, b, ok := strings.Cut(limit, "+")
	x, errX := strconv.Atoi(a)
	r, errR := strconv.Atoi(b)
	if !ok || errX != nil || errR != nil || x < 0 || r < 0 || strconv.Itoa(x) != a || strconv.Itoa(r) != b {
		return teamLimitError("正式成员上限格式无效；请用 执行人数+审查人数，例如 4+1（非负整数，不加前导零）")
	}
	if execution > x || reviewer > r {
		return teamLimitError(fmt.Sprintf("active 正式成员 %d+%d 超过本项目上限 %s（执行+审查）", execution, reviewer, limit))
	}
	return nil
}

func teamLimitLine(limit string) string { return teamLimitLabel + "：`" + limit + "`" }

func templateHasTeamLimit(template []byte) bool {
	return strings.Contains(string(template), teamLimitPlaceholder)
}

// 只认固定模板支持的字段、只在 Case 边界读取；交接、pack 提示和旧 roster 图例不是配置。
func markerTeamLimit(text string, template []byte) (string, error) {
	if !templateHasTeamLimit(template) {
		return legacyTeamLimit, nil
	}
	lines := splitMarkerLines(text)
	region, ok := markerIdentityRegion(lines, markerSections(lines))
	if !ok {
		return "", teamLimitError("无法定位正式成员上限所在的 Case 边界")
	}
	limit := ""
	for _, line := range region {
		t := strings.TrimSpace(line.text)
		if !strings.HasPrefix(t, teamLimitLabel) {
			continue
		}
		value, prefix := strings.CutPrefix(t, teamLimitLabel+"：`")
		value, suffix := strings.CutSuffix(value, "`")
		if limit != "" || !prefix || !suffix || value == "" {
			return "", teamLimitError("Case 边界的正式成员上限格式无效或重复")
		}
		limit = value
	}
	if limit == "" {
		return "", teamLimitError("Case 边界缺少正式成员上限")
	}
	return limit, nil
}
