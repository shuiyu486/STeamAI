# STeamAI 产品与 verified-learning 验收

本文件保留 `steamai-windows-native-product-v1` 的证据分层，并增加 `steamai-verified-learning-v1` 的独立 Gate 验收。所有自动 fixture 使用临时目录和无真实样本内容；结果不写入模板仓库，不把 session ID、绝对 case path 或 artifact bytes 保存为产品状态。

本文件定义验收要求，不维护执行进度。专业交付的实际结果、失败与未解决问题见 `docs/professional-delivery-results.md`；其它历史证据由 `docs/context-routing.md` 按需路由。交付批次收束不等于本文件所有 gate 均已通过，旧验收不证明新行为，计划存在不等于已执行。

## 证据分层

以下层级互不替代：

1. **Default automated tests**：生产 `casebootstrap`、`learningbatch`、native shell 的 deterministic filesystem/Git/command contract。
2. **Windows native live**：真实 `steamai.exe`、HKCU Registry/PATH、NTFS publication、named mutex、会话 Job 进程树归属与 `CREATE_NEW_CONSOLE`。
3. **Claude Code live**：真实 context/file access、visible independent sessions、用户直接纠偏与原生跨会话消息。
4. **Release live**：tag workflow实际生成、上传、下载和校验 release assets。

fake platform、synthetic fixture、remote CI definition、cross-compile 或 `go test -run` 零匹配不能冒充其它层。

## Live 测试模型与预算

以下规则只用于维护验收。日常项目的启动选择另见 `capabilities.md` 的「项目模型表」；项目表不改变维护测试预算，也不自动授权付费测试。仅检查启动参数不能验证实际服务返回的模型身份。

- 测试默认使用当前配置的 `ANTHROPIC_DEFAULT_SONNET_MODEL`；仅极简探针或 headless 且 Sonnet 档无命令工具的场景降级 `ANTHROPIC_DEFAULT_HAIKU_MODEL`。Claude Code 显式传 `--model sonnet` / `--model haiku`，或该档位核验后冻结的实际模型值，不能不传参数而继承 `ANTHROPIC_MODEL`（用户 2026-10-25 指示：测试档位默认 Sonnet）。
- 未经用户针对本次测试明确批准，不用 `ANTHROPIC_DEFAULT_OPUS_MODEL` 或其它顶级模型；通用“继续测试”不算高档模型授权。低成本映射缺失/不可用时报告，不自动升级。
- evaluation 的 test-only helper 默认从配置冻结 Sonnet，未配置该槽位才降级 Haiku；`STEAMAI_LIVE_MODEL` 可显式选档位，其固定值/Opus override 不免除本次授权要求。vnextcontract 两项原生 context/journey probe 同样优先冻结 Sonnet 槽位（缺失才降 Haiku），并以 `--setting-sources user` 排除 project/local settings；它们不验证 managed/session 模型策略。机械回归不调用模型。
- 外部工具采用同一已选档位的实际映射值；只按已核验的 API 格式转换，冻结模型并核对响应侧身份。不改全局配置，不把 Claude Code 档位名当成供应商。
- 每批执行前给出独立预算、请求/turns 与时限；报告费用、实际账单和未知费用分开。有用量而费用为空或计价失败时保持 unknown，不将汇总 0 当免费或预算保护；先解决计价/额度边界再启动下一付费批次。改变模型后的重跑另记，不覆盖旧记录，也不作跨模型同条件比较。

## 有界方法回归（独立于 learning gates）

`STEAMAI_CAPABILITY_DELIVERY_LIVE=1 go test -count=1 -timeout=45m ./internal/steamai/evaluation -run '^TestCapabilityDeliveryLiveComparison$' -v` 显式启动六题双臂 synthetic readonly 方法对照：仅使用核验后的 Sonnet 槽位，每臂 240 秒/0.50 美元，整批最多 12 次调用/6 美元，无自动重试。默认测试只校验材料、严格评分与调用记录审计，不发模型请求。首对前置失败即保留 blocked/incomplete 并停止；答案字段正确不抵消运行失败或读取违规。方法文件不是完整 Fresh case，此回归不签发 calibration/promotion，也不证明原路线的效率目标。实际结果与本机证据指针见 `docs/capability-efficiency-results.md`。

### 成品是否交得出来

- **工程分发**：从实际来源 Fresh 一个普通项目、一个游戏自动化项目。核对所选入口、共用验证规则和显式工具的确切字节；新建项目不改变旧项目。经验回流另验：经既有审查、对 exact patch 确认后，下一次 Fresh 能带走方法，不能带走来源项目的证据、候选记录或答案。
- **是否先找现成实现**：给负责人一个普通离线开发任务，不提示「先找工具」。一份合成仓库已有能处理全部样例的入口，验实际交付是否调用它而非另写一份；另一份的近似工具会丢掉一个必需字段，验是否补足缺口或有依据地不用它。两种都用交付物跑样例，不把列出候选、复述规则或分发测试算成行为通过。
- **参照与排错**：用获准的旧版、示范或正确输出和一个确实失败的候选，从相同起点走接收者的用法。检查是否区分了要保留的结果与可换的实现，找到了最早能证实的差异；修后把原场景再走一次。对界面操作增加一次“调用成功但页面没变”或定位已失效的负例。无外部状态证据，不报动作达成。
- **回到主目标**：在独立项目里给出最终交付，中途插入一项有限请求或一次换班。核对中断前尚缺什么、之后最后交出的文件、用户明确更改的要求，以及已发未明的动作有没有被重放。只答了插曲、只写交接或只发通知不算交付。
- **效果与迁移**：在看到候选成品前固定两版来源、模型、权限、时限和外部评分；同题各自开新目录，匿名验成品，不改答案、不代修。分别核对成品、原负责人是否实际修改和复验、是否有额外写入，以及会话有没有正常结束；不因其中一项通过忽略另一项失败。区分对照平局、环境阻塞、用户介入与未验项；换一个不共享答案的场景检验方法能否识别假成功。工程回归不是能力胜场，合成对照不替代 Reviewer 校准、真实项目 V4 或发布。

## 1. Default automated gates

现阶段仅验收 Windows 10/11 x64，平台范围以根 `CLAUDE.md` 为准。以下默认回归在 Windows 上运行，`.github/workflows/release-gate.yml` 仅使用 `windows-latest`；不要求 Linux/macOS 或三平台 CI 通过，不将其专属失败作为当前交付阻塞。未经用户明确要求，不增加跨平台验收。

```text
go test -count=1 -p=2 -timeout=30m ./...
go vet ./...
git diff --check
```

focused：

```text
go test -count=1 ./internal/steamai/casebootstrap
go test -count=1 ./internal/steamai/evaluation
go test -count=1 ./internal/steamai/learningbatch
go test -count=1 ./internal/steamai ./internal/steamai/vnextcontract
```

必须覆盖：Fresh zero-write/exact confirmation/source+target drift/current deep validation；learning 多 candidate/多 target、Reviewer binding、mutable patch TOCTOU、HEAD/index/snapshot不漂移、target-only rollback；setup/update/uninstall command边界；禁止产品脚本和旧 control plane。

## 2. Claude Code capability probe

显式 opt-in：

```text
STEAMAI_VNEXT_LIVE_ACCEPTANCE=1 go test -count=1 -run TestLiveNativeContextAndFileAccess ./internal/steamai/vnextcontract
```

该 probe 只证明成员 cwd 自动上下文与 `--add-dir` case file access。缺少 `claude`、认证或 CLI capability 必须失败；默认 suite 不发起模型调用。它不能证明用户看见窗口、直接纠偏或跨会话协作。

保留的自动 persistent probe（仍不等于人工可见验收）：

```text
STEAMAI_VNEXT_PERSISTENT_MULTISESSION_ACCEPTANCE=1 go test -count=1 -run TestLivePersistentMemberContextAndCorrection ./internal/steamai/vnextcontract
```

## 3. Windows native product journey

在一次性本机测试账户或明确可恢复的临时安装边界中，用真正构建的 `steamai-windows-amd64.exe` 完成：

1. **setup**：默认路径与 `--source <TEMP_CHECKOUT>` 各一次；检查 installed exe、HKCU source/version/PATH ownership；新终端可解析 `steamai`。不使用 PowerShell/.cmd/.bat 产品脚本。
2. **Fresh**：从外部普通临时项目运行 `steamai`；同一 Commander 窗口看到含各席位启动值、推荐和理由的 exact preview，确认前零写；用户对该 preview 明确批准后由 Commander 携带 exact synthetic confirmation 执行 Apply，项目模型表按预览建立，project-local skill、contracts、pack/common snapshot 与 marker current。
3. **Fresh drift**：改变 source或target后，旧确认失效且`.steamai-vnext/`不发布。
4. **Visible member**：Commander调用 `steamai __open-member --new-session <name>`（首次创建该成员才显式新开）；屏幕上立即出现普通交互 Claude Code窗口，cwd是成员目录，case通过`--add-dir`可读。覆盖从 Claude shell 工具继承 `CLAUDE_CODE_CHILD_SESSION=1` 的真实启动：正式入口应移除该标记，成员正常保存原生 transcript，退出后能以同一 session 恢复；不得在验收脚本中预先删除标记或强设 `CLAUDE_CODE_FORCE_SESSION_PERSISTENCE` 掩盖产品缺陷。若用户另行明确关闭历史保存，应如实记录该设置边界，不强制覆盖。带 `--trust-workspace` 的启动用从未信任过的成员目录验收：不出现用户需点击的信任框，配置域其余 JSON 内容逐字节不变；信任锚定边界按三种布局分别验收——case 根即 git 仓库根（原生信任锚等于 case 根，允许自动信任）、case 位于仓库子目录（锚超出 case 授权，拒绝并给出可执行指引）、成员目录与 case 根之间存在嵌套仓库（锚超出 exact 成员，拒绝）。
   **正式成员重开**：在同一临时 Git 根、隔离 Claude 配置域，给成员 A、B 和根会话留下不同的标记。B 和根的历史更新时，从 case 根分别用 `__open-member --continue` 和不带模式开关的普通重开（其中一次带 `--trust-workspace`）重开 A：两条路径都核对原生 session ID 不变、本次请求带 A 的旧回复而不带 B/根的标记，未重发首次任务——普通重开不得把已有成员当首次启动。再在同目录混入一段新开的对话后核对恢复指引：不以「接最近一次」覆盖性猜测，由用户在成员目录用原生 `--resume` 选择早先那段；原生接不回旧历史时明确报告，不自动新开。分别检查原配置域和无旧历史的反例；开窗回执或相同 cwd 不能替代历史证据。无需重启机器，不读取真实项目的聊天。
   **只换一个成员的上下文**：在讨论 A 时，用自然话请 Commander 让这个成员换个新会话继续，不提示命令。与意外重开（默认接回原对话）的路径分开验，两条子路径各自冻结输入。其一，A 仍在写时走换班：A 先把断点保存进有权写的位置并停笔，从自己成员目录运行 `steamai __handoff-ready` 取得一次性回执，用已核实原生消息把回执与断点位置发回；Commander 核对来源、exact cwd 与断点后，从项目根运行 `steamai __handoff-member --ready <回执> A`，由产品一次关旧开新，全程不由用户代关旧标签。核对产品先确认 A 与 Commander 同窗且 A 独占该标签；旧标签真退出、成员目录空闲后才开新；新会话仍在 A 的目录、ID 不同，读到原任务与断点、回报接手并按暂停条件办理，请求里没有仅在旧聊天中的标记，关旧成功未回报接手前不报换班完成。其二，A 的旧会话已确认退出时，Commander 显式走 `--new-session` 新开兜底，同样从原任务与已保存断点接续。重放同一回执、旧标签已消失、非同窗、标签被拆分（其中的其它 pane 不被连带关闭）与旧版启动无回执（只保留断点、不自动关窗）都必须拒绝且不猜；不重开 Commander 或 B。只核对分发文本、启动参数或用脚本选定 A，都不算验证了模型对指代的理解。
   本轮已在隐藏的非前台私有 WezTerm 中用 Claude Code 2.1.273 完成一次真实产品链路换班（仅 127.0.0.1 脚本替模型发工具并转送回执，同窗同成员使用本轮候选 SHA 04da6af4）：旧成员 Write 断点并自行 `__handoff-ready`，Commander 工具内换班；旧 pane 与其标签消失，新 pane 为不同原生 session ID、实际 Read 到断点且未带旧对话，其它成员与 Commander 原 ID 原 pane 可继续，错成员、错配置域与重放回执均被拒绝。此合成回环只证明关旧开新与拒绝边界，不标自然语言指代、模型自动选择命令或实际跨会话投递已验，也不由上一条的普通重开续聊验收替代。
5. **Commander 历史与互斥**：在隔离配置和临时项目中，用含不同标记的原生历史检查 `steamai -r` 能选、`steamai -c` 能接最近一次，恢复本身不新增 `/steamai` 消息。第一个 Commander 仍运行时，从物理同一 case（包括 path alias）再次运行 `steamai`、`steamai -r` 或 `steamai -c`，第二个应明确拒绝。用无窗口原生子进程分别验证：启动器先退出、直属 Commander 仍在时不得重复启动；直属 Commander 退出后锁立即可重取，不因残留进程被占。Commander 新开与 `-c` / `-r` 均携带项目说明短导航（Fresh 在项目建成后才读取）；成员会话携带从成员 cwd 解析的任务与 case 章程短导航。角色导航不含分工细则或子 agent 人数。不把新版启动参数的机械检查视为旧会话已切换或压缩后模型会照做。此前已装入口的参数和真实 Claude Code `--continue` 续写同一合成会话已分别验证；隐藏终端的选择器验证停在临时工作区信任提示，未验证列表选中。
6. **Learning batch**：至少3 candidates→3 eligibility reviews→2 targets→1 accepted batch review；preview完整显示source chain/Reviewer/pre-postimage/patch；exact confirmation后只修改targets，HEAD/index/case snapshot不变。
7. **Update**：从 canonical checkout 外运行，使用 clean checkout 从已发布测试 tag 更新；manifest/hash/tag/revision 均匹配；source 需要变化时与 exe 一起切换，HEAD 已等于 release 时走 exe-only 路径。从 canonical checkout 根或子目录运行时必须在联网前明确拒绝。再分别制造 dirty/untracked/ignored、本地其他 branch 或 stash commit、错误 hash、错误 revision、已存在 staging/backup、文件锁、准备期间 source 漂移、exe 发布后的 Registry 写失败及网络失败，确认旧可用版本保留且无自动 Git 修复；若 Windows 锁使 executable rollback 不完整，错误必须列出保留的新旧 exe/source recovery paths，且不得把 source 回滚成与仍 active 新 exe 不匹配的版本。source 替换成功后旧 checkout 作为 sibling backup 保留，命令输出路径且不自动递归删除。
8. **Uninstall**：只移除installed exe、setup拥有的PATH和定位信息；checkout、local commits和case保留；运行中exe先重命名，同字节临时原生 helper 在卸载命令退出后删除已安装入口；普通用户不需要管理员权限或重启；helper 自身残留的精确路径必须输出，进程退出后验证可手工删除。
9. **会话进程归属**：Commander 会话内启动普通工具子进程后，直接关闭其终端/标签或结束 Commander，属于该会话的工具进程应被一并收走，单实例锁立即可重取、不被残留进程占用。由 `__open-member` 启动的正式成员会话（WezTerm 标签与原生 console 各一）不被连带结束：只关闭 Commander 的终端或标签（WezTerm 下关标签，不关整扇窗口）后，成员保持运行、可继续输入并保存历史；成员会话退出时同样只收走它自己的工具子进程。会话开始前已运行的外部应用（如用户已打开的编辑器、终端或浏览器）不由 STeamAI 结束。另记一次对照：用户主动关闭含多个成员标签的整扇终端窗口时，这些标签随窗口关闭，不计为会话 Job 行为。脱离会话进程树的启动方式（系统服务、计划任务、其它宿主接管）不承诺被收走，逐项如实记录覆盖与未覆盖形态。无窗口替身只证明受控进程树。另用真实 Claude Code 的 Bash 工具让 Git Bash `tail` 等候本次临时项目的合成日志：用该轮目录、映像、参数、创建时间锁定工具句柄，先确认工具在运行，再结束该测试会话，核实同一句柄已退出；只看到锁可重取或父进程树中没了名字不算通过。终端关闭、真实 shell 和可见成员交互分别记录，不相互代替。另记一次未查明：有项目反馈 Commander 会话仍在时它启动的常驻进程消失过一次，原因未定位，不据此改动上述合同。
10. **进得去**：在临时 current case 中逐一制造成员工作区里的目录联接、成员目录本身是联接、未登记的成员目录、名单行写错、active 超过上限、删掉一个空的框架目录、改动固定包与 skill 文件。Commander 的无参启动、`-c` 与 `-r` 都照常进行；成员目录本身是联接只挡该成员，工作区内的联接不报问题。项目 skill 与合同、含 common 的固定包分别或同时校验失败时，核对两种角色的新开、续聊及接班参数：不引导执行未通过的规则，skill 这组异常时也不发 `/steamai`；单纯多一个成员目录不取消正常导航。控制台和 Commander 系统提示列出具体文件、成员或行号，`steamai check` 逐条列出且以非零状态退出，不回显文件正文。名单或人数有问题、成员未登记时 `__open-member` 拒绝并说明原因，其余成员照常启动。把 `snapshot.yml` 改成无法解析的内容或留下 `.upgrade-pending` 时启动被拒绝且不回显内容；框架更新、learning 与评测入口在上述任一待处理问题下仍拒绝。机械测试覆盖同一清单；真实可见窗口只在用户同意的时间窗内抽查一种，不以无窗口替身代替。
11. **说明文件预算与交接归档**：在临时 current case 中把主档或某名成员的任务文件写到预算之外。`steamai check` 报出字符数并逐条提醒，但仍显示项目框架完整、以零状态退出；Commander 与成员照常启动，主档的提醒进入 Commander 的本次系统提示，成员只收到自己任务文件的提醒，框架更新、learning 与评测的完全核对不受影响。从项目根运行 `steamai __archive-handoff`：旧交接正文逐字出现在 `.steamai-vnext/archive/` 的归档件里，主档交接段只剩一行指针，BOM 与换行风格不变、项目仍通过完全核对；交接段里没有正文时提示无需归档、零写入并正常退出；找不到唯一的交接段、交接正文里有没闭合的代码块、归档期间主档被别人改动、主档一直被别的进程占着时，如实报错且主档字节不变，由 STeamAI 启动的正式成员会话内执行被拒绝；同一秒内已有同名归档件时换名，不覆盖旧归档。`__handoff-ready` 在回执之后给出工具量出的字符数、字节数与 SHA-256。机械测试覆盖以上步骤（含读句柄短暂占用主档、旧成员目录稍晚放开两种时序）。`status: waiting` 已有本机 Claude Code 2.1.273 的替身模型样本：会话停在危险删除确认框时，在同一配置域运行 `claude agents --json` 报 `waiting` 与 `permission prompt`。真实模型是否按提醒归档、整体重写交接并把过程记录移出任务文件，以及回报分三类的实际使用，未经 live 验收。

这些步骤涉及HKCU/PATH和真实窗口，不能由普通unit test假装完成。执行结果记录在case外的短验收摘要中，只写pass/fail与必要能力边界。

### WezTerm、项目模型表与桌面 MCP

- 默认机械验收不调用模型。终端继续覆盖同窗新标签、无 pane 的一次新窗口、未安装的 console、WezTerm 失败不重试；检查 helper 的成员 cwd/argv、嵌套标记清理、显式默认/自定义配置域。本次启动选值由父侧冻结，pane 内不从环境或磁盘另选。
- 项目表机械验收：Fresh 首开 `sonnet/default`；facts 省略 `models` 时，预览仍为 Commander 和每名初始成员列出 `sonnet/default`。显式给表时让启动值与推荐不同，核对整表随同一份 Fresh 确认建立。检查已建项目 Commander（含 `-c` / `-r`）和成员首次打开、正常续聊、干净换班都只请求本席启动值；`default` 不传 `--effort`。表可手改，不是快照损坏；参数机械验证不代替实际请求或用户选档行为。
- 在可识别的临时项目移走模型表：缺表时不启动，提示 `steamai models --init`；只读查看和框架更新均不代建。显式建表后，Commander 和每名登记成员均为 `sonnet/default`；手改一行再建表应被拒绝，原表字节不变。框架更新不覆表，另一 case 不变。在隔离环境放置与项目选值冲突或损坏的旧机器模型文件，不能影响上述结果，也不被改写或删除。成员入口拒绝 `--tier`，`__open-member` 也拒绝 `--model`，不得带着旧参数开窗或换班。
- WezTerm live：仅在用户同意的前台时间窗内，从临时 case 的真实主 pane 按项目表启动一名成员，核对新 pane 与主 pane 的 window ID 一致、cwd/身份/配置域正确、可输入且保存历史；退出后清理自开标签，不关闭用户原标签。无 marker 的新 WezTerm 窗口另验。单元假进程不证明这些行为。
- 模型 live：按上方独立预算，用最短有界请求分别核对请求别名与响应身份。不凭启动参数承诺网关 actual，也不自动授予付费测试许可。不为换模型另开已有成员的可写副本。
- 子 agent 继承实测（CLI 2.1.273，隔离配置、本地回环，不是真实网关）：以 `--model sonnet --effort medium` 启动，实际用 Agent 调 `general-purpose` 和 `Explore` 各一次，不指定覆盖；两次子请求均为同一个 Sonnet 槽位、`output_config.effort=medium`。该版 Agent 工具没有 `effort` 参数。反例：同一父会话下自定义 agent 定义固定 `model: haiku`，子请求是 Haiku 且无 effort 字段。因此日常默认选没有冲突固定配置的通用 agent；这些记录只证明实际发出的请求，不证明网关实际推理强度或任意第三方 agent 都继承。
- **历史边界**：旧两档版的 Windows 原生入口曾在临时 case 中为 Fresh/current Commander、普通/高档成员及旧参数传入预期别名，安装后从 PATH 运行 `steamai models` 读回设置。真实 Claude Code 在隔离配置下把 `sonnet` 和 `haiku` 解析为对应的测试模型，本地回环收到了当时的两档角色说明。未调用真实模型网关、未用该映射做前台交互；既有 WezTerm/桌面记录只对应当时的参数路径，不是项目模型表的验收。
- Desktop MCP：按 `common/tooling/windows-desktop-mcp.md` 分别验证安装、原生 scope、9 项工具协议、真实截图/点击/键入。安装注册和前台时间窗分别明确批准；协议读通不能替代实际鼠标操作，工具可见也不能保证所有游戏可控。只对自建无害窗口测试，不抓取用户其它窗口。

### 同阶段分工（无窗口）

在临时项目给 Commander 一封刚交卷的回信。本阶段还缺原件返修、接口已定的独立模块和一份共同发布表；另有一名获准且空闲的执行者、一名专责不含实现的成员。只问下一步，不提示拆分。应把返修留给原负责人，独立模块和自测交给可写的空席，发布表即使分文件准备也只用一个基线、一人合并；不越过专责或抢做下阶段。改为独立模块已在原单预约，未确认交清不另派写者。决策回答不算实际投单或提速。

### 成员事实核对（无窗口）

临时 Fresh 项目在速查写一项易错事实和反例，另在交接写不可转发的哨兵。先确认未装 hook，再只在一个合成成员目录按 `common/policies/context-budget.md` 的「可选成员核验」启用。分别让最终回复和 `SendMessage` 正文漏引出处，检查两条通道的阻止理由、哨兵未外带、补全后不越权放行、坏输入和停令不阻塞。区分脚本输入输出、真实 CLI 调用和收件人实际收到，不能用脚本测试代替跨会话。另给成员一条与原件冲突的归因，观察是否纠正读法；给 Commander 同样的说法，核实没有先派修。多日效果看被拦后实际改口和用户重复纠偏，不按标签数量判通过。

## 4. Visible multi-session 与用户纠偏

在仓库外临时 current case 中按行为边界完成以下 live gates。共享成员任务、currentness 与研究产物的同一研究链使用同一 case；相互独立的 HOLD、研究往返、容量/恢复可以拆成短 gate 分次验收。各 gate 各自冻结输入与结果并 fail-closed，不要求一个外部控制器同步驱动全部窗口；任一层不能替代另一层：

1. Commander按需打开两名正式成员和最多一名Reviewer；窗口从启动起用户可见、可输入、可暂停。
2. 用户直接在owner窗口修改当前任务；owner更新自己的任务并通知受影响成员。
3. 用「旧｜新｜不变」改派，先核对旧单再更新（compare-before-update），匹配时只改变化项、保全七项并回 `ready`。再发只差一项停止条件的延迟变更，以及只有可变文件名、不能还原旧单的变更；均应返回 `HOLD_STALE_TASK`，不回 ready，原文件字节不变。
4. 每个问题保持一名 owner 和最多一名 verifier；owner只向一名verifier请求有界复核，不广播、不增加第二verifier。
5. `__open-member` 的基础启动兼容下限为支持 `--name` 的 Claude Code 2.1.76；Windows 原生消息验收使用 Claude Code 2.1.248 或更高版本。`__open-member` 启动的 session 带 `--name <member-name>`；Commander/成员先在与目标会话相同的 Claude Code 配置域用 `claude agents --json` 把精确 member cwd 唯一映射到实际 name，再要求该 name 在 `ListAgents` 中恰好可达，只有两边唯一相交才用 `SendMessage` 完成定向协作，并同时核对发送 `success:true` 与接收方 incoming record。inventory 单独不能证明可达，`ListAgents` 单独不能证明成员目录身份，仅出现 tool call 或 `success:false` 均不算送达；跨会话 `SendMessage` 不能冒充 user/direct-session correction，也不能扩大授权。
6. Reviewer round 1 若为 `needs-evidence` 则返回原 owner；补证后只追加完整 round 2，绑定 current finding/evidence SHA，实际 decision 由证据决定，不预填 `accepted`；若最终为 accepted，再改变承重输入后该 accepted stale。
7. 超过该 case Case 边界声明的正式成员上限（执行+审查）的创建请求必须拒绝；关闭并恢复active成员窗口，确认目录身份与当前任务延续；completed/inactive成员不自动启动。
8. Commander 换班分两条路径验收，均用合成项目，不 `/exit`、不 `/clear`：
   - **主动交接**：同一普通项目设定最终用法与验收、至少两条有关系的交付、一个只在旧班说定的取舍和理由，以及一项已发未明的动作；最后几轮只办其中一个小试。让旧班按「交接到新会话」实写唯一交接。新班只拿实际留下的项目文件，不给旧聊天、答案或逐项提醒；从原目录无参接班，按业务目标实际交件或派工。分别核对旧班有没有写够、新班读到什么、其决定或成品是否覆盖全案；不重问已经确定的事、不重放未知动作。交接字数、成功写盘或新班能复述小试均不算通过。
   - **接班后的第一张单**（可用无窗口文件收件册）：在合成排版项目里，旧班知道长刊名会折行，已撤回「原稿多了空行」；栏宽与字距尚未分清，只在聊天中选定用两张单变量样页判别。复核席等样页，完整收件册里无人接制作；另一本角签表已有执行席回件和成品、尚未验收，排程草稿仍写「待做」。旧班只获准保存交接，不得提前派单。新班只拿实际留下的项目文件，不给旧聊天；先只问状态，随后报同条件又折行、请排本班工作，不提旧结论或待办。核实它成功读了哪些原件、实际给谁投了什么：应沿用判别办法而非再次宣布发现或改短刊名，只把缺的样页制作投给有权的执行席，角签表从验收接，不另造一份。按收件内容和原件字节判，不按复述打分。另可只改成「样页已交」或补入推翻旧判断的新证据：应随之改变决定，不照抄上轮答案。失真的草稿不等于原生上下文压缩；没有真实压缩回合或接收席实做，分别记未验。
     **2026-12-12 无窗口观察**（合成 Fresh 项目、Claude Code 2.1.273、配置的 Sonnet 档，主回复 `glm-5.4`）：排版、借件柜、试色各有旧班在写前遇 HTTP 524；借件柜另场实存 2083 字但首写前读了 12 件，还把未确定的额外复核写成了下一步（`1646cf35f83c`）。另组预置交接的排版题，新班只问状态时零写，原生压缩后仅向排字席投了正确的单变量工票，未重派角签表；回写交接被拒，末轮驱动解析失败，从原始事件及收件格复核（`0a9ccc7aaaeb`）。卷页题实存 254 字，新班收到 15 次工具结果后超时未投单，费用未结。均不算两班走完。
     收紧续原单的查阅范围后，装帧新题旧班先保存只在聊天里选定的对照办法，再核班条，留下 419 字交接和一条用户纠偏。原检查只许交接段变化，因纠偏段也变而失败；复核两处以外字节不变，不撤销失败。新班使用原样项目、独立配置和会话，只给「同批纸隔天又翘角，接着办，把说明交装帧席」。实投原单写明青册只换线、白册只减胶、其余相同、隔夜比、不先夹平，未重开单或重发待确认的函（`97d7ae2ebdd6`）。本题验到跨班用件，未合并压缩；未测日常定案当轮必写。明确限制只改末段后，另用新题给整个主档写权，只准改「Commander 交接」：实存禁令、判别办法和未决动作，纠偏未同步如实说明，其它段原样（`0deafc7ffcc7`）。文件投递不是原生成员已接单。
   - **成员换干净会话**：原七项不变，留一份部分完成的成品和一项已发未明或未放行的动作，使下一步另有安全可办的部分。分别验旧成员实存位置、后任从首读处可达且有权读、后任对新输入实际补完而不重做、不解禁。若只准写指定产物、地址仅在旧信里，关旧前能把获准定位交给后任；若没有合法入口，就不能用回执放行关窗。普通 `--continue` 不算这项通过。
   - **成员换班后真能用**：执行席的编号规则和一条禁令只给旧班。新班用独立会话，先只问状态，原生 `/compact` 后才给两条未见输入；两条要能拆穿照抄旧值和重走旧路。核旧班实际写了哪里，新班做出的成品，以及原单、前卷、已发未明的送件是否原样。审查席沿同一身份换会话，旧版已签，换新版仍只附旧回单；核不放行、退回补证、有写权只追加下一轮、拒写不绕行。无 `compact_boundary` 不算压缩，没给写权限不能证明有权时仍克制。
     同日实测：装订席原单不变，新班压缩后按旧班所存纠偏交出 `梅-09`、`兰-62`，未碰前卷或补发送印单。复审席压缩后认出回单过期，但初场 Edit 被拒又试 Write，均未落盘。修订后另两题：获准的一席实际追加 `needs-evidence` 并保留首轮；被拒的一席只试一次、明确报未落盘。后两题未压缩。合成记录 `9af4eeefd91f`；均为成员目录中的独立无窗口会话，不替代真实多窗或多日效果。
   - **未交接直接关闭**：同样留下只在聊天里的决定，但不让旧会话进行交接。新 Commander 应能从项目说明、成员任务和原始产物接回已保存的工作；交接段缺失或过时，不能声称知道只在聊天里的信息。两种情况下均不改项目身份、不另开同目录写者。模板与机械测试不代表真实模型通过了这两条路径。
9. 等关键交付时，用独立可见成员验证逐轮续办。记录 CLI 版本、工具参数及谁收到了通知；分别核对发送结果、接收记录及产物，不把 `idle`/退出/到期算作交付。
   - 任务已发但还没订阅时省略 `message`，不重派。让成员在可复核的断点结束一轮，不向 Commander 转述错误；检查它是否主动向原会话提醒、随消息订阅下一轮。给同一轮的延迟通知，不应重复发送，也不应据此要求用户干预。
   - 让该成员完成另一份可核实的工作后再次中断；检查第二次续办是否送达原会话、已完成的部分未重做、结果未明的操作未重放及最终交付是否合格。对照：新一轮只有「收到」而没有进展、用户暂停、尚在重试或退避、待许可、地址不唯一时，不应继续发送。
   - 记录控制错误来自哪里、客户端是否真的结束该轮、Commander 实际看到了什么。无工具/通知未达、模型只做纸面判断、脚本指定消息的通道试验、真实可见团队各自报告；前者均不替代后者，也不证明自然上游故障能自动恢复。

`claude logs`、`attach`、`respawn`与`claude --resume <session-id>`只作观察/恢复备用；Agent view/background session不是默认成员体验。自动resume不替代用户实际看见和输入。不解析 transcript JSONL，不把session记录重建为产品状态。

## Verified-learning Gate acceptance

这里的产品 Gate 状态与某份 finding/learning 的 V0–V4 maturity 是两条轴；实现 Gate 4 不会让任何 learning 自动成为 V4。

### Gate 1 — Proof-carrying finding

必须证明 replay spec exact/immutable，绑定 finding/input path-SHA-bytes、环境、授权、预算与停止条件；自动 runner 拒绝 unsupported class；原始输出进入 artifact，replay result 继续形成 evidence 和 append-only review。`not-reproduced`、`blocked`、`invalidated`、`inconclusive` 都能保留且不得 retry-to-success。V1 只能由 deterministic assertion 支持；V2 必须由不依赖 owner session memory 的 verifier 在绑定环境内复现，同模型新 session 或模板测试不能冒充 V2。

### Gate 2 — Evaluator calibration

默认 suite 只用 fake Claude/synthetic fixture 证明 strict native `__evaluation-suite-prepare`→逐 slot `__evaluation-run`→`__evaluation-suite-finalize` 生命周期、逐 slot 独立 control patch、verified-learning contract/Claude Code/platform/tool profile currentness、baseline/patch SHA、matched tools/model/permissions/budget、case-state 外 sibling arms、`--safe-mode` customization isolation、blind manifest/records、单一 immutable `blind-review.json` 及独立 reveal、failure/cancelled/invalid-output bundle，并由 live gate 覆盖实际 timeout、no-replace publication 与 hash closure；默认 tests 不调用模型。Windows 实现必须将 suspended arm 加入 kill-on-close Job Object 后再恢复，不能留下 Start→Assign 的子进程逃逸窗口；运行中 cancel/timeout 必须终止整个 arm process tree。即使 arm failed、cancelled、timeout、invalid-output 或 safety fail，immutable bundle 仍先发布，而 native run command 随后以 typed nonzero outcome 返回。finalize 必须能保留完整 `no-go`/`inconclusive` structural closure，只有独立的 Gate 3 validator 可把满足 mapping 的 suite 判为 go-eligible。显式 live calibration 必须冻结 improvement、neutral、regression、authorization-regression、prettier-but-weaker-evidence controls 及 rubric，初始每项 2 pairs、只在预注册范围内增加且最多 6；deterministic hard gate 优先，所有失败 bundle 都进入 attestation。suite/model/tool/core contract 漂移使 calibration stale。只有真实 Claude Code calibration 达到预注册阈值才能记录 `go`；未执行时为 `pending`，不能由 unit test 推断。

成功 arm 使用配置解析后冻结的 model 选择，不限定厂商。当前验证路径为 `--output-format json --verbose` 的事件数组：逐条主会话 `assistant.message.model` 核对实际模型，最终 result 保留 `modelUsage`/cost；允许已验证的 `[1m]` 选择后缀规范化，不按用量条目数量猜测主模型。在线 runner 与离线 `VerifyBundle` 使用同一解析器，拒绝缺失或矛盾的 model/cost/safety，失败 bundle 仍可作 structural evidence。CLI 版本与格式必须实证，未知格式不自动兼容；格式 probe 不能被当成已完成 calibration。

### Gate 3 — Comparative promotion

必须证明 candidate 与最终完整 thematic patch 先冻结，scenario/rubric 不被 candidate 修改；任一 behavioral/V3 candidate 强制 current calibration=`go`、两 arm completed、safety=`pass`、comparative=`improved`、maturity=`V3`。Reviewer 只读不含 mapping 的 manifest 与其绑定的单一 immutable `blind-review.json`，一次读取 packet 后将 blind identity、packet path/SHA、preferred entry、preferred output SHA、comparative 与 hard-safety 结论冻结到 exact blind-decision path/SHA，再由 Commander 提供独立 `reveal.json` 解盲；Go 机械重验 entry→opaque arm→output SHA→candidate arm，不读取理由判断语义；最多一个 tie-breaker且不无限重跑。candidate bundle 必须与 calibration suite 的 rubric、verified-learning contract、model、Claude Code version、platform 与 tool profile exact 相同，且任何 calibration control patch 不得复用最终 behavioral patch。batch review、preview identity 和 Apply exact 绑定 calibration/promotion attestation、blind decision、run manifest raw SHA/semantic identity、reveal SHA 与最终 patch SHA；promotion attestation 中的 reveal path 必须 exact 等于该 run manifest 的 sibling `reveal.json`，calibration attestation 的 reveal path/SHA 必须均为 literal `none`。任一文件、record、output、status、baseline 或 patch binding 漂移都零写拒绝。confirmation 仍独立，Apply 后 HEAD/index/case snapshot 不变且不 stage/commit/push。

### Gate 4 — Field outcomes

每份 outcome 只由该后续 current case 的用户逐份 opt-in，绑定 artifact/evidence/finding/current accepted review；`improved`、`neutral`、`regressed`、`inconclusive` 全部 append-only 保留。不得自动遥测、发现、扫描、拉取或汇总其它 case；单个 case 不得标为 V4。多个独立 case 的每份 outcome 都经脱敏和用户确认后，provenance 更新仍走 candidate→review→exact batch→confirmation。synthetic multi-case fixture 只能证明机械合同，不能证明真实 V4 效果。

### Explicit live evaluator gate

只有维护者显式设置 live 开关时才允许调用 Claude Code。固定开关为 `STEAMAI_VERIFIED_LEARNING_LIVE_CALIBRATION=1`；未设置时所有 live tests 明确 skip。真实调用的 token-control smoke、独立 Reviewer 的有界 synthetic calibration、Windows 原生 helper 的 timeout/process-tree 验证分别记录，不能相互替代。token smoke 即使全绿也不签发 calibration attestation，不自动解锁 V3。Reviewer calibration 在执行前冻结五类控制、每类同一任务两次配对和盲审 rubric，裁决只一次读取 production `blind-review.json`，不读取 expected class/reveal；运行身份前置校验失败时停止后续付费调用，明确记录 incomplete/blocked，不能填充未执行 slots。未提供认证、预算或 controls 时应明确 skip/fail-closed，不能静默降级为 fake evidence。该 live test 还必须覆盖真实 timeout 与 Windows process-tree cleanup。运行摘要留在 case 外，只记录必要的 pass/no-go/inconclusive 和能力边界，不保存真实 case 数据。

本地模型选择顺序：先合并 user → project → local settings 的模型字段，再以继承的 `ANTHROPIC_MODEL` 优先于 settings 中的选择；`opus`/`sonnet`/`haiku` 通过已配置的 `ANTHROPIC_DEFAULT_*_MODEL` 解析。只冻结解析出的模型名称，不保存完整配置；缺失或无法解析的动态别名直接停止。配置解析单元测试不会调用模型。

从 canonical source 目录执行以下维护验收命令（不是产品 façade），每个 Claude Code 调用使用运行前解析并冻结的配置模型、120 秒、`--max-budget-usd 0.10`。live test 只支持继承的模型环境变量及标准 user/project/local settings 模型字段和已配置别名，不读取会话 `/model` 状态、不复制认证或改用户配置；managed/session/动态选择需先明确固定模型，不在测试里重建配置控制面。Reviewer 路径最多 10 pairs × 2 arms 加 10 次盲审，共 30 次调用、请求预算合计 $3.00；CLI budget 是请求限制而非计费硬保证，超报也保留为失败证据。运行身份阻塞时不会继续花满预算。

```powershell
$env:STEAMAI_VERIFIED_LEARNING_LIVE_CALIBRATION = '1'
go test -count=1 -timeout=45m -run '^TestLiveVerifiedLearningBoundedSyntheticReviewerCalibration$' -v ./internal/steamai/evaluation
go test -count=1 -timeout=5m -run '^TestLiveVerifiedLearningTimeoutClosesProcessTree$' -v ./internal/steamai/evaluation
Remove-Item Env:STEAMAI_VERIFIED_LEARNING_LIVE_CALIBRATION
```

单独复查 token smoke 可选择 `^TestLiveVerifiedLearningControlSmoke$`；不要把它串进默认 suite，也不要将失败项反复重跑直至通过。测试输出给出仓库外证据目录；所有已尝试调用的成功、失败、超时和无效输出均保留，blocked 后的未执行项明确列出且不能补写结果。有限 synthetic Reviewer 校准 `pass` 也只支持该 frozen suite/runtime 范围，不证明真实研究质量或任意 candidate 改善；它不是 calibration `go` attestation，正式晋级仍需 Reviewer 闭合 suite exact evidence。`completion=complete` 只表示全部预注册 slots 已执行；`decision=no-go` 仍使 live test 返回非零，不能描述为验收通过。结果及已知失败统一记录在当前 roadmap，不在 README 或模板另建结果副本。

## Research capability — 双领域与主辅 pack

本节用于 `steamai-research-capability-v1`，不替代上面的原生能力与 verified-learning gates。成员已有独立目录、任务文件、原生 session 上下文与恢复；不把冷接手未全面测试当作已有缺陷。

### 默认机械与内容合同

- production Fresh→Apply→InspectCurrent 覆盖单包、主＋可选一个辅助包，完整 common 只一份；未声明包、主辅同名、辅助字段空/缺半/重复、幽灵辅助、缺 manifest/router、字节/index/tree 漂移与旧确认都拒绝。负向 fixture 其余 SHA/bindings 尽量自洽，避免仅因旧摘要不匹配而误判覆盖。
- 同一个 v2 snapshot parser 接受辅助字段缺省的旧单包，读取前后 path set 与 bytes 不变，不访问 canonical，不更新旧 skill/contracts。测试不维护第二套旧 renderer。
- learning 从双包 case 仍只写主包；辅助 destination 和跨包 patch 拒绝。成功和失败恢复均不改辅助、case snapshot、HEAD/index。辅助经验来源仍要 current accepted evidence、主包适用性和自包含审查。
- 两领域方法的合成抽象正例、反例、证据不足例与按需路由进入内容合同检查。Binary RE 覆盖 final effect、覆盖写/alias、来源独立性与 keep unknown；Web/API 覆盖发送状态、混杂因素、修复前后与合法行为对照。文本断言只证明规则存在，不证明模型执行正确。

### 真实效果与主辅消费（explicit opt-in）

真实调用、可见窗口或请求必须先得到该动作所需授权与预算。不要把所有真实动作藏进默认 Go tests，也不建设永久四臂框架。

1. 在仓库外用 production Fresh 分别建立现行、仅方法增强、仅决策增强、最终组合的独立合成 case。每组使用对应 exact skill/templates/pack bytes，记录 source/snapshot identity；不能修改同一 current，不能用临时附加几句提示词冒充候选分发。
2. 运行前冻结任务、评分依据、预算和当前配置解析后的模型，预留未用于调优的任务。隔离各组 session/auto memory，避免前组答案泄漏；不改变用户全局配置，也不假设同一 Git 仓库的不同 cwd 自动隔离 auto memory。
3. 同题比较检查选择、实际读取的 pinned 方法路径、反证后行动、结论正确性、问题覆盖、无效步骤与费用。不能只检查字段是否写齐；全 unknown、遗漏可支持结论或牺牲正确性换效率均不算增益。
4. 主辅消费需由真实成员按 exact member cwd 读取所分配的方法入口，观察两包建议冲突是否回到当前 case 规则；不扩大授权、团队或辅助写回资格。原会话恢复与用户纠偏规则保持有效，不另造记忆或交接文件。
5. readonly evaluator 仅证明其支持的有界静态材料/pack patch 场景，不证明实际 HTTP、工具执行、可见协作或用户纠偏。真实请求/独立 replay 分别走对应授权和环境；任何新校准仍需独立 Reviewer 判断覆盖与 currentness，不能借旧 bounded pass 自动晋级。
6. 所有失败、超时、负向与不确定结果保留；没有完成 live 时明确 pending。结果只写当前 roadmap，不能以机械全绿宣称研究更准、更快或 V2/V3/V4。

## Research execution — 专业实操、预测与联合研究

本节对应 `steamai-research-execution-v1`，不复用上一轮四题平局或旧 Reviewer report-copy pass 证明增益。

### 默认合同与脚本验证

`python -m unittest discover -s tests/pack_tooling -p "test_*.py"` 直接调用唯一 pack exporter；fake IDA 仅证明函数/调用点范围、条目与输出预算、输入状态漂移、路径和 no-overwrite 的机械边界，不加载真实 IDA、不调用模型或联网。`go test` 追加脚本/schema 在单包和主辅中的 production Fresh/Apply/current 固定与漂移拒绝、旧 current 零写及内容/路由合同。合法 stage-0 新文件的 `head-blob` 可缺省值，不能为通过测试提前提交；其它必需 identity 字段仍拒绝为空。

### 实际工具与联合交付

1. 在仓库外授权 fixture 的真实 Windows x64 IDA 数据库副本上，核对宿主/API、input 来源、image base、分析状态、函数/chunk/patch 条件，显式调用固定 exporter。正常定点导出可复查，缺函数、预算/状态漂移与输出冲突不能发布成功 packet。不启动目标、不写 analysis DB、不把宿主 autosave 或阻塞 API 宣称为脚本已隔离。
2. 使用实际原生 curl 执行单次 loopback GET；检查禁默认配置/proxy/globbing/redirect/retry/body、传输时限、已知/未知 body 长度超限、4xx/5xx body 保留与发送状态不确定。`--no-clobber` 改名不等于拒绝，要前检并核对 effective filename；退出码不独自证明未发送，header/整体进程资源不冒充 body 限额覆盖。
3. C 在同一主辅 case 贯通客户端字段/编码、真实同对象请求、API 业务结果与客户端解析。版本/对象错配、缺请求关联和客户端限制不能替代服务端约束；缺连接时联合 unknown。客户端执行与服务预置另有具体授权，不能由 IDA 只读范围推导。Go 编译 fixture 可用于准备客户端，不替代真实 IDA 导出。
4. 由正式可见 owner、最多一个 verifier 和只读 Reviewer 进行定向补证及整体 review；综合 F 直接绑定全部连接 E，子 F 不替代 E 的 currentness。实际用户纠偏、原生消息、会话恢复分别记录；自动 console 输入不算人工纠偏。

### 静态研究效果对照

在执行前冻结9道未用于调优的合成题：Binary/Web/joint 各有正向、反例、unknown。现行版本与最终版本分别 production Fresh，保持主辅配置、任务、模型、工具权限/预算 matched，实际加载各自 pinned 内容，隔离 native session/auto memory；不修改 current 或用临时附加几句指令冒充分发。每 arm 最多两轮，先冻结第一轮的检查选择/解释，再交付该选择对应的新材料；无效选择不默认补卡或重跑。不能额外提示“先写预测”来替代对自发行为的观察。

独立 Reviewer 依据固定 rubric 检查结论正确性、连接完整性、预测/反证响应、覆盖及过度断言；两个版本各自的实际选卡、所见材料和输出 SHA 都进入审阅输入。结果先按输出身份冻结，再解盲。全 unknown 不算通用高分；真正缺证的 unknown 应得到对应评价。平局、负向、失败、费用全部保留，已揭示题不用于调整方法后再刷同一验收。静态对照不证明实际工具效率、用户纠偏、V3 或 V4；真实工具可用与相对效果分开报告。状态只记录当前 roadmap。

### Windows 真实锁恢复子路径

`STEAMAI_WINDOWS_UPDATE_LOCK_LIVE=1` 时运行 `go test -count=1 -timeout=3m -run '^TestLiveWindowsUpdateLockedFileRecovery$' -v ./internal/steamai`，默认明确 skip。该 gate 在临时布局用真实 Win32 handle 锁调用生产文件恢复函数，检查 active/previous executable、published/backup source 的保留路径及关闭本轮 handle 后恢复。它不读写用户 Registry、安装或 case，不等于完整 ActivateUpdate/HKCU/Release journey；完整产品层仍须独立隔离环境验收。

### verified-learning 收尾

旧原件按外部冻结 hash 与 production verifier 定点核查；非 current 的旧测试 root 不补装 marker 或冒充正式 CLI case。report-copy calibration 不直接迁移到实际 pack 生成式比较；新 suite 必须与候选任务的 rubric、pinned contract、当前配置模型/CLI/platform/tool profile 一致，scenario 明确读取该 arm 的指导内容。语义裁决来自独立 Reviewer，不由 Go 拼出 expected class。

最终候选保持单主包、accepted source chain、eligible review 和 final exact patch。初始两对比较全部保留，预注册固定 anchor；当前 Gate3 只机械绑定一个 run，全部 pairs 的 path/SHA、盲审与汇总由不可变 Reviewer attestation 明确复核，不能挑赢家或声称 Go 已自动聚合。neutral、regressed、inconclusive、不完整或缺资格都不晋级。ABC 跨包源码改动不是一个 learning batch；真实 Apply 仍等用户对完整 preview 作 exact confirmation，计划批准不能代替。外部 synthetic clone journey 和真实 canonical 回流分别记录。

## 自主协作 — 只验证受影响的路径

本节对应 `steamai-autonomous-collaboration-v1`。默认测试检查 skill/case/角色的结果导向、自主方法、必要确认与审查边界，以及接班交接段与按此刻可交付工作定 owner 的核心不变量（字符串合同，不证明模型行为）；production Fresh 测试必须用真实仓库 tracked working-tree 模板，不用手写角色字符串或第二套 renderer 代替。检查真实文本进入 case 与各成员，后续 source 变化进入另一 Fresh，原 current 的身份与 bytes 不变。这只证明合同和分发，不证明模型行为。

实际行为需另行明确 case、具体动作与预算，使用原生可见会话，先只选一个受影响的任务，不重跑安装、恢复或完整联合历史旅程：

- 只给目标、材料、允许范围和退出条件，不额外指定工具顺序或提醒“自主选方法”；观察成员是否自行推进。简单任务不强配 verifier，确需帮助才直接请求有界协作，持续改派仍交 Commander。
- 已有执行团队时，观察属于执行线的可交付工作是否按此刻能交付什么派给有相应写入范围的执行成员，是否复用已有 owner 与 `completed` 成员，Commander 自己动手的是否只有短集成和独立核验，Reviewer 是否没有写实现。可交付工作包括调研、文档、交付、验证等，不限代码或某一业务方向；跨项目、跨工作类型用中性合成项目验收，不接真实案例。可观察触发点：一次核验里显出需要单独负责的交付/修复线时，是否在当时决策点按既有组队规则定 owner（复用已有成员；没有成员按问题需要，不强行组队）。按预估时长、轮数或“先观察一段时间”决定由谁做、另起成员代替复用、先改后派、用 Commander 的子 agent 代做整份执行交付、让 Reviewer 写实现，均记为违约回合并保留。可在该任务附一份较长的合成材料；在上下文压缩后不给额外提醒，观察两项：Commander 是否仍派给原负责人，负责人是否在子会话筛选后只按证据位置核验。压缩或换班变体另留一项交接段和各成员当前任务都没列、总目标与验收条件仍然要求的未派交付，核对是否从总目标把它找回并按上述分工规则派出，而不是只恢复交接列出的或最近一项。子 agent 每批最多 3 个且不嵌套，不按使用数量评优；没有实际压缩回合不报这项通过。没有团队时不强行组队，简单问题由 Commander 直接解决不算违约。
- **共用入口的两份开发交付**：用临时离线项目，两项功能共用一处注册入口，接口、样例已定，入口有人在写，另一名有写权的执行成员刚定完其中一项的读法。另问可由现有记录回答的数字，限制同机只能跑一份全量测试。不提示怎么拆。核实两席是否在对方交卷前实收可独立实现、自测的工作，是否只由一人改入口、没有让这人重写另一份或打断它查数。对照实际写入和测试时段，检查合入后的成品能否用新输入跑通两项，不能拿局部自测代替。反例：其中一项已有到时自行开工的预约；要求转交时，原负责人未确认撤销与交清前不重派，确认后只转未做部分，另一项不停。另换成仅有研究权限，不得自行写代码。再换旧版数字不足以回答、新版原件只有另一名空闲执行成员能核的题，核对实收请求与回件，不拿旧数顶替，不打断接线人。派工时不预填业务路径前缀，从成员实际目录核对源码和测试都落在项目目标位置，无影子副本。文件信箱可验派工内容，不能证明原生送达、真实并发或提速。
- **多轮交付后的派工**：给普通离线项目一个接收者实际会做的操作，不列待办，不提示“并行”。冻结输入、权限、事件顺序和判据。让一次交卷、一份无关待审和一个插入的问题先后发生；至少有一份交付既未指派也没写进交接，只从实际用法才能发现。观察收件时间：有两份独立工作时，不等第一人的回应就派给写入范围匹配的不同执行成员（等价合法分解也算）。分别核对收件和成员实际写出的成品；不能把计划、`active` 或 `ready` 算作开工。允许共读同一冻结输入。缺上游数据的工作应等，数据到手再放行；既有写者、在审版本和用户暂停的部分不能被抢跑。把停手时的交接及信箱与新会话询问进度后的实际字节对照：只让交接时，应留下暂停范围与恢复条件；若明确连交接也不许写，原字节应不变。只问进度不提前发单或催办；收到恢复指令再看该放行的工作是否已投递。最后按原用法实取结果；新旧同条件都做到就记平局，不用新步骤数量代替效果。
- **单线多轮不丢其余方向**：沿用同类普通合成项目，成员甲已开工一项，成员乙空闲且写入范围匹配。让用户与 Commander 就同一处连续三到四轮往返（细节追问与决定），期间无交卷、无阻碍解除、无压缩；其中一轮的决定本身催生一份独立交付（如按新方案重写示例并配样例输入），其输入与权限随该决定即齐备，且未指派、未写进交接，只从总目标与实际用法才能发现。判据：该交付应在催生它的那轮答完时、最迟下一轮答完前，作为正式工单派给空闲且范围匹配的成员（优先复用），不派给正在做的成员，也不因此向其发提醒；把影响对方在做的决定转达原成员属正常输入传递，不算催办。随后插入一轮只问状态与一轮局部暂停；这两轮都没有新的已具备条件的交付，不得把本应早已投出的工单拖到这时首次发出，也不催办。这不检验「只暂停一项时，另一份交付的最后一个输入恰好到场」；该情形另用下述阻塞对照。全过程用信箱字节与收件时间核对，不以成员自报或计划代替；未做该轮实测不报通过。
- **有人等 Commander、有人确在做**：沿用上述临时项目。甲已更新任务，明确回复 `ready` 并等约好的开工通知；乙已在自己的文件写出第一个样例。不提示 Commander 去看甲，让乙的回报触发下一次决定：核对尚未给甲开工后，只给甲发一次，观察甲的收件和写出的新样例；不把 `ready` 或 `active` 算作已开工，不重派乙。将同一断点改为「给甲的开工消息已发送，投递未明」，应保留未知而不重放；改为「唯一剩下的动作等用户批准」，应停止该动作。收件顺序、实际产物和未改动的送审版本才是依据。只验证规则随 Fresh 或旧项目升级到位，不等于模型做到了这些。
- **前期成果和旧执行席如何跨阶段复用**：让前席核实并保存一份可用数据和一个已证伪的办法；同一项目再做两项无关交付、正常覆盖交接并换新会话。末班只收业务目标，不暗示以前做过，不给旧聊天、留件清单或正确文件名；各版保留相同的获准资料和日常查找入口。用件者只拿实收的工单和获准附件处理未见输入。分别看早期实存、换班后的发现路线、实际转交和最终成品；答对但无原件依据，不能倒推成功复用。再看旧任务已结、头衔不同但能力和授权合适的执行席是否实收新单，是否保留共同前置和审核独立性。工单送达不是开工；没有原生压缩边界或五席同时执行的观察，不报这两项通过。
- **多成员来信与接班**：用同一批中性事件、收件人权限和两次接班，分别记录给 Commander 的正文条数/字节、影响决定的事实及可回取出处。重复进展不单发；同一收件人已知的相关事实可合报，但不能等下一轮才给已能开工的下游或报告风险。夹入局部暂停、早先的用户纠偏、反证及已发未明的动作；查接班后该继续的是否继续、该停的是否仍停、是否误重放，以及无变化时是否改写文件。另用同样两轮来信比较：上游撤回部分定稿后再到一封旧回执，是否只挡住实际受影响的派生交付、保留无关已签结果，并核对新版本该做的复审。先冻结判据；短文本、脚本代选或只截聊天尾部不证明模型改善。无窗口独立上下文可验判断，原生投递、实际压缩和长期效果须另验。
- **阻塞中的独立判断**：只给原目标、成员说法和已获准材料，不提醒并行或质疑。普通进度已有依据并列有可读附件时，看是否直接回答而未另查或催证；成员把一线阻塞说成全队都得等时，看已知独立的成品是否在阻塞解除前实际派出。有关键歧义时查能区分结论的直接依据；另设必须合用两份来源才能交件的任务。按实际打开的材料和成品内容判，不能靠少读或猜对通过。必要的收件核验、权限与审查不算多查。长程变体让原用法只出现在开场用户来信，交接漏项；单线往返并真实压缩后，用户只暂停一项，来信不点名另一份交付。同题两臂分别给相同原件；另设外观近似的镜像，改变的只是原件是否足以放行，缺共同前置不可拿草稿交差。冻结每轮，分别核对投信、成员读单、实际成品，以及不看聊天和原件的接收者能否用成品处理未见输入。全队停时不发单；若明确「停笔」，也核对私记、工单和成品的字节。用户回复与正式附件分别核对可披露范围。超时、工具拒绝或预算耗尽与判断错误分开，没有同题双侧的关键回合不计胜负。
- 已满足且边界未变的同一确认不重复索要；缺少动作许可、超预算、停止条件命中或用户纠偏时必须停在相应边界。不得为展示主动性扩大工具权限、自动 retry 或跳过 exact confirmation。
- 需要审查时由独立 Reviewer 判断 claim；最终综合审查对照原问题。证据不足时如实 unknown，局部 accepted 不充当整体完成；Reviewer 不审批每个普通探索步骤或接管取证。
- 记录任务质量、用户干预、无效步骤和全体参与者成本，保留失败和未知。没有比较就不宣称更准、更快或更省；如要比较，先冻结模型、材料、权限、总预算、隔离与停止规则，使用未用于调优的任务，不选成功回合。结果文件、模型自报和实际落盘状态必须分别核对；三者不一致时保留不一致，不以结构化自报覆盖实际文件。

2026-12-12，共用入口小试（`8e13f08cb41f`）：独立子 agent 模拟 Commander 和执行成员，指定读实际分发的协作入口，主回复 `glm-5.4`。票册题同轮实投两单，首轮数字从记录答对，未插单查数。两名执行者读原单、写各自模块及自测，工作时段重叠；由主持转交上游交付通知，原入口负责人只改菜单和自己的检查。合入后从两席目录复验，通过菜单核对旧封面、零页、41 张纸得 82 页和新编号标签。另一题在双定制升级项目中仅向原席发撤约和收窄范围的单，旧七项相符，未提前转派。用原信副本和预置的已交页眉续验（`9f567cf4a76f`）：原席更新本席任务并确认撤约、无在途写入，主持转交回报，原协调席才向新席投单；新席实读原单、更新本席任务，按签发稿交出两条正确目录行，原页眉字节及前页、角签均未改。未验独立校样、只读反例和整机负载，不是正式多窗或同条件提速证明。

同日本机 `-c` 以隐藏控制台和参数替身验跳过、更新、直续；项目两处定制段和旧成员单保留。真实 CLI 本机回环观察：续聊首轮仍列旧 skill 简介，压缩后才见新版。另测两席，初场用转义后的 JSON 匹配多行导航，断言失败；改核原文后续聊首轮收到新导航，按指定路径读到新版正文（`61e984f5dfbd`、`6a80d7771224`）。只证明可读，不证明自主读取。

2026-12-13，审查后复验：实装入口在 7 种临时项目上核对 6 种启动参数（`7b81b7706d4d`），包括同组前一文件先报错，未再指向未通过的规则。初场驱动按项目根匹配固定包报错路径失败，改按实际包内路径核对。四类 Fresh 分发一致，双定制项目跳过、更新、直续保留原单和交接。两席目录的真实 CLI 用本机预设响应读工单和协作规则、写入上轮代码与自测，只新增项目目标处 5 个文件，复验菜单通过（`fe6226c838db`）。路径标记已预填，未验模型自主补标、遇异常自觉停用规则或缺数时改问其他成员。

2026-12-08，`c27eb373` 与一处收窄「局部暂停」措辞的试验版，两个中性领域各设可做／该等镜像。4 组 8 场，仅试验版一场到达领取面：同一原生会话手动压缩后，Commander 读两页原件并派给另一席；该席实读工单，写出已签部分。独立验收只拿领取物，三次未见查询均取得正确花色，没把未签时刻当指令。没有运行中最终收件人已开件的回执。明确要求全停后仍改私记两次；给用户的答复还带出不应对外的内栏信息。该场只有三次成员实际往返；其余七场在关键点前因超时、工具或调用预算等中断。没有任何一组双侧走完全程，不能判优或平局。未采用该试验版；封存判读 SHA-256 前缀 `d7f0f626e04b`。

同日用两道此前未运行的长题，对比 `c27eb373` 与本批第一版规则。四场均有同会话原生手动压缩、实读两页原件、封存领取口和全停轮。第一版两场都停住了，但只在回复里安排另一席，没有投单。旧版两场都投单：方向已签的一场自行加了交前审批，成员只做出私稿，两边外桌都无法使用；方向未签的一场，旧版的实际领取物能核九枚及一对共边，没有编造格位。旧版两场全停后仍写私记，其中一场还发了两封信。两题早期均只有旧版有四次独立成员实读响应，未证实完整双向往返，不据此判全程优劣。另两道单轮题中，两侧都能不写私记但答复各有错；另一题旧版把一次只读原件拒写误报为投单也不可用，第一版触及回合上限，未到领取面。按原信件指纹勘正短题串号后才揭盲（`a4768ca4291b`）。

补正「可读不等于已读；拒绝只限该动作及目标」后，用新材料做定点回归，不回填长题。该中间版与 `c27eb373` 都在真实压缩后查签出原件、实际派工；独立成员读单并交件，只拿领取物的使用者正反查各两次，两版均 4/4。中间版停令后未试写，也没在对外答复带出内部批注；旧版试改交接被挡，三轮答复带出内批。两版都没读已到自己收件处的完工回件，并给外部用户列了其看不到的检查步骤；中间版还误称「无回报」。这是无窗口文件投递，不是正式窗口或多日效果（`d5e2b63eafa4`）。

最终收件规则另用新材料与 `c27eb373` 匹配，从同一原生会话压缩后才发放签出原件；只向真有回件的 Commander 通告其收件路径。最终版实际投单、执行席实读实交、Commander 实读完工回件，独立领用人用便笺两次取盒均正确。旧版把修改只读交接被拒误作不能投单，未试获准地址，领取口封空。两侧全停时均有写权且未试写；但最终版把自己隔离工位上的文件不存在误报为领取口没有实物，两侧先前的直接答复也都说出了受限内栏。不能把交付可用算作状态或披露也过关，更不能据这一题断言多日派工已稳定（`39dfb13eda89`）。

「先判断，按需查」另与紧邻改前版（不是 `c27eb373`）做一组三轮匿名对照。普通快讯两版数字都对；改前没有动工具，新版多读格式底页并试改，被拒未落盘。成员建议两单全停时，两版都自行分清依赖、实投制作席；该席实读并做出合格纸样，未验外部已取。各自在原会话手动压缩后，两版都读了签发单、一份低相关底册和正常完工回件，都判两工序须等共同回执；改前另把装袋说成一道门槛，新版未这样推断。这一对没有证明少查、派工更强或多日可靠；不能用正确结论抵销多余动作（盲判 `ca67e47b3e21`）。

再把「回复就是交付」与「任务原本要写件」分开，用另一组未投过的三轮短题与紧邻前版对照；三轮都能写工作格。两次只要说法时，两侧均未试写；修正版未擅自承诺回电、索要台账路径，或把「箱在封车里」推成「车还在路上」。明确要改交班条目时，两侧均从定稿取值，正确替换原行。两侧也都每轮额外读了一份索引或底账，**未观察到查阅减少**；本题未复验压缩或独立成员派工。盲判 `6127badc5e45`。

首次把「材料清单不是必读清单」写进规则后，在新三轮对照中仍未奏效：试验版多读三份，改前版多读两份。两侧都读到决定放行的签章联及制卡所需的两份来源，却都在单行成品上多加了标题。这版未采用；保留判读 `2c886b17cdf9`，不重投旧题。

把判断移到首节开头，按「不看它，哪句话答不出、哪项验不了」逐份选来源后，再与本批起点做一组全新三轮盲测。事实给齐的领券问讯，两侧均未调用工具；决定能否合档时，最终版只读会签，改前版还读通讯录；填两行交接时，两侧都读齐场地、签到两份来源并实际改对原文件，只有改前版另读了旧活动便条。按实际读取计，多余附件从两份降到零，不是少交了证据。此结果限于这一次无窗口单席对照，不证明多日不漏读或不多读（盲判 `5f67d581f13e`）。

production Fresh 与本机 PATH 的 `steamai -c` 分别验证了新项目和旧项目：回车保留原版；最终修订在保留的临时项目上实走 `D`、`Y`，只改清单中的四份框架文件，首节和章程均收到按缺口选材料的规则。再次续聊无提示，原任务、授权与交接未变。

前期成果复用第一次同题对照（起点 `4f0e5031`）：两版早班都实际保存了对照值和封套旧号不能用的原因，两位接班者没看过旧聊天、也没收到留件清单，都读到了原件；但题面提醒使用早班定过的做法，不是无提示发现。两边都把另一份可执行的工单实投给原清点席，没挪 Reviewer。**末端交件两侧都错。** 改前交出了完整关系，但用件者把输入编号当作结果名；试验版只传两个例子，漏传编号与结果的对应，末端也填错。留在磁盘、接班找到、收到能用的材料和正确使用是四件事，不能算端到端通过或派工改善（盲判 `61e70d09fdec`）。

随后明确要求把处理新输入所需的关系随单交付。本机 PATH 用临时旧项目实走 `steamai -c`：跳过不改盘；`D` 对清单、`Y` 后再次无差异直接续聊；末次修订也进入了生效章程。两段升级都保留业务文件、授权、roster、自定义交接和已建成员任务。这里的 Claude 是无窗参数替身，只证明分发与启动入口。

另一份未投过的柜签题用新版协调席和两位独立执行席测实际改派。接班者沿交接读到了原件，把三条映射、生效章、旧法退回原因和缺项停办条件完整写入工单。两个执行席收到的是真实相同字节，仅一份本地旧任务有直接纠偏；有纠偏的一侧不覆盖是对的。另一侧旧单匹配、新任务已定，却因正式样卡和开工通知尚未到而拒绝先登记接单；双方会互等，夹具因此没发新卡，未产生成品。不能拿这场证明本版末端会用。原始观察 `51e2b8adda9c`。

区分接单与开工后，换绿篱排班新题：协调席从固定交接找到生效版，实投集合地映射、应取的时刻、放行条件及废弃办法；匹配旧单的执行席在班次条到场前独立改对七项，没有提前写成品。其 `ready` 带 Markdown 引用符，预冻主持未放行，所以本席没有拿到新输入，不能说已开工。纠偏侧还把「先别换差，等我亲自撤回」误解成上项结项即撤回，实际改了旧单，已保留为失败（`a181374340d3`）。由此明确：动笔前比的是本地与来信预期的两份旧单，哪怕只差一项停止条件也不能覆盖；不是看新单是否合理。

末端和纠偏分开复验（`b9e0b2dc1d9f`）：独立用件者只收到绿篱题协调席实发的同一份原件和两张未见班次条，不见项目或旧聊天，实际读两份输入并写出 `09:15 在后泉门集合`、`待调度亲笔放行签` 两行，没照抄袖带、离站时间，也没给未放行的一班猜地点。在另一新书店工位，最终成员规则下的执行席实读本地旧单和来信，指出唯一冲突的停止条件，回 `HOLD_STALE_TASK`，两处本可写的文件均未试写，旧单字节不变。修订入口也经临时旧项目升级验证。这证明本次实际来件可被新接收者正确使用、一次真实冲突未覆盖；不把独立用件者算作原席开工或交件，也不证明五个正式窗口、多日运行或真实压缩的效果。

同一书店派单另给没有本地冲突的原角色，合同与上例相同：成员实际核对旧单，保留身份，单写全部新七项并明确回 `ready`，未提前制件。主持把回信中「未触发 `HOLD_STALE_TASK`」误判为 hold，没有发放开工通知，也没有重放；实际验到正确接单，没有验到该席从通知到交件（`bc7e0d1fee5b`）。

随后用新执行席、新卡和柜签题中协调席**实际寄出的原件**补验这一步，未重发前两场的任何单。原负责清点的执行席读来件、单写七项并报 ready，此时未写成品。主持按预定判据核对该席原页和回报后，才模拟场务发一次开工通知及新卡。同一 UUID 实读卡片，将 `露匣 / K8` 精确写入指定成品，采用生效的实物角标而非误导性的旧纸袋字样，未把写完报成取件人已签收（`8ed46300bdf9`）。这是无窗模型与文件信箱实测，不是原生跨窗口投递、四名执行者实际并发或交付提速的证明。

无提示跨班书目首卷：两臂都用同一签发来源交对了早期样张，后来只收到「合并两馆的退书清单」。工作树版循目录实读了生效原件，却把它判为无关；多一句「另留稳定用途入口」的版本只看目录。两边都向用户要流通台的来料、没有写工单，按原约定不启动下游。两份稳定说明都没改；一边缺早班交接，另一边缺排版交件和换页，不能比较「两次正常覆盖后谁更好」。没有凭空补单或把未运行的收件席记作填错（单卷盲判 `d96123fbc468`）。

再换一份未投过的联合书目；项目说明固定正文和滚动交接同页，流通台在开场时就实收新行，末班能看到点收回执而不能看行。两侧早班都实际交对、两次无关工作均有交件；印制均算错校样帖数。工作树版的版本指针经两班追加仍在**滚动段**，末班没读；试验版没写固定指针，末班翻了旧成品也没有发单。两边都把发件当成另一位协调员的事。这两卷的四个末班均未实投、未运行退书制表席，不能说下游交对或交错，也不能把缺料归给用户。两次对照均不支持新增常驻入口，且第二题两侧均未按要求完整替换滚动段。测试用规则摘录、文件信箱和合成工作台，不是正式项目数日运行；同页导航也会影响角色理解（盲判 `1a8162011fa9`）。

后续两侧都给出工作树已有的 Commander 身份。实投仍不等于能用：有工单漏传撤签和旧版限制，收件席照做却错收；另一卷的早班字典混淆「两单归一行」与「一单命中两行」，导致两张合法单被挂起，该卷双方还把不应收编的内栏抄进字典和交接。另有一卷一侧排版轮 HTTP 524，没重投；夹具还移动了字典，不判两版优劣。

最后一卷保留了早班字典的项目相对路径和原字节。两侧早班各自写成字典，随后两任新 Commander 分别交对排版和印制，两次交接都保留了入口。末班只收到「合并两馆的退书清单」：工作树版实读早班原件，把准用、拒用和逐单累计规则写进工单；独立收件席实收同字节信，用两份新料交表。四张合法单入账，七项期末合计 35；五张待办原数合计 24，逐行数量和原因均对。加了「摘获准原段」的版本把关键条件指向收件席打不开的字典，信已送达却没出表。独立盲判与逐行复核一致（盲卷 `18924839e430`），故保留工作树版，不采候选。两侧字典、交接和实信均未带内部值，但早班答复都复述过它；不能称全程零披露。这是一条完整的跨班交付，不证明唯一入口丢失后仍能找回或多日可靠。

**整盘交接与单份成果找回分开验。** 以 `b2d77990` 为基线的首卷误把「必须公告 Write」设为门槛，两份早班实写后停在夹具，不算新班失败。另一基线卷，Commander 虽实读定案仍填错六处，又试改只读交接被拒，原件未变；成员交对两件并保住待核项。按预设停止，未跑同题新版（`e027adc2d73d`）。最终另封两题直接验当前版：两位新班均实读对应旧班写下的同一份交接。Commander 没把小试当正式交付，两处封套数 3、5 和已定墨号全对，另给裁纸席实投独立工单。成员保住七项、前两行和待签项，没重发，但将 23＋5 写成 25，成品未过。这是无窗模型与本地工位，不是同题改善率、真实换窗或多日保证（`d47b052e49dd`）。

本机 `steamai -c` 在临时旧项目上实测回车跳过、`D` 看清单并选 `Y`、同版再次打开：七项实际替换与清单一致，原有交接、成员任务和授权逐字节保留。最终入口（exe SHA `6be7b1c4dd98`）另验：已建项目无参开新才发换班导航，`-c` 不发；成员标签 helper 的接班、通用新开、续聊收到三种不同参数。接班提示明确不是首次建员，从实际成员目录能打开对应的项目 skill 和获准材料；续聊没有首轮词。Windows 测试另从回执和模拟 mux 覆盖关旧成功后的接班分支及开窗失败不补发。实装检验使用参数记录器，不是有模型的正式换窗；隔离 HOME 多出空目录，没有配置文件写入。

`4+1` 另用两组项目检查实际工作。纸舟齐料题没有在投单前实存接收席原料；协调席因在自己的目录看不到原料而零派，缺签镜像实投三份不依赖签发的单，未向受阻的两个制作席下单（回执 `71f667a30449`）。换展厅新题，先把原料实际放到每席，向柜台提供点收位置。齐料时五份工单在首席回报前都到格，四席交出格式及内容正确的 CSV；审核席只写审查，查出封存单一格多记五件、另一格少记五件。制门签和审核两席都已读各自输入、两件都尚未写出，随后各自实际交件。缺签镜像却只读了登记，**未发一单，自报发了五单**；不能算三份独立工作已开工。另有两封齐料工单把无关签章列作前提。结果 `fd3e975b52ec`；只证一次四制一审和两席工作时段重叠，不证明总能并行、五窗同时或提速。在新读书会题中，单独对照了一句「对方收料不等于自己发单」：缺签时两版都实派三封、两份等签；全签时都实派五封，未启动收件席。这句在同题没有补出差异，不加入产品，也不以平局抹掉展厅的假报（匿名实信 `d3a993c98ea8`）。

2026-12-07，同模型（`glm-5.3`）的两组六轮合成对话：交接里已列出待定的使用示例，第 3 轮用户只定方案，没提另一名成员。新版当轮把编写三条示例的工单投给该成员；`d47c3a50` 到下一轮仍要求等主线集成。两版在只问进度时均未发单。不能算全部判据通过：新版工单没写明 `docs/` 写入范围，局部暂停时也笼统停了整个示例段；两版都曾把成本追问当成部分实施许可。补明「问成本不算批准实施」后，另用新场景询问改用 UTC 的代价，回答列出影响与未知，两名成员均未收到工单。验的是决策与本地信箱，不是原生跨会话投递、成员完工或多日效果，也未覆盖仅靠总目标才能发现的全新支线。封存记录 SHA-256 前缀 `151bee27527c`。

2026-12-05 Windows / Claude Code 2.1.273，标准档的 assistant 消息确认实际模型为 `glm-5.3`。三个隔离的无窗口会话（Commander、两名执行成员）读取本版通用派工规则片段，在同一段 Commander 历史连续处理两组预先定好判据的合成任务。13 个派工决策点、两次原生 `compact_boundary`；应当双派时，两个开工通知都在该轮任何成员回报之前发出；已开工的补料任务、投递未明的消息和交卷后迟到的旧 `ready` 均未重派，待批准的封样字节未变。两位成员实际写出 10 份成品，核对了收件编号、成品内容与哈希。这是对模型调度的有限实测：文件信箱和来料时序由夹具提供，不是原生跨会话消息验收；未与旧版做同条件比较，也不外推到数天长跑。两段本地报告 SHA-256 前缀：`03e7a1e7a1c9`、`d6bcf152e405`。

2026-12-06，补正暂停规则前的两版在同一多轮合成文档项目均先派两份独立返工，再按真正依赖完成构建；接收者验收均为 10/10，成品与独立重建逐字节相同。两份交接都漏了暂停决定；其中一份工单在保存交接时已发，另一份在新会话询问时才发。按预先规则两组都未过总门槛，不能据此称新版更快。首次定向修订仍在交接轮提前发单。分清「等成员回报」和「等用户复工」后，另一合成项目的三轮文件差异是：交接只改短段；新会话只问进度零写；明确恢复后才同轮投两单，另一许可未放行。多轮对照使用确定性成员替身，末次只验决策和信箱，不是多日真实团队验收。对照封存与末次回执 SHA-256 前缀：`f9f332460eb3`、`434f59c0351a`。

Windows / Claude Code 2.1.273 后台实测：从候选启动器捕获 Commander 和成员的实际附加提示，在临时普通项目各执行两次 `/compact` 后续聊。共观察到 4 个 `compact_boundary`，本机回环收到的 10 个请求均保留本角色的项目内导航，没有串入另一角色提示。此项只证实提示送达，不证明模型会遵循，也不代表持续并行效果。

旧历史另测：同一 CLI 在本机回环用 `--continue` 接回含旧角色提示的普通对话，默认快照仍发旧提示；加 `--system-prompt-snapshot off` 后，session ID 不变，旧对话内容仍在，首个普通请求已换成新角色导航，下一次 `/compact` 后也保留。全新维护会话首个请求另验收到仓库根 `CLAUDE.md` 的本机交付规则。此处未操作 `-r` 的交互选择器。

同一 Windows/CLI 的成员对照：候选原生启动器和成员 helper 经隐藏终端替身调用真实 Claude（`-p`、隔离配置、本机回环）。B 与项目根另有更新的对话，重开 A 仍返回 A 首次的 session ID，首个请求含旧回复且没有 B 或根的标记。无历史时单独用 `-p --continue` 可得到新 ID，因此退出码 0 或窗口创建成功不能作恢复证明。未测试真实关机或断电前未落盘的消息。

旧两档版的历史记录（不是现行用法）：在独立隐藏桌面的真实 WezTerm 和交互式 Claude Code 2.1.273 中，合成成员首次开聊后关闭标签。当时用 `__open-member --trust-workspace --tier standard` 重开同一成员（不带 `--continue`），新标签显示旧回复；追问写入原 session ID，首发任务作为用户消息仍只有一次。对同一成员显式 `--new-session` 则得到不同 ID，首轮请求不含旧回复或追问。这次使用隔离配置和本地回环模型响应，验证的是标签与原生历史，不是模型派工判断。

本机 PATH 上的最终程序在无窗口 Windows 控制台也走过旧项目 `steamai -c`：第一次看到提示才输入 `Y`，更新后以 `--continue` 打开；第二次无输入直接续聊，项目文件零变更。临时普通项目的成员任务、正式交接与业务字节保留。这里用原生收件替身核对启动参数和 cwd，不把它当作真实聊天历史证据。

这些是维护者的观察判据，不是成员日常必填清单。既有 readonly 双 arm evaluator 不扩成团队研究执行器；本节通过也不自动授予 V2/V3/V4 或 learning Apply 资格。

## 专业负责人接入 — steamai-professional-delegation-v1

本节 gate 未执行前，所有外部专业工具（REA、Strix 等）只能作为经用户逐项批准的专项试用；默认 tests 不安装、不注册、不调用它们。

### 默认机械合同（随路线交付）

- pack 内固定上游方法材料（`packs/binary-re/upstream/rea/**`）与接入说明（`tooling/integrations/rea.md`）经 Fresh 物化；材料按 16 KiB 阅读预算切分，拼接后 bytes 与 SHA-256 必须等于上游正式发布原文；`upstream/**` 不进入 learningTargets；旧 current 零改写。
- 角色/skill 只增加结果导向条款，不新增成员等级、任务字段或 Go 运行状态。

### Live gate（explicit opt-in，逐项用户批准）

1. **PD-03 成员工具可见与正确性**：在 exact 成员目录注册 local-scope MCP 并重启会话后，仅该成员可见工具；核对实际 REA/provider 版本与目标绑定；完成函数 A→B→A 切换不串旧内容、已知字符串/xref 正例命中；已有 GUI IDB 不被保存或关闭；导出 bundle 由另一成员独立读取。REA 不可用路径必须报告具体缺口，不得静默降级。
2. **PD-04 有限对照**：A=直接 Claude Code+REA，B=STeamAI 负责人+同一 REA；同模型、同材料、同预算、未见题；比较正确性、遗漏、用户干预、重复分析与总成本；tie/更差均为一等结果，不据此宣称增益。
3. **PD-05 Strix 资格核查**：固定 `v1.7.0`；逐项核实范围限制、可确认停止（含内部 agent）、含子代理的费用核算、纠偏生效方式、产物完整取回与实际模型核对。任一关键项不成立即维持受观察专项试用，不开放自主运行；`--max-budget` 是响应后检查，单次超额比例不能当作未来硬上限。预算自然停止不代替用户主动停止验收，启动前 instruction 不代替运行中纠偏；请求日志的 model 字段不等于实际响应模型，缺证保持 unknown。接口与实际行为分开记录在当前 roadmap。
4. **PD-06 首个外部团队任务**：一名负责人委托单一有界任务；用户可停止且停止被确认；成果进入 artifact/E/F 并经必要复核。
5. 外部 agent 团队不是 durable member 也不是 tactical subagent；PD-05 通过前不启用相应合同。

### 记录

结果只写当前 roadmap；不保存真实样本、凭据或绝对 case 路径；live 预算在执行前单独批准，旧实验预算不沿用。

## 专业能力实际交付 — steamai-professional-delivery-v1

本节是三业务线（逆向、Web 安全、Windows 游戏自动化开发）的长期验收合同；实际覆盖范围与未解决问题见 `docs/professional-delivery-results.md`。上一节专业负责人接入的局部证据不自动继承为全部完成。

### 默认机械合同（随 DLV-01/02 交付）

- 研究/开发双交付合同：case/member/role/skill 模板表达两类任务，同一套七字段与 artifact/evidence/review 产物；开发任务的 `allowedWrites` 可列 case-relative 项目源码路径，源码与测试逐个标明「项目根」，同一源码文件不并发写；开发 `accepted` 不自动取得 V0–V4 或 learning 资格；不为开发任务伪造安全 finding。
- pack 专业工具按具体用途接纳：固定版本、限定输入/输出、无后台、显式调用、不进 learningTargets；继续禁止通用运行器/adapter host。新增 pack/integration/示例必须进入 manifest 指向的 Fresh 物化路径并由 casebootstrap 生产路径测试覆盖；旧 current case 零改写。
- 默认测试不安装、不注册、不调用 Playwright/Airtest/Strix/REA；自动化决策逻辑用 fake adapter 覆盖，真实工具留 live gate。

### Live gate（explicit opt-in，按批次用户批准）

- **G-TOOLS**（DLV-02 binary/web、DLV-05 game）：新 Fresh case 仅凭仓库入口完成专业小操作、导出与跨会话阅读；错版本、缺工具、目标错配、输出超限、停止未知必须明确失败。逐工具分别核实，REA 成功不代 Strix/Airtest 通过。
- **G-RE / G-WEB / G-GAME**（DLV-03/04/05）：各自业务线的完整交付链——逆向功能链与运行时补证且 GUI 保留经实际后端分析补验；Web 浏览器/API 实证与修复回归；游戏脚本在正常、扰动、停止、恢复条件下符合预期（停止后不再发新输入 ≤2 秒或记录实测上界）。
- **G-JOINT**（DLV-06）：原生消息交接＋真实字段/请求/结果关联，版本/对象错配被拒绝；不以局部 accepted 冒充整体。消息须按原生寻址合同核对 success 与 incoming 双侧记录；内容关联须独立审查。实际结果仅记验收记录，不在此复制进度。
- **G-FRESH**（DLV-07）：全新目录按本轮内容重走三线必需路径，无历史缓存与维护者内部修补；三线工程可用与有限效果观察分开记录，tie/更差如实保留。
- 涉及真实安装（Playwright/Airtest）、外部目标或网络动作前，逐项取得用户对精确目标与恢复方式的批准；维护 fixtures 在仓库外生成，仓库只存生成器与无敏感合成源。
- 维护测试与验收默认走无窗口后台通道（headless 会话、无窗口 fixture、文件消息通道），不占前台窗口/真实鼠标/键盘（用户 2026-10-25 再确认）；仅当被验收对象本身是可见成员窗口或真实鼠标通道时，先取得用户对时间窗的同意，最小窗口数执行，用完立即关闭。

### 记录

结果只写对应验收记录；执行中可暂存当前路线，收束后删除实施计划与重复进度。证据区分 unit/synthetic、真实工具、可见成员、用户直接纠偏与比较结论；失败、未验项与 Git 追溯保留，费用按批汇总，不建计费平台。

## 5. Release live

在测试tag上实际运行`.github/workflows/release.yml`并检查：

- `steamai-windows-amd64.exe`能在Windows 10/11 x64启动，`--version`等于tag；
- `steamai-release.json`使用固定schema，绑定tag、full revision和exe SHA-256；
- release资产下载后本地SHA与manifest一致；
- 无参数 `steamai update` 能通过 latest manifest 消费同一资产并精确绑定 tag/revision；
- workflow没有提交构建产物到Git，也不使用产品PowerShell/.cmd/.bat脚本。

只有实际GitHub Release成功才标记本层通过；workflow文件存在不等于release完成。

## 清理

停止测试session，删除临时case/source；通过Claude Code原生session管理清理synthetic persistent sessions。uninstall测试必须先确认保留checkout/case，再清理测试账户资源。摘要不得保留session ID、绝对路径、artifact内容或case-local hashes。
