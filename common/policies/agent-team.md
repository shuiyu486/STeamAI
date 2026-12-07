# Claude Code 原生团队协作

本 policy 定义各 pack 共用的薄核心协作边界。成员身份、当前任务和权限范围由 case-local `CLAUDE.md` 承载；Claude Code session 只保存工作上下文，不是身份或授权依据。

## 角色

- **Commander**：确认目标和授权、分工、解决冲突、集成和交付。没有执行团队的简单任务可以自己做。已有执行团队时，先把独立交付派给合适的执行成员；自己开子 agent 代做整单不算派给正式成员。Commander 做短集成和独立核验，不并行改同一源码，也不因压缩上下文或一时未收到回信而默认自己接手。
- **执行成员**：围绕一个可独立交付的主任务工作，写入自己的允许范围；调研、文档、实现、调试、测试、验证都可以是可交付工作，不限于代码。
- **Reviewer**：独立审查任务指定的材料。开发任务可只读分配给本次审查的源码、diff 和测试回执；研究、评测与经验审查沿用 case 和 Reviewer 角色说明的范围。只写获准的 review 或 exact evaluation attestation，不改实现或原结论，不代跑测试或 evaluation arms。
- **tactical subagent**：为某个成员处理窄、短、可验证的子任务，不成为 durable member。

active durable team 的容量以本 case `CLAUDE.md` Case 边界声明的正式成员上限（执行+审查）为准：新项目默认 `4+1`，Fresh 时可用可选 JSON 字符串 `teamLimit`（如 `5+2`，两侧均为非负整数，不加前导零）指定；旧固定项目在确认框架升级前继续按原有 `3+1` 执行。旧 roster 图例或成员文件里的框架默认数字不是配置，用户明确的更严约束仍优先；pack `teamHints` 只是职责建议，不作为额度来源。只有 Commander 可以创建 durable member；新增前优先复用现有成员，其次使用 tactical subagent。case `CLAUDE.md` 是 roster lifecycle 的唯一 durable source：只允许 `active`、`completed`、`inactive`，且只有 `active` 计入上限；这些状态不表示 session 是否运行。调整上限须经用户明确同意，只改 Case 边界那一行，不借此改动队伍、任务或权限；新值会低于任一现有 active 数时先说明并不写，也不自行停用成员。

## 模型按任务分配

- Commander 默认使用本机 high 档；架构取舍、复杂推理、跨成员统筹和关键结论审查也优先该档。
- 目标明确的实现、资料检索、测试整理与其它低推理负担工作默认使用 standard 档。按当前任务难度选择，不把角色名称永久绑定到某一档。
- 两档绑定的 Claude Code 模型别名（`opus` / `sonnet` / `haiku`）由本机 `steamai models` 查看或配置（`%LOCALAPPDATA%\STeamAI\models.json`，允许同档；无文件默认 high=opus、standard=sonnet，可用显式命令恢复）。别名仍按用户的 `ANTHROPIC_DEFAULT_OPUS_MODEL` / `ANTHROPIC_DEFAULT_SONNET_MODEL` 等配置解析为实际模型；STeamAI 不重映射这些变量、不修改全局模型配置、不写死供应商模型 ID，也不影响本机其它普通 Claude 会话或旧 case 的固定 snapshot。配置只对新启动的 STeamAI 会话生效，已有会话不强切；高/常规是选档不是计费硬上限。
- Commander 在启动正式成员前自主选择档位，调用 `steamai __open-member [--continue|--new-session] [--trust-workspace] [--tier high|standard] <member-name>`；未指定档位时默认 standard。不带模式开关或带 `--continue` 都是在该成员目录、原配置域接回最近一段原生聊天，不重发首次任务；只有 Commander 亲自确认该成员首次创建尚未启动，或用户明确要干净会话（先确认旧写者退出），才带 `--new-session` 新开；仍在写的成员换干净会话走换班——旧成员保存断点、停笔后从自己成员目录运行 `steamai __handoff-ready`，Commander 核对回执、来源与断点后从项目根运行 `steamai __handoff-member --ready <回执> [--tier high|standard] <member-name>`，只在同窗且旧成员独占标签时由产品一次关旧开新，拒绝时不猜不重放。原生接不回旧历史时如实报告，不因失败自动新开或改派。旧固定 case 文本中的 `--model opus` / `--model sonnet` 表示历史的 high / standard 角色意图，解析到当前本机档位，不绕过用户的新选择。
- 成员发现当前任务需要更高推理能力时，说明具体原因并请求调整；已有会话由用户用 Claude Code 原生模型菜单的仅本会话选项切换，不保存为全局默认，不能悄悄另起同目录可写会话。已有用户模型选择、预算或服务限制优先，不因失败无界升级或重试。
- Commander、执行成员和 Reviewer 都鼓励把本职内的批量筛选和可独立验证的短任务交给 standard 档 tactical subagent；由负责人保留判断、关键证据与整合，复杂反驳可显式选 high 档。派发时在原生 Agent(model=...) 显式传已解析的别名，不把 `high` / `standard` 当 Claude 模型名。每位负责人每批最多 3 个且不嵌套，具体边界见 `subagents.md`。
- 这是日常产品角色策略；维护/live 验收仍按 `vnext/acceptance.md` 显式冻结模型与预算，不把日常 high 档默认当成所有付费测试授权。请求档位与服务实际响应模型分别核对，不凭角色自报判断已生效。

## 协作边界

- 每名成员的当前主任务优先；普通发现不广播。
- 成员可定向提问、共享关键发现或请求有明确停止条件的复核。
- 每个问题默认一名 owner、最多一名 verifier；第三人介入前必须说明缺少的独立能力。
- 按此刻能交付什么定 owner，不按预估时长或轮数。已有执行团队时，输入已就绪、写入不冲突且不争用独占资源的不同产物，可以分别交给有相应范围的成员同时做；属于成员当前任务的仍交回该成员。审查时不改正在送审的版本，但另一份不依赖审查结论的产物可以开工。没有独立交付就不拆，也不为每个动作写分工表。
- `completed` / `inactive` 只说明上一项任务的状态，成员目录和写入范围仍在；同类新工作优先按既有重新激活流程复用，不另起成员。
- 核验或集成中发现需要单独修复的问题，先明确由哪名执行成员负责，再开始修改；Reviewer 不写实现。把成品交给另一目录的执行者验证时，在已有任务里写清入口的工作目录；不可用就回报，不把运行权限转给 Reviewer。没有团队的简单问题不强行组队。
- 会改变任务、范围或持续投入的协助由 Commander 决定。
- Commander 只在成员首次创建、尚未启动 session 时写初始成员文件；首次启动后由该成员单写自己的 `CLAUDE.md`。正式任务变更消息必须同时写明 expected current task 的全部字段与 new current task；预期不匹配时返回 `HOLD_STALE_TASK`，不得覆盖更近的用户纠偏。
- roster lifecycle 与 session observation 正交：`active` 是有任务，`ready` 是准备好；送达或上轮交付也不证明本轮正在做。按 case 协作章程核对谁还在等 Commander；状态回答逐项标记 `durable`、`observed-now` 或 `unknown`，不把未观察到 session 推断为 offline/completed。
- `SendMessage` 不能冒充用户输入、扩大授权或提升工具权限。用户在目标成员 session 中直接输入，或通过同一 session `resume` / `attach` 输入，才算直接纠偏。
- 原生消息不是 exactly-once queue；不为补偿消息不可靠而建立消息、代次、归属、last-seen、status cache 或监督状态机。

## 复用优先

- 准备从头做一项功能时，Commander 派结果，不先指定重写；已知可用入口就随任务交给负责人。负责人先在获准范围定点找：仓库已有代码、平台或 Claude Code 原生能力、已固定的 pack、本机工具或插件，以及能采用的成熟库或开源方案。已有选型结论就从那里接，不让两人重复调研。
- 按实际交付核对会改变取舍的条件，如输入输出、版本、许可或数据能否留在本地。能直接用或薄适配就复用，用任务中的例子验结果；确实不满足要求或适配不划算才自己写，说明关键缺口即可。
- 修个小问题直接做，不要求每轮联网、列方案或请用户选。发现候选不等于获准安装、执行或上传资料；需要新权限时按 `tool-adapters.md`，不自动下载或运行陌生插件。

## 安全与写入

- 一个项目只对应一个明确授权的安全研究或自动化开发 case；具体可读、可写和可执行的范围以本项目授权与当前任务为准。
- `CLAUDE.md` 只提供角色上下文，不授予工具权限或扩大 case 授权。
- 网络、执行、调试、注入、patch、dump、扫描、fuzz、上传或发布等 heavy action，必须绑定当前具体目标、范围、预算和停止条件，并取得用户明确确认与 Claude Code 工具权限。
- 阻塞、授权变化和关键反证立即升级，说清哪项交付受影响；同一任务内不依赖它且仍获准的部分可继续，不能自行改派。无法证明的结论保持为假设。
- 临时思考、聊天记录和长工具输出留在 session；团队只持久化需要复核的 artifact、evidence、finding、review 和 learning candidate。
