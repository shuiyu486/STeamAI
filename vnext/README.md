# STeamAI case 合同与模板

`vnext/**` 是 canonical `/steamai` Fresh 时物化到 case-local `contracts/` 的声明式合同源。三线交付结果与未解决问题见 `docs/professional-delivery-results.md`；其它历史证据按 `docs/context-routing.md` 路由，不据旧验收证明新行为；用户入口是 Windows 原生 `steamai.exe` + `.claude/skills/steamai/SKILL.md`。

任务按结果分工，具体方法交给当前授权内的智能成员。共享自主协作与确认边界由 case 模板承载，角色只补自身职责；普通探索不逐步审批，关键结论仍按证据合同审查。不新增任务字段、控制面或成员必读文档。

本目录只使用 Markdown 声明：

- case 与成员目录的 `CLAUDE.md`；
- Claude Code 原生独立 session、resume/attach/respawn、跨会话消息和 tactical subagent；
- artifact、evidence、finding、append-only review、proof-carrying replay、V0–V4 maturity、immutable learning candidate、manifest-bound immutable `blind-review.json`、calibrated comparative evaluation、exact batch review 与 explicit opt-in field outcome；
- Git 与用户确认后的 canonical working-tree pack 变更。

它不包含 runtime executable 或脚本。生产 `steamai.exe` 位于 `cmd/steamai` / `internal/steamai`，只负责安装/Fresh/update/uninstall/卸载后窄自清理/exact apply/synthetic readonly matched evaluation bundle/可见启动/当前项目模型表的查看与显式初始化/瞬时互斥/说明文件报数与旧交接归档，不承担团队控制面。旧 Go control plane、session host、PowerShell façade、adapter、旧项目 importer 与兼容入口均已删除。

## 目录

- `templates/case/CLAUDE.md`：case 共享边界与 durable roster。
- `templates/member/CLAUDE.md`：正式成员身份和当前任务。
- `templates/roles/`：Commander 按需组队时合并的角色片段。
- `templates/research/`：artifact/evidence/finding/review/replay/evaluation/attestation/blind-decision/candidate/batch review/field outcome 模板。
- `capabilities.md`：Claude Code 原生能力和降级边界；「项目模型表」说明可手改的 `.steamai-vnext/models.md`，它不是固定合同或 pack snapshot。
- `acceptance.md`：自动与真实 Windows/Claude Code 验收分层。
- `learning-feedback.md`：accepted evidence chain → candidate eligibility/maturity → thematic exact batch → 用户确认 → working-tree apply。
- `verified-learning.md`：V0–V4、proof-carrying replay、evaluator calibration、comparative promotion 与 field outcome 的唯一详细合同。

project-local `/steamai` 直接来自 Fresh preview 时 canonical working tree 中 current stage-0 tracked skill 的 exact bytes；HEAD blob 只作历史 anchor，`vnext/` 不保存第二份 skill mirror。

外部 case 同时得到 `.steamai-vnext/contracts/` 中全部模板、learning 合同与 verified-learning 合同，以及 selected pack（主包）、可选一个不同的辅助包与完整 `common/**` snapshot。common 只复制一次；辅助只按任务提供方法，learning destination 仍仅限主包。沿用同一 v2 snapshot parser，辅助字段缺省表示单包，不给旧 current 补字段、补包或更新模板。Fresh preview 绑定主辅 identity/tree、source record、初始项目模型表与 target pre-state；Apply 先在 sibling staging 验证完整 state tree 和 payload digest，再发布 exact project-local skill，最后发布 completed marker。分发后日常 current case 不读取 mutable source checkout。verified-learning 引入前的 case 按通常的项目识别和模型表要求启动后仍可继续原任务；缺表先在项目根运行 `steamai models --init`。这不改变 learning 资格：新版 learning helper 会在解析旧 artifact 前以明确 capability error 拒绝 preview/apply；不提供迁移、旧 parser 或字段推断。

专业操作工具留在 pack 的显式入口，不放入本目录。当前唯一 IDA exporter 随 snapshot 固定，只有获准后才调用；存在脚本不改变 `vnext/**` 的 Markdown-only 合同。跨步骤/联合问题使用现有 E/F/R 的条件性提示，综合 F 直接绑定所有连接 E，不新增任务字段或 F 图递归校验。

## 验证原则

自动 tests 证明 deterministic filesystem/Git contract，并通过 fake Claude 覆盖 SuiteSpec prepare→逐 slot run→manifest-bound blind-review packet→SuiteManifest finalize、失败证据保留与 Gate 3 fail-closed；Windows native test binary 还验证 suspended→Job→resume 的普通执行路径，但这些测试不证明真实模型 calibration 或 timeout 下的完整 process-tree cleanup。真实 Windows setup/PATH/process tree、可见 Claude Code 会话、用户纠偏和跨会话消息必须按 `acceptance.md` 独立验收；成员启动的 `--name` 只提供原生寻址提示，消息验收仍须在同一 Claude Code 配置域取得 inventory 的 exact cwd→name，并与 `ListAgents` 当前可达 name 唯一相交，再核对发送 `success:true` 与接收记录。已执行的 live 证据与限制只记录在对应验收记录（历史批次按 router 追溯），不在本目录复制第二份状态。只有重复出现且无法由 Claude Code 原生能力与简单文件解决的问题，才允许增加窄职责、无状态 helper。
