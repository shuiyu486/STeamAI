# Claude Code 原生能力契约

## 必需能力

vNext 薄核心只假定：

- 用户能从指定成员目录启动一个普通、可见的 Claude Code 会话；
- 该会话自动加载启动目录及父目录的 `CLAUDE.md`；
- 用户能直接观察、输入、暂停和恢复该会话；
- 成员能读取被明确加入访问范围的 case 根目录。

成员启动目录是 `.steamai-vnext/members/<member>/`。Windows 10/11 x64 正式路径由 Commander 在 case 根调用：

```text
steamai __open-member [--continue|--new-session] [--trust-workspace] <member-name>
```

原生入口确认项目认得出、该成员已登记在「当前团队」表、名单与人数没有待处理的问题，并验证成员目录与 `CLAUDE.md`，然后从该目录启动用户可见、可输入的普通交互式 Claude Code 会话。位于 WezTerm 时，按当前 `WEZTERM_PANE` 在同一窗口新开标签；标签承载独立正式成员，不是 subagent 或 split pane。不在 WezTerm 内但能找到它时打开新的 WezTerm 窗口；未安装时保留原生 console。已选 WezTerm 后失败就报告，不重试其它窗口或重复启动、不向已有标签发送输入。按下文「项目模型表」取该成员行的启动值；用 `--append-system-prompt` 指向本项目角色规则，`--name <member-name>` 给原生 session 一个可读的寻址提示，`--add-dir <CASE_ROOT>` 加入 case 根访问范围。这条基础启动路径要求支持 `--name` 的 Claude Code 2.1.76 或更高版本。session name 不构成成员身份；发送前先在与目标会话相同的 Claude Code 配置域运行原生 `claude agents --json`，将 exact member cwd 唯一映射到实际 session name，再用 `ListAgents` 确认同名 peer 此刻可达，只有两边唯一相交才向该 name 发送。用户从窗口出现起即可观察、输入、暂停和纠偏；该入口不使用 `--bg`，不保存 PID/session ID，也不管理成员任务或生命周期。打开失败时才展示从成员目录执行 `claude --model <启动模型> [--effort <启动强度>] --name <member-name> --add-dir <CASE_ROOT>` 的等价手工 fallback（`default` 省略整组 `--effort`）；fallback 与本次请求的会话模式一致：恢复请求展示恢复形态（含 `--system-prompt-snapshot off --continue`），显式 `--new-session` 才展示新会话形态，不把新会话命令冒充恢复指引。

对已存在成员，普通重开与显式 `--continue` 是同一条恢复路径：不带模式开关（包括同时带 `--trust-workspace` 的普通重开）等价于 `--continue`，不会因缺省开关把旧成员当首次启动。helper 在该成员的专属 cwd、原 Claude 配置域内传 `--system-prompt-snapshot off --continue`，保留 `--add-dir <CASE_ROOT>`，接回该目录最近一段原生聊天，不发首次任务消息。由 Claude 按当前目录选历史，不从项目根取最近一条，不接受调用者传入的 session ID，也不查询、保存 session ID 或会话状态。若同一成员目录曾另开过会话，`--continue` 只指最近一次；需要更早一段、最近混入误开的新聊天或不能确认时，都不得用「接最近一次」覆盖性猜测，由用户人工到该成员目录用 Claude 原生 `--resume` 选择，不猜 ID。原生接不回旧历史（无历史或历史不可用）时如实报告失败原因与可执行下一步，绝不因恢复失败自动改开新会话或改派任务。开窗回执只证明已请求打开，不证明旧历史可用。

启动与续聊的角色导航只指向本项目规则。项目 skill 与合同、含 common 的固定包分组核对；哪组未通过，Commander 和成员就收到不采信该组的提示，启动器也不再指向该组办事。仅按已确认的授权与任务处理其余部分。这是启动参数和提示的边界，不阻止原生会话自行发现文件。旧会话里的 skill 简介可能仍是旧版；Commander 开发分工或改派前直接读项目 `.claude/skills/steamai/SKILL.md` 首节，结合章程判断哪些工作还可并行。遇阻或采信成员结论前也按该页核对。执行成员的多人开发与复用入口是本项目固定的 `common/policies/agent-team.md`。已读且未变的内容不重复加载。不替换旧成员任务，启动器也不派工、不判断结论或代选工具。

`--new-session` 是唯一的显式新开路径：只有 Commander 已亲自确认该成员是本次首次创建、尚未启动过会话，或用户明确要求干净会话（只换目标成员，且先确认旧写者已退出）时才传入；此时才新开对话并由入口发送开工提示。Fresh 首次分发的每个成员都传 `--new-session`；仍在写的成员换干净会话不走这条手动路径，由下一段的换班入口一次关旧开新。`--trust-workspace` 只代表工作区信任准备：不代表首次创建、不能区分历史，带它的普通重开仍按上一段恢复最近聊天。

正式成员换班是给仍在写的成员换干净会话的原生路径，不由用户代为关旧开新。旧成员先把有权写的断点保存进自己的成员文件或产物并停笔，再从它自己的成员目录运行 `steamai __handoff-ready`：该入口只对由本版启动器在 WezTerm pane 内启动、且回执属于当前标签的会话有效，第一行输出绑定该次启动的一次性回执，其后是工具量出的实量（成员任务文件与主档的字符数、成员文件的字节数与 SHA-256，超预算时附提醒），不写任何文件；旧版启动器启动的会话没有可核对回执，只保留交接，不自动关窗。旧成员把回执、实量与断点位置原样用已核实原生消息发回；Commander 核对来源、exact cwd，并确认新班从自己的任务或项目交接能找到且有权读该断点后，从项目根运行 `steamai __handoff-member --ready <回执> <member-name>`。该入口只验证指定旧会话已发 ready 回执，不替 Commander 判断交接内容是否保存或正确；还要核准旧标签与 Commander 同属一个 WezTerm mux 的同一窗口、且旧成员独占该标签——被拆分的标签不关，不连带其中的其它 pane；满足才一次性触发旧会话按自己的退出路径结束，随后等旧标签真的消失、成员目录空闲（旧进程稍晚才放开目录时最多等 5 秒，不结束任何进程），才从原成员目录开新对话，明确告诉新班「这是原成员的接班，不是首次建员」并指向本项目的换班说明；不把回执或旧聊天带给新班。任何一步失败或结果不明（非同窗、回执失效、旧标签已消失、该成员已有换班在途或已发起过一次）都停止并如实报告，不重放换班、不强关进程、不猜目标标签；旧成员已停笔、断点已保存，按停手继承处理。新会话的开工提示从成员目录指向本项目 `../../../.claude/skills/steamai/SKILL.md` 的换班段；只接替旧班时核对断点并按原任务和暂停条件回报，首次建员照本单办理。关旧成功只证明旧写者退出，新会话回报接手前不算换班完成。启动器没有「只关、下次自动开新」的成功模式，也不把换班意图存为恢复开关。若需跨轮，Commander 在原有交接中保留干净接班的决定和断点；核对已有接班者，无接班者、无启动在途且旧写者已退出才显式新开。普通重开仍只续原目录、原配置域最近的原生聊天，可能仍是旧的。同一成员目录在同一配置域与 mux 仍只允许一个 STeamAI 会话。

`--trust-workspace` 是内部显式选项，只在用户对本次 case 初始化的批准明确涵盖成员工作区信任时由新版 canonical skill 传入，可与任一会话模式组合：原生入口在全部成员校验通过后、打开窗口前，向当前配置域的 Claude Code 项目记录写入该 exact 成员目录的 `hasTrustDialogAccepted: true`，用户无需逐个点击信任框。该选项只做信任准备，不是首次创建的标志，也不参与选择要恢复哪段历史。该写入只发生在校验通过的 exact 成员目录上：复用与原生一致的 `.claude.json.lock` 目录锁和原子替换，其余 JSON 内容逐字节保留，已信任时零写入。原生对 git 仓库内目录的信任锚定最近 repo root，因此只有两种锚被允许——exact 成员目录与 case 根（case 建在仓库根，范围恰等于本次 case 授权）；case 位于仓库子目录（锚超出 case）或成员与 case 根之间存在嵌套仓库时，该成员启动以具体原因停止并列出可执行下一步，不降级弹框、不扩大信任、不静默重试。配置畸形、存在重复/大小写别名键或锁持续被持有时同样停止。不带该选项的调用保持原有行为，不为旧 case 静默新增信任。

正式 Commander/member 启动仅在新进程环境中移除 `CLAUDECODE` 与 `CLAUDE_CODE_CHILD_SESSION`：后者可能由 Commander 的 shell 工具继承，若带入独立交互会话会令 Claude Code 关闭 transcript 保存。不得用全局修改或强设 `CLAUDE_CODE_FORCE_SESSION_PERSISTENCE` 替代这条边界，也不覆盖用户其它明确的历史保存选择。

会话内打开成员窗口时，有既有 WezTerm mux 就由其 server 开标签；原 mux 定位丢失时明确报错，不退回会话进程组内开窗。没有 mux 时，由该会话自己的 STeamAI 启动器代开。此入口只在会话存续期间接受本机请求，按项目物理标识、已声明的成员名和会话模式（接回最近一段或显式新开）办理。启动器按自己绑定的项目复查成员，使用该成员的启动选值与父侧配置域；请求不能指定命令、路径、环境、信任写入或新的授权。发出请求后没有收到回执，不自动再开一次。

WezTerm pane 由 server 派生，不能假定继承 Commander 的临时 shell 环境。两条可见路径统一调用内部 `__member-session`。父启动器冻结本次的启动模型、启动强度，并传入成员名、`--config-dir <目录或->` 和会话模式 `[--continue|--new-session|--after-handoff]`；helper 在 pane 内复用成员校验，清理上述标记后前台执行 Claude Code，不从 WezTerm server 环境或磁盘重新取值。普通恢复不发开工词；显式新开用通用开场词；内部 `--after-handoff` 只选择接班开场词，不是 `__open-member` 的选项，也不是授权、关窗指令或持久恢复标志；不嵌套开终端，不写信任或其它配置，不接受任意 exe/env 载荷。`-` 明确清除 server 的 `CLAUDE_CONFIG_DIR`、使用默认配置域；非默认域传绝对目录，仅影响 Claude 子进程。不把 token、完整环境或设置文件内容放进命令行。用户在 Claude 配置中定义的模型槽位继续生效；临时 shell 的其它变量不保证跨 WezTerm server 继承。

### 项目模型表

`.steamai-vnext/models.md` 是可手改的 case 文件，不放进日常全文加载的 `CLAUDE.md`，不是不可变 snapshot，也不进入 learning。第一列是 `Commander` 或「当前团队」里正式成员的准确名字，一人一行，不替代 roster。以下例子故意把启动值和建议写得不同：

| 成员名 | 启动模型 | 启动强度 | 推荐模型 / 强度 | 简要原因 |
|---|---|---|---|---|
| Commander | sonnet | default | sonnet / default | 统筹文档交付 |
| reviewer | sonnet | medium | opus / high | 要独立核对两份矛盾的结论 |

- 只有启动模型、启动强度参与请求。模型选 `haiku`、`sonnet` 或 `opus`；强度选 `default`、`low`、`medium`、`high`、`xhigh` 或 `max`。`default` 不传 `--effort`，其余值以 `--effort <启动强度>` 请求，可用性取决于 CLI、模型和环境/网关。上例的 reviewer 请求 `--model sonnet --effort medium`，不会请求推荐的 Opus。模型别名由 Claude Code 按当前配置解析，STeamAI 不重映射 `ANTHROPIC_DEFAULT_*_MODEL`、不硬编码厂商模型 ID、不写用户模型配置。请求不等于网关实际返回模型，也不是计费硬上限。
- 首次建队按任务写每人的推荐和理由，用户已指定的启动值优先，随整份 Fresh exact preview 一次确认。之后 Commander 只改推荐和理由；只有用户明确指定才改已选值，用户也可直接手改。新增成员同样安排，只补新行；任务难度变化不触发自动升降。首次打开、正常续聊和干净换班使用表中当时的选值，已有会话不强切。用户在会话里临时改模型或强度，不改回，也不写回项目表；不为换模型另开同目录可写会话。
- 已建项目的 Commander 和正式成员只按本席的项目表行启动。缺表时不启动，提示在项目根运行 `steamai models --init`。缺表不是 Fresh，也不是快照损坏。`steamai models` 只读查看；`--init` 只在缺表且名单可用时为 Commander 和每名登记成员建立 `sonnet/default`，已有表不覆盖。框架更新不代建、不覆表。STeamAI 不回退到机器档位，不读取、写入或删除旧机器模型文件，也不扫描其他 case。表不可读，或本席缺行、重复、选值非法时，报错而不猜值；别席填错不拦正常席位。
- 开成员、换班和内部标签入口都拒绝 `--tier`；`__open-member` 也拒绝 `--model`，不会忽略旧参数后继续启动。若项目固定的旧 skill 仍传这些参数，可在本机框架更新预览中按需选 `Y`；未确认不改项目指引。启动器与仍在运行的旧窗口端不能传递本次选择时，也拒绝开班。
- 短期子 agent 不逐个入表，默认继承发起席位的模型和推理强度；使用可继承的 agent，不逐个指定模型或强度。只有用户明确要求不同模型时，才向支持覆盖的原生 Agent(model=...) 传对应的 Claude 别名。第三方 agent 可自带固定模型或强度，环境也可能覆盖；不编造工具参数，不改用户配置或用自建 runner 强制继承。每位负责人每批最多 3 个且不嵌套；维护/live 验收按独立预算选档。

### Commander 启动与恢复

`--add-dir` 只表达文件访问范围，不用于切换成员身份或加载兄弟目录规则。Fresh Commander 仍从目标 case cwd 启动；建表前暂用 `sonnet/default`，`claude --model sonnet "/steamai" --add-dir <CANONICAL_SOURCE>` 会从 added directory 发现 `.claude/skills/steamai/SKILL.md`，且 positional `/steamai` 必须位于 variadic `--add-dir` 之前；current case 按项目表中 `Commander` 行的启动值开新上下文，不加入 mutable source clone。通常调用 `/steamai`；项目 skill 与合同这组未通过核对时，改发普通接班提示，不调用该 skill。各入口用 `--append-system-prompt` 提供角色导航，以及启动时查到、需要 Commander 处理的问题清单和说明文件超出字符预算时的提醒（只有相对路径、成员名、数字和固定文字）。Commander（包括 `-c` / `-r`）在接班、压缩、成员交卷或准备等待，或与单一成员或用户就同一处连续多轮、答完一轮时，按导航读项目 `.steamai-vnext/CLAUDE.md` 的协作章程和交接；日常派工段在本项目 `.claude/skills/steamai/SKILL.md`，不依赖旧聊天中的 skill 简介已刷新。成员从自己的 `./CLAUDE.md` 找当前任务，从 `../../CLAUDE.md` 找共享章程。上下文压缩后按这句定位，不假设已调用的 skill 正文还在，不重新发送 `/steamai`。Go 不注入分工细则或子 agent 上限，不改旧项目的规则；唯一例外是成员提示末尾一句「回报用跨会话消息发给收件人，只输出在本终端不算回报」——成员只打印在自己终端时没有任何人收得到，这一句不随项目规则版本变化。已有项目交互启动（含 `-r` / `-c`）先做本地比较，有差异才问是否更新；确认绑定刚展示的这份预览，核验成功后按原入口打开。默认回车、非交互输入或成员仍占用时不更换框架。`steamai upgrade` 仍可单独手动预览、确认；`steamai check` 仅核验当前内容，二者都不启动会话。项目共享规则已位于成员启动目录的父层级。

项目识别只在认不出框架时拒绝：`.steamai-vnext/` 或 `pack-snapshot/snapshot.yml` 缺失、不是普通目录和文件，或内容不是本版认得的 snapshot；以及留着 `.upgrade-pending`（上次更新未收尾）。识别通过后，模型表还须提供本席的有效启动值；其余框架检查结果不拦 Commander。固定包内容、项目 skill 与合同同记录不一致，框架目录或文件缺失，项目说明的身份行、Case 边界、名单表或成员目录有问题，以及 active 成员超过上限，都作为清单打印在控制台并写入本次 `--append-system-prompt`，由 Commander 处理；有清单时不比较也不应用框架更新。learning、评测与 `steamai check` 仍按完全核对判定，`steamai check` 列出每一条、全部解决才显示项目框架完整。名单表读不出或人数不可靠时成员启动被拒绝并说明是哪一行；成员工作区里的文件和链接不参与任何核对。STeamAI 不修复、不迁移、不删除这些内容。

说明文件预算：Claude Code 在每个相关会话启动时全文加载主档和该成员的任务文件。主档预算 24000 字符、成员任务文件 10000 字符（不含 BOM），`steamai check` 始终报出一行实量；超出只提醒——Commander 启动时写进本次系统提示并打印，开成员时提醒 Commander，成员会话启动时只提醒它自己的任务文件——不拦启动，也不让框架更新、learning 与评测的完全核对不通过。Commander 可从项目根运行 `steamai __archive-handoff`：把主档「## Commander 交接」段的现有正文逐字写进 `.steamai-vnext/archive/CLAUDE-交接归档-<时间>.md`（先写好归档件并回读核对，再确认主档自读取后没被改动，最后同卷原子替换；主档正被别的进程读取时最多等 2 秒），该段只留一行归档指针。它只搬文件、不判断内容，也不另留全文备份。交接段没有正文或只剩指针时，提示无需归档，正常退出且不写文件。找不到唯一的交接段、交接正文里有没闭合的代码块（分不清段到哪里结束）、归档期间主档被改动或一直被占用时，如实报错且主档字节不变；同一秒内已有同名归档件时换名，不覆盖旧归档。由 STeamAI 启动的正式成员会话内执行被拒绝（成员目录里用户自己开的普通会话不带成员标记，不在此列）。STeamAI 不提供指纹对账、进度面板或常驻进程登记：`__handoff-ready` 在回执后量出的那一行实量，供 Commander 对照任务文件此后有没有再改，不另建对账记录；会话是否在运行看 `claude agents --json`，断点看任务文件的断点段。

从原项目根运行 `steamai -r` / `--resume` 打开 `claude --resume` 原生历史选择器；`steamai -c` / `--continue` 用 `claude --continue` 接最近一次对话，两组开关均不接额外参数。它们沿用普通 Commander 的 cwd、单实例保护和本项目当前的 Commander 启动值，不发送 `/steamai` 或其它用户消息。两个历史入口额外传 `--system-prompt-snapshot off`：保留原聊天，由 Claude 使用本次传入的角色导航，而不是复用旧对话的首轮系统提示。此开关要求本机 CLI 支持（`claude --help` 可查）；无参新会话和新启动的成员不改变默认快照行为。Fresh 仍加 `--add-dir <CANONICAL_SOURCE>`，current 不加，认不出项目的目录拒绝（见上）。历史属于原生 Claude 配置域，可能包含同目录的普通对话；STeamAI 不扫描、汇总或保存会话列表。无参 `steamai` 在已建项目开新上下文，不继承旧聊天；只有这条启动路径额外提示按项目 skill 的换班段接手，不把 Fresh、`-c` 或 `-r` 说成换新，也不假设一定有完整交接。主动换班先对旧 Commander 说「交接到新会话」，等它确认把尚在上下文的关键信息写入项目后，直接关闭、从原目录重新运行；不必 `/exit` 或 `/clear`。未交接就关闭时，只能按已保存的状态恢复。写什么、读什么由项目内的 skill 和 case 说明约定；原生入口不保存或拼接聊天。Windows 启动器与直属 Commander 共同持有 Commander 单实例锁；工具子进程不继承，直属 Commander 退出即释放，成员会话不持有它。旧版遗留锁不能靠删文件解除，也不按进程名批量结束或强开第二个写者。不要选其它项目或成员的记录；无参 `steamai`、`-r`、`-c` 都不能从 `.steamai-vnext` 内启动 Commander，框架源码目录及其子目录也不能用于开新项目。恢复成员仍按下文从 exact 成员目录操作，并重新传入 `--add-dir <CASE_ROOT>`。

每个由 STeamAI 启动的 Commander 或正式成员都有独立的 Windows Job。直属 Claude 在运行前已进入该组；会话工具不能自行脱离。直属 Claude 退出或其启动器被关闭时，Windows 清理仍在该组里的进程；不扫描父进程树，也不按进程名结束程序。会话里启动的常驻进程（保活、监听等）同样随该会话结束，换班或关窗后不会自己回来：需要的就在断点里留下重挂命令和判断存活的办法。正式成员从组外启动，有自己的 Job；原已运行的外部应用不由 STeamAI 关闭。系统服务、计划任务、其它宿主另行创建的进程不在回收范围。用户自己关闭含多个标签的整扇终端窗口时，标签仍会随窗口关闭。Job 不增加工具权限，也不是动作授权。

Windows 10 实测：旧的允许脱离版本曾留下真实 Git Bash `tail`；严格 Job 版本中，真实 Claude Code 经 Bash 读取合成日志，强制结束直属 Claude 后，同次固定句柄的 `tail.exe` 连续三次均退出（本地模拟模型响应）。另在两个不同 pack 的临时项目中，用真实 Windows 伪终端与后台 CLI/终端替身验证：关闭一个 Commander 后自己的工具退出，同目录一次重开成功；经 `__open-member` 打开的独立成员和另一项目不受影响。未在本轮重验前台成员窗口的键盘输入，也不据此推断所有外部宿主的行为。

主辅 pack 不改变上述成员模型。每个成员仍从自己的目录启动，读取自己的 `CLAUDE.md` 与父级 case 规则；辅助只是任务指定的 pinned 方法文件，不是额外配置根、第二个成员身份或新的记忆系统。新增方法和模板随后续 Fresh 固定；已有项目可按预览更新原来选定的包，但不自动补装其它包。

## 可选能力

- `ListAgents` / `SendMessage`：发现和联系可达的独立 Claude Code 会话；不是 durable、exactly-once 消息队列。Windows 原生消息 live gate 使用明确发布该能力的 Claude Code 2.1.248 或更高版本；更早或未暴露 peer address/ListAgents 的版本按“无跨会话消息”降级。当前 `ListAgents` 输出不承诺包含 cwd，因此发送方先在与目标会话相同的 Claude Code 配置域用 `claude agents --json` 取得 exact cwd→name 唯一映射，再要求该 name 在 `ListAgents` 中恰好可达；inventory 单独不能冒充可达 peer，`ListAgents` 单独也不能证明成员目录身份。发送结果还必须明确 `success:true`，并在接收方 transcript 中出现对应 incoming record，任一缺失都不能声称送达。后台自动验收若需要无人值守接收跨会话消息，必须在临时 session settings 中显式设置 `crossSessionInbound: "accept"`；产品默认不全局修改用户设置。
- 本机 peer 的一次性空闲通知是**可选项**：以当前 `SendMessage` 是否暴露 `notify_when_idle` 为准，不由消息最低版本推断。主会话可发送时一并订阅，或省略 `message` 只订阅。对已经空闲的成员，通知也可能指向此前结束的同一轮，不代表刚有新进展；空闲、退出、订阅到期都不是任务回执。它不提供定时心跳、可靠离线投递或进程重启。通知可能需用户批准才可见；不为收通知放宽权限。一次订阅不覆盖下一轮。需要合法续办且还要等结果时，可随该业务消息再次订阅；不能靠反复订阅已空闲会话判断进展。是否再提醒见项目固定 skill 的「等成员回报」。
- Agent view / `claude agents --json --all`：查看当前可观察的交互式或后台 session；`--cwd` 只限定后台列表，不能据此假定过滤全部 foreground session，发送方仍须核对每条 row 的 exact `cwd`。普通 foreground session 不保证一定出现在 Agent view；未观察到只能标记 `unknown`，不能推断 offline/completed。它只为上述即时发送提供临时身份交叉核对，不持久化为 session registry。row 的 `status` 取 `busy`、`shell`、`idle` 或 `waiting`；`waiting` 表示该会话停下来等人处理（`waitingFor` 如 `permission prompt`、`input needed`、`dialog open`），不是没进度：提醒用户去那个会话处理，不据此催办或判失败。该版本的 row 没有 `status` 这一项时只能记 `unknown`，按项目 skill 定向问一次，不推断。
- `claude logs <id>`：查看后台成员最近终端输出；`claude attach <id>`：进入后台 session 并直接纠偏；`claude respawn <id>`、`claude --resume <session-id>`：恢复已有独立 session。resume 时必须重新传入当前 case 的 `--add-dir <CASE_ROOT>`，不能假定 launch-only access flag 自动恢复。只有用户直接输入或同一 session 的明确 resume/attach input 才验证 direct correction；跨会话 `SendMessage` 不能冒充用户纠偏或授予任务变更权限。同一 member cwd 若观察到两个可写 session，agent 任务改写必须 hold，等待用户直接选择。
- `claude --bg`：用户不需持续观察时的可选后台模式，不是默认。
- tactical subagent：正式成员内部的窄任务，不成为 durable member。

## 外部专业工具接入（按路线启用）

- 专业目标工具默认在 exact 成员目录注册 local-scope MCP（同一 Claude 配置域、固定版本、经用户逐项批准）。跨项目共用的 Windows 桌面能力有一个明确例外：用户批准具体包、版本、工具白名单和配置域后，可通过 Claude Code 原生 `claude mcp add --scope user` 注册，供该配置域所有项目使用；不由 Fresh 或启动器暗中安装/注册。基础入口见 `common/tooling/windows-desktop-mcp.md`。`--add-dir` 不会带入 MCP 配置，不能拿它替代 scope 选择。`steamai.exe` 不因此获得配置管理职责，Windows 正式路径也不新增 PowerShell、`.cmd` 或 `.bat` 包装。
- 非 MCP 形态的专业工具（Python 库、官方 CLI 等）以固定版本的 pack integration 说明接入：使用方在获准环境自行安装/调用，工具调用是任务里的显式动作；STeamAI 不代装、不托管进程、不维护工具配置管理器。
- pack 工具按具体用途接纳：新工具须先证明上游/native 能力不足，限定输入/输出、无后台常驻、显式调用，并作为 pack 明示入口进入 case；工具脚本不进入 learningTargets。继续禁止通用运行器、adapter host 或第二套执行控制面。
- local scope 只决定工具在该目录会话中加载，不是文件或网络隔离；具体动作仍受工具权限、针对该动作的用户确认与 case 授权约束。
- pack 固定的是方法材料与接入合同，不是运行环境；实际工具、provider 与目标身份须在执行前核对并记录到 evidence，自检通过不能代替真实连接成功。
- 上游工具的证据标识（如 REA `evidence_id`）只在单一 MCP 连接内有效；跨会话/成员只交接完整导出产物。
- 外部自带 agent 团队（如 Strix）不是 durable member，也不是 tactical subagent；未通过有界外部执行资格验收（范围、停止、费用、纠偏、产物、模型六项）前不自主运行。
- 降级规则不变：外部工具缺失或版本不符时如实报告具体缺口；不得回退旧 Go control plane，也不以较弱流程冒充同等交付。

## 降级

- 无跨会话消息：Commander 给出定向消息，用户在目标成员终端输入；成员目录与研究文件仍是共享面。
- 无后台 session：始终使用可见前台会话。
- 原会话不可恢复：说明哪些历史找不到；确认无另一写者后，才明确从同一成员目录以 `--new-session` 开新会话，按最新任务和产物接续。不得把新对话当成已恢复，也不重放结果未知的操作；恢复失败本身不触发这条路。
- 无 Agent Team experimental 功能：不受影响；vNext 不依赖 teammate task list。
- 原生能力缺失时不得回退旧 Go control plane、外部 kit、PowerShell、`.cmd` 或 `.bat` runtime；Windows 原生 `steamai.exe` 只承担已声明的安装、确定性文件操作与可见会话启动边界。

## 验收入口

自动 capability/context/file-access probe 和真实独立 session live acceptance 的命令、场景与通过标准见 `vnext/acceptance.md`。自动 probe 不能证明用户直接观察/纠偏或成员直连，live acceptance 也不能替代可重复的 context/file-access 合同。

## 非承诺

- 不保证消息顺序、永久离线投递或 exactly-once；
- 不把 session ID、session name、PID 或 endpoint 当成员身份或授权；
- 不保证长期无人值守运行；
- 会话 Job 只覆盖该会话的普通子孙进程，不承诺收走所有外部服务；STeamAI 不因会话退出连带结束成员会话或已在运行的外部应用；
- case 说明里的交接短段只是导航：新上下文不自动带上旧聊天，没落到项目里的决定不保证接得上；原生历史仍由 Claude Code 管理，短段也不是授权或验收证明；
- 不解析 Claude Code transcript 内部 JSONL 作为产品数据库。
