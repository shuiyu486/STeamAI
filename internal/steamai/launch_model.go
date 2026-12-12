package steamai

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/shuiyu486/STeamAI/internal/steamai/casebootstrap"
)

const commanderSeat = "Commander"

// 只携带一次启动的两个已选值；推荐和理由不跨过启动边界。
type launchModel struct{ model, effort string }

func (m launchModel) claudeArgs(roleHint string) []string {
	const policy = "正式席只按项目模型表中本席的已选值启动；除非用户明确指定，Commander 只改推荐和理由。" +
		"短子 agent 不入表，默认用继承本席模型和思考强度的通用 agent，不传 model；用户有更具体要求时优先。维护验收另按其模型与预算约定。"
	args := []string{"--model", m.model, "--append-system-prompt", policy + "\n" + roleHint}
	if m.effort != casebootstrap.DefaultProjectEffort { // 不额外传强度，不重置原生会话设置。
		args = append(args, "--effort", m.effort)
	}
	return args
}

func resolveLaunchModel(root, name string) (launchModel, error) {
	row, err := casebootstrap.ReadProjectModel(root, name)
	if errors.Is(err, os.ErrNotExist) {
		return launchModel{}, fmt.Errorf("尚无项目模型表；启动 %s 前请在项目根运行 steamai models --init（%w）", name, err)
	}
	if err != nil {
		return launchModel{}, fmt.Errorf("请核对 %s 中 %s 的已选值：%w", casebootstrap.ProjectModelsRel, name, err)
	}
	return launchModel{row.Model, row.Effort}, nil
}

func (a *app) modelsCommand(args []string) error {
	initialize := len(args) == 1 && args[0] == "--init"
	if len(args) != 0 && !initialize {
		return errors.New("用法：steamai models 查看项目模型表；steamai models --init 只在缺表时建立")
	}
	root, err := a.projectRoot()
	if err != nil {
		return err
	}
	state, current, notes, err := inspectLaunch(root)
	if err != nil {
		return err
	}
	if state != caseCurrent {
		return errors.New("请在已建 STeamAI 项目的根目录查看或初始化项目模型表；未改动任何文件")
	}
	path := filepath.Join(root, filepath.FromSlash(casebootstrap.ProjectModelsRel))
	rows, err := casebootstrap.ReadProjectModels(root)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if !initialize {
			_, err := fmt.Fprintf(a.stdout, "项目模型表 %s 尚未配置。请在项目根运行 steamai models --init。\n", path)
			return err
		}
		for _, note := range notes {
			if note.BlocksMembers {
				return fmt.Errorf("%s；请先核对项目名单与人数，未创建模型表", note.Text)
			}
		}
		var names []string
		for _, member := range current.Roster {
			names = append(names, member.Name)
		}
		rows = casebootstrap.DefaultProjectModelRows(names)
		if err := casebootstrap.InitProjectModels(root, rows); err != nil {
			return err
		}
	case err != nil:
		return fmt.Errorf("请核对项目模型表 %s：%w", path, err)
	case initialize:
		return fmt.Errorf("项目模型表 %s 已存在，不会覆盖；请直接编辑现有表", path)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "项目模型表：%s\n席位\t已选模型\t已选强度\t推荐\t理由\n", path)
	for _, r := range rows {
		fmt.Fprintf(&text, "%s\t%s\t%s\t%s\t%s\n", r.Name, r.Model, r.Effort, r.Recommendation, r.Reason)
	}
	text.WriteString("你可以手改启动值，也可明确让 Commander 改指定席位。推荐和理由不参与启动；修改只影响该席下次启动、续聊或换班，不切换已运行的会话。default 表示不传 --effort。\n")
	_, err = io.WriteString(a.stdout, text.String())
	return err
}
