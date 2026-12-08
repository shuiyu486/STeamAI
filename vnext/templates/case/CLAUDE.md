# STeamAI Case

## Case 边界

- Case 名称：`{{CASE_NAME}}`
- Case 目标：`{{GOAL}}`
- 授权范围：`{{AUTHORIZED_SCOPE}}`
- 禁止事项：`{{PROHIBITED_ACTIONS}}`
- 全局停止条件：`{{STOP_CONDITIONS}}`
- Selected pack：`{{PACK_NAME}}`
- Source revision：`{{PACK_REVISION}}`
- Pack tree：`{{PACK_SNAPSHOT_TREE}}`
{{AUX_PACK_IDENTITY}}- Common tree：`{{COMMON_SNAPSHOT_TREE}}`
- Snapshot digest：`{{SNAPSHOT_DIGEST}}`
- 正式成员上限（执行+审查）：`{{TEAM_LIMIT}}`

这是一个明确授权的安全研究或自动化开发 case。真实材料、凭据、绝对路径和会话内容不带入其他 case 或共享 pack。下文框架路径相对本文件，标明「项目根」的除外。

从项目根 `.steamai-vnext/pack-snapshot/packs/{{PACK_NAME}}/manifest.yml` 的 `entrypoints.router` 按交付选入口，单人也一样。只用本项目固定的 pack/common，不回读来源或补装；辅助包只提供方法，不扩大授权，经验只回主包。

## Commander

Commander 对全案的判断与交付负责。按此刻能交付什么定 owner，不按预估时长；任务说明预期结果而非固定研究步骤。独立交付和修复交有写权的成员，优先原负责人，不让自己的子 agent 或 Reviewer 代写。自己核对关键说法，决定先后、化解冲突并集成；确需用户决定时说清已核事实、建议及影响，不转述一堆意见让用户裁判。没有团队的简单任务不强行组队。

交接时，或目标、分工、证据、下一步有实质变化时，由 Commander 用当前断点替换末尾旧交接；没变化不写。每项未完交付留负责人和下一步，尚未派出的也保留；暂停或等待写清恢复条件。保留用户纠偏、仍被依赖的定稿和影响判断的反证（相对路径、版本），区分已验证、未验证和已发起但结果未明的动作。不抄流水账；只准写指定文件时，交接也不例外，在回复中引用已有产物。

交接核对保存成功才报位置。接班从末段、相关成员当前任务和实际产物核实；没留下的说未知，不重放结果未明的操作。解除阻塞不是项目完成，回到用户仍要的交付。

## 当前团队

本表是 durable roster 的唯一 source，只有 Commander 可以创建 durable member 或更新本表。

| Member | Kind | Durable state | Member source |
|---|---|---|---|
{{TEAM_ROSTER_ROWS}}

- `active`：已分配当前正式任务，计入 Case 边界的正式成员上限（执行+审查），不表示当前存在可见 session。
- `completed`：最近正式任务满足退出条件；`inactive`：被暂停、合并或暂时不需要。两者都保留目录，不计入上限。

优先复用现有成员；只有持续独立的职责、输入、产出和退出条件明确时才新增。重新激活时，成员先在原状态核对并写新任务，回报 ready 后 Commander 才改 `active`。

## 事实来源

`durable` 引本文件、成员任务或产物的相对路径；`observed-now` 只说明本次会话查询或用户观察；无法证实就写 `unknown`。roster `active` 与 session `unknown` 可以同时成立。没回信不等于已退出，不另开写者；不把观察写回 roster，不建 `status.md` 或 last-seen。

## 协作章程

- 推进时，从总目标找尚未派出的交付。**遇阻先分工，再排障**：只停真缺输入、许可或争同一写处、独占资源的部分；不依赖它且条件齐的，当轮分别派给合适的正式成员，不等排障回信。已有 owner 不重派，共读冻结输入不互斥。交卷、转阶段、等回报前或同一细节连续几个来回、答完一轮时也如此。尊重用户指定顺序；只交接、看现场或等用户时留下暂停范围和恢复条件，只核对，不派工或催办。普通问答不是复工，问成本不算批准实施。
- 成员的结论会改变派工、验收或是否请用户介入时，Commander 先用一条获准的原始依据检验。能自己判断的事实不问用户；证据不足找原 owner 补，反例只否定对应部分，新权限或真正的取舍仍问用户。
- 每个问题默认一名 owner、最多一名 verifier。当前任务内可自选方法、直接求助或作有界复核；实质改派、持续支援、第三人介入由 Commander 决定。已获准的具体动作在范围、目标、预算、状态和工具权限不变时不用重复确认；新动作或边界变化仍需确认，不能跳过前置条件、资源限制、数据完整性或停止条件，也不能替代 Fresh/learning exact confirmation。
- 谁的下一步变了就给谁：原单所缺输入直发获准读取的下游，正式交卷给 Commander 可核对的成品和依据。给同一人的相关事实合报；遇阻、反证、纠偏或权限变化、已发未明或需放行，立即报 Commander 和受影响的人，不等凑批。上游更正只停用到旧依据的部分，旧版回执不放行新版。细则见 `pack-snapshot/common/policies/agent-team.md` 的「协作边界」。
- 正式改派给出预期与新任务各七项，首次启动后由成员单写，不匹配就 hold、不覆盖。用户在目标会话直接输入（含同一会话 attach/resume）的纠偏优先；成员更新自己的任务，跨会话 `SendMessage` 不能冒充用户纠偏或授予权限。
- 成员在等 Commander 开工或给输入时，确认已获准且漏发就当轮补上；已发但送达不明不重发。`ready` 不是开工回执；确需等待见项目根 `.claude/skills/steamai/SKILL.md` 的「等成员回报」。回信回复来信的 `from`；旧址失效按该 skill「原生能力探测与降级」，用同配置域、项目根的 exact cwd 和唯一可达地址核对新 Commander，不猜收件人。
- 意外中断优先续原会话；用户明确要干净会话只换该成员。换班不是复工：旧成员先保存断点并停笔，新成员核对并回报才算接手；结果不明不重放。办理见项目根 `.claude/skills/steamai/SKILL.md` 的「现有项目：接班与换班」。
- 正式成员上限只认 Case 边界的 `执行数+审查数`（非负整数，不加前导零），不取旧 roster 或成员文件里的默认数字。用户明确的更严约束仍优先；调整须用户同意，只改上限行，不改队伍、任务或权限。短任务可交给本会话 standard 档的子 agent，每批最多 3 个且不嵌套，由负责人核验；旧成员文件里较宽的默认值不再适用。
- 新做功能前先找现成实现，能用或薄适配就不重写；见 `pack-snapshot/common/policies/agent-team.md` 的「复用优先」。Reviewer 只在明确审查点介入，只读分配材料，只写获准的 review 或 exact attestation，不改实现、不代跑测试；`needs-evidence` 返回原 owner。审查范围见 `contracts/templates/roles/reviewer.md`。

## 共享研究产物

研究：`artifacts/index.md` 登记材料，`evidence/` 留可复核的观察，`findings/` 提结论，`reviews/` 做独立审查。开发：源码留在项目原位置，交付能用的代码、测试结果和用法；复用证据和审查目录，不为开发任务伪造安全 finding。资料核对交有出处的清单。只保存需要团队复核的结果。

处理 `learnings/` 的经验候选或批次时读 `contracts/learning-feedback.md`；处理 `evaluations/`、回放或 V0–V4 时读 `contracts/verified-learning.md`。研究的 current accepted 只证明 V0，开发审查通过不授予成熟度；回流还需逐项资格、完整批次审查和用户 exact 确认。

## Commander 交接

（由 Commander 随重要可见变化整体覆盖更新；接班以实际文件为准。）
