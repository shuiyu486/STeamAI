package casebootstrap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	ProjectModelsRel     = ".steamai-vnext/models.md"
	DefaultProjectModel  = "sonnet"
	DefaultProjectEffort = "default"
)

// ErrProjectModelRowMissing 表示表存在，但没有该席位；与整张表不存在区分。
var ErrProjectModelRowMissing = errors.New("模型表缺少席位")

type ProjectModelRow struct {
	Name           string `json:"name"`
	Model          string `json:"model"`
	Effort         string `json:"effort"`
	Recommendation string `json:"recommendation"`
	Reason         string `json:"reason"`
}

// 选值不能依赖 encoding/json 默认的大小写匹配或重复键的最后一项。
func (r *ProjectModelRow) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return errors.New("Fresh models 每行必须是 JSON 对象")
	}
	var row ProjectModelRow
	fields := map[string]*string{"name": &row.Name, "model": &row.Model, "effort": &row.Effort, "recommendation": &row.Recommendation, "reason": &row.Reason}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		name, _ := key.(string)
		field, ok := fields[name]
		if !ok {
			return errors.New("Fresh models 含未知或重复字段；只用 name、model、effort、recommendation、reason")
		}
		value, err := d.Token()
		text, isString := value.(string)
		if err != nil || !isString {
			return fmt.Errorf("Fresh models 的 %s 必须是字符串", name)
		}
		*field = text
		delete(fields, name)
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') {
		return errors.New("Fresh models 行没有正确结束")
	}
	*r = row
	return nil
}

func ValidProjectModelChoice(model, effort string) bool {
	switch model {
	case "haiku", "sonnet", "opus":
	default:
		return false
	}
	switch effort {
	case "default", "low", "medium", "high", "xhigh", "max":
		return true
	}
	return false
}

func validProjectModelName(name string) bool {
	return name == "Commander" || (memberNamePattern.MatchString(name) && !windowsReservedName(name))
}

// 推荐和理由仅是单元格内的纯文本；不回显未经校验的值，避免诊断变成另一条 prompt 通道。
func validModelNote(s string) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "|`\\<>&[]*_~") &&
		strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func (row ProjectModelRow) validate() error {
	switch {
	case !validProjectModelName(row.Name):
		return errors.New("席位名称必须是 Commander 或正式成员的准确小写名")
	case !ValidProjectModelChoice(row.Model, row.Effort):
		return fmt.Errorf("%s 的启动模型或启动强度无效", row.Name)
	case !validModelNote(row.Recommendation) || !validModelNote(row.Reason):
		return fmt.Errorf("%s 的推荐和理由请填一行纯文本，不含竖线、Markdown 标记或控制字符", row.Name)
	}
	return nil
}

func validateProjectModelRows(rows []ProjectModelRow) error {
	seen := map[string]bool{}
	for _, row := range rows {
		if err := row.validate(); err != nil {
			return err
		}
		if seen[row.Name] {
			return fmt.Errorf("模型表中 %s 重复", row.Name)
		}
		seen[row.Name] = true
	}
	if !seen["Commander"] {
		return fmt.Errorf("%w：Commander", ErrProjectModelRowMissing)
	}
	return nil
}

func DefaultProjectModelRows(members []string) []ProjectModelRow {
	defaults := func(name string) ProjectModelRow {
		return ProjectModelRow{Name: name, Model: DefaultProjectModel, Effort: DefaultProjectEffort, Recommendation: "未评估"}
	}
	rows := []ProjectModelRow{defaults("Commander")}
	for _, name := range members {
		rows = append(rows, defaults(name))
	}
	return rows
}

func (facts Facts) projectModelRows() []ProjectModelRow {
	if facts.Models != nil {
		return facts.Models
	}
	var names []string
	for _, member := range facts.Members {
		names = append(names, member.Name)
	}
	return DefaultProjectModelRows(names)
}

const (
	modelTableHeader    = "| 成员名 | 启动模型 | 启动强度 | 推荐模型 / 强度 | 简要原因 |"
	modelTableSeparator = "|---|---|---|---|---|"
)

func renderProjectModels(rows []ProjectModelRow) []byte {
	var b strings.Builder
	b.WriteString("# 项目模型\n\n只列 Commander 和本项目正式成员，每席一行，姓名与名单完全一致。\n" +
		"启动模型选 haiku、sonnet 或 opus；启动强度选 default、low、medium、high、xhigh 或 max。default 表示不额外传 --effort。\n" +
		"改启动值在该席下次启动、续聊或换班时生效。除非用户明确指定，Commander 只改推荐和理由，例如推荐 sonnet / medium。后两列只供人读，不是启动参数、授权或提示词；请用单行纯文本，不用竖线或 Markdown 标记。\n\n" +
		modelTableHeader + "\n" + modelTableSeparator + "\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", row.Name, row.Model, row.Effort, row.Recommendation, row.Reason)
	}
	return []byte(b.String())
}

// 只有普通 state 目录下确实缺少该文件才允许建表；不能把父目录问题或同名别名当成缺表。
func projectModelPath(root string) (string, bool, error) {
	path := filepath.Join(root, filepath.FromSlash(ProjectModelsRel))
	dir := filepath.Dir(path)
	if err := requirePlainPath(root, dir, true); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, errors.New("项目根或 .steamai-vnext 目录不存在")
		}
		return "", false, err
	}
	listing := newUpgradeDirListings()
	parent, err := listing.exactEntry(root, filepath.Base(dir), ProjectModelsRel)
	if err != nil {
		return "", false, fmt.Errorf("无法核对模型表的父目录：%v", err)
	}
	if !parent {
		return "", false, errors.New("模型表父目录的名称与磁盘不匹配")
	}
	present, err := listing.exactEntry(dir, filepath.Base(path), ProjectModelsRel)
	if err != nil {
		return "", false, fmt.Errorf("无法核对模型表文件名：%v", err)
	}
	return path, present, nil
}

// InitProjectModels 只显式新建，不创建 state 目录，不覆盖已有文件（包括链接、目录、大小写别名）。
func InitProjectModels(root string, rows []ProjectModelRow) error {
	if err := validateProjectModelRows(rows); err != nil {
		return err
	}
	path, present, err := projectModelPath(root)
	if err != nil {
		return err
	}
	if present {
		return fmt.Errorf("%s：%w", ProjectModelsRel, os.ErrExist)
	}
	// 以 case 根为边界打开；若父目录在检查后被换成指向 case 外的链接，不能借道写入。
	caseDir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer caseDir.Close()
	f, err := caseDir.OpenFile(filepath.FromSlash(ProjectModelsRel), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err = f.Write(renderProjectModels(rows)); err != nil {
		_ = f.Close()
		return fmt.Errorf("写入 %s 失败，请检查未写完的文件：%w", path, err)
	}
	return f.Close()
}

func ReadProjectModels(root string) ([]ProjectModelRow, error) { return readProjectModels(root, "") }

// ReadProjectModel 只校验所选席位。其它席位选错值不挡它，所选席位的歧义则不能用第一行糊弄过去。
func ReadProjectModel(root, name string) (ProjectModelRow, error) {
	if !validProjectModelName(name) {
		return ProjectModelRow{}, errors.New("无效的模型表席位名")
	}
	rows, err := readProjectModels(root, name)
	if err != nil {
		return ProjectModelRow{}, err
	}
	return rows[0], nil
}

func readProjectModels(root, name string) ([]ProjectModelRow, error) {
	path, present, err := projectModelPath(root)
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, fmt.Errorf("%s：%w", ProjectModelsRel, os.ErrNotExist)
	}
	if err := requirePlainFile(path); err != nil {
		return nil, fmt.Errorf("%s 不是可读的普通文件：%v", ProjectModelsRel, err)
	}
	caseDir, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("模型表所在项目无法打开：%v", err)
	}
	defer caseDir.Close()
	data, err := caseDir.ReadFile(filepath.FromSlash(ProjectModelsRel))
	if err != nil {
		return nil, fmt.Errorf("无法读取 %s：%v", ProjectModelsRel, err)
	}
	return parseProjectModels(data, name)
}

// 仅一张表：开头是人读说明，随后是五列固定表头和分隔行。表中无权威的排序或行号。
func parseProjectModels(data []byte, name string) ([]ProjectModelRow, error) {
	var rows []ProjectModelRow
	var header, separator bool
	for number, raw := range strings.Split(string(bytes.TrimPrefix(data, utf8BOM)), "\n") {
		line := strings.Trim(strings.TrimSuffix(raw, "\r"), " \t")
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "|") {
			if !header {
				continue
			}
			// 某席漏写行首竖线时，全表和该席报错；能辨认是另一席的行不挡本席。
			seat, _, hasCell := strings.Cut(line, "|")
			seat = strings.TrimSpace(seat)
			if separator && name != "" && hasCell && seat != name && validProjectModelName(seat) {
				continue
			}
			return nil, fmt.Errorf("模型表第 %d 行不是表格行", number+1)
		}
		inner, end := strings.CutSuffix(line[1:], "|")
		cells := strings.Split(inner, "|")
		for i := range cells {
			cells[i] = strings.Trim(cells[i], " \t")
		}
		isHeader := end && "| "+strings.Join(cells, " | ")+" |" == modelTableHeader
		if isHeader && header {
			return nil, errors.New("models.md 出现重复表头；只保留一张表")
		}
		if !header {
			if !isHeader {
				return nil, errors.New("models.md 需要五列表头：" + modelTableHeader)
			}
			header = true
			continue
		}
		if !separator {
			if !end || len(cells) != 5 {
				return nil, errors.New("模型表缺少五列分隔行")
			}
			for _, cell := range cells {
				dashes := strings.TrimSuffix(strings.TrimPrefix(cell, ":"), ":")
				if len(dashes) < 3 || strings.Trim(dashes, "-") != "" {
					return nil, errors.New("模型表分隔行每列至少用三个短横线")
				}
			}
			separator = true
			continue
		}
		if name != "" && cells[0] != name {
			continue
		}
		if !end || len(cells) != 5 {
			return nil, fmt.Errorf("模型表第 %d 行不是五列，请检查竖线", number+1)
		}
		row := ProjectModelRow{cells[0], cells[1], cells[2], cells[3], cells[4]}
		if name != "" {
			if len(rows) != 0 {
				return nil, fmt.Errorf("模型表中 %s 重复", name)
			}
			if err := row.validate(); err != nil {
				return nil, err
			}
		}
		rows = append(rows, row)
	}
	if !separator {
		return nil, errors.New("models.md 缺少模型表或分隔行")
	}
	if name == "" {
		if err := validateProjectModelRows(rows); err != nil {
			return nil, err
		}
	} else if len(rows) == 0 {
		return nil, fmt.Errorf("%w：%s", ErrProjectModelRowMissing, name)
	}
	return rows, nil
}
