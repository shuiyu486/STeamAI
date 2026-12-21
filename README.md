# STeamAI

STeamAI 是面向已授权安全研究与自动化开发的、人在环的 Claude Code 多会话团队协作与经验学习层。一个真实项目目录对应一个明确授权的研究或开发 case：研究类任务交付可复核结论，开发类任务（工具链、修复补丁、自动化脚本、项目代码等）交付可运行代码；用户主要指挥 Commander，也可以随时观察、暂停和纠偏屏幕上独立可见的正式成员会话。

Commander 与正式成员都是运行在 Claude Code 中的 LLM 智能 agent。STeamAI 按结果组织协作：讲清目标、权限和责任，让成员在边界内自主选择研究方法，而不是逐步遥控；简单问题不强行多人参与，方法按需参考，关键结论按现有合同复核。自主性不取消具体动作确认、文件保护和证据要求。后续设计与迭代以根 [CLAUDE.md](CLAUDE.md#智能成员与自主协作基准) 中的长期基准为准。

当前源码按此基准调整任务与角色合同：当前任务内可自主换方法，已满足且边界未变的同一确认不重复索要，有界协作不逐次请示；最终综合审查仍须回答原问题。新项目在创建时固定当时的规则；已有项目默认沿用原版，也可以预览并确认只更新本项目的框架。逆向、Web 安全与游戏自动化开发三线已有受控任务交付；专业工具（IDA/idalib、Playwright、Airtest 等）从 pack 入口按具体用途接纳。[专业交付验收记录](docs/professional-delivery-results.md) 保存最终证据与未解决问题：小样本效果对照质量平局（tie）为主，不宣称研究增益。游戏工作台现在会在发输入前再查停止信号；这能拦住定位期间已经收到停止信号的下一次输入，但不能撤回已发输入，也不保证第三方阻塞调用能立即取消。执行计划已移除，日常使用不需要读旧路线。

Canonical repository：[`shuiyu486/STeamAI`](https://github.com/shuiyu486/STeamAI)。当前正式 Release 为 [`v1.0.4`](https://github.com/shuiyu486/STeamAI/releases/tag/v1.0.4)；v1 正式产品路径支持 Windows 10/11 x64。**版本区别：本文的三线交付、新合同及后续主辅包能力描述当前源码，不表示下载 `v1.0.4` 已包含这些改动；这轮源码尚未发布新 Release。**

## 安装

前提：本机已经安装并登录 Claude Code，且有原生 Git for Windows。成员 `--name` 基础启动要求 Claude Code 2.1.76 或更高版本，Windows 原生跨会话消息要求 2.1.248 或更高版本。Commander 的 `steamai -c` / `-r` 和成员续聊还需要 `claude --help` 列出 `--system-prompt-snapshot`（本机验证版本为 2.1.273），才能续用旧聊天而不沿用旧版角色提示。

1. 从 GitHub Release 下载 `steamai-windows-amd64.exe`、`steamai-release.json` 与 `SHA256SUMS`，先按 `SHA256SUMS` 核验两个文件，再确认 manifest 中的 exe SHA-256 与实际 exe 一致。
2. 将 exe 放到临时目录并运行：

```text
steamai-windows-amd64.exe setup
```

setup 默认把 canonical checkout 放到 `%LOCALAPPDATA%\STeamAI\source`，把原生 `steamai.exe` 安装到 `%LOCALAPPDATA%\STeamAI\bin`，并只为当前用户加入 PATH。也可以绑定已经 clone 的普通 Git checkout：

```text
steamai-windows-amd64.exe setup --source <SOURCE_CLONE>
```

重新打开终端后即可使用。STeamAI 不安装 Claude Code、不管理登录、不启用全局 plugin，也不使用 PowerShell、`.cmd` 或 `.bat` 产品脚本。

## Quickstart

在明确授权的目标项目目录运行：

```text
cd <CASE_ROOT>
steamai
```

`steamai` 按当前目录判断是否打开 Commander；启动成功后自动进入 `/steamai`：

- `.steamai-vnext/` 完全不存在：连续完成目标与授权澄清、初始组队、零写入 exact preview、用户确认、Fresh 创建和可见成员窗口启动；
- 已建项目：从 `.steamai-vnext/models.md` 取 Commander 的启动值，继续当前 case，按需重开未完成的成员；缺表时不启动，提示在项目根运行 `steamai models --init`；
- 认不出这个项目（`.steamai-vnext/` 残缺到没有可读的 `snapshot.yml`），或上次框架更新留下 `.upgrade-pending`：fail-closed，不自动 repair、迁移、覆盖或删除。

**项目里有对不上的地方，还能进吗？** 能。成员名单和成员目录对不上、活跃成员超过上限、某个空的框架目录被清掉、固定包或 skill 文件被改过，这些都不再拦启动。`steamai`、`steamai -c` 照常打开 Commander，把查到的问题逐条打印出来并写进这次会话的提示，让 Commander 对照处理；处理前它不提示更新框架。哪组规则没通过核对，启动器就提醒主会话和成员别照那组规则办。项目 skill 和合同这一组没通过时，开新对话也不会自动调用 `/steamai`，而是从项目交接核对现状。这些是框架检查，不代替模型选择：已建项目仍需要表里有本席可用的启动值。更新框架、回流经验和评测仍要求全部核对通过；`steamai check` 会列出每一处，全部解决才显示「项目框架完整」。打开成员窗口还要求名单和人数没有问题，因为放行要按它们判断。成员在自己工作区里建的链接、放的文件不影响任何检查。

**说明文件会不会越写越大？** 主档 `.steamai-vnext/CLAUDE.md` 和每名成员的任务文件，在相关会话每次启动时都会被 Claude Code 整份读入，太大会挤占上下文、让对话被频繁压缩。`steamai check` 会报出字符和字节数。主档尽量在 40000 字节内，超过 60000 字节就提醒；每份成员任务尽量在 16000 字节内，超过 24000 字节就提醒。字符数只供参考，不再单独触发提醒。照常打开，不自动删字，也不影响框架更新。对 Commander 说「归档旧交接」，或由它从项目根运行 `steamai __archive-handoff`：交接段里现有的正文整段逐字挪到 `.steamai-vnext/archive/`，交接段只留一行指针，再由 Commander 写回当前交接（工具只搬文件，不判断哪句过时）。成员任务文件由该成员自己把过程记录移到任务文件之外获准的文件；没有获准的写处就不留过程记录。

**本机更新后，怎么接着上次聊？** 正常退出这个项目的 Commander 和仍在运行的成员，在原项目根目录输入 `steamai -c`。如果本项目用到的框架文件有更新，**输入 `Y` 回车，更新并继续；直接回车，这次沿用原版。** 没有差异就直接续聊。无需重建项目、另跑 `upgrade` 或退出其它项目。想先看更新清单可输入 `D`；无参 `steamai` 开新对话，`steamai -r` 选择历史，两者也会先检查本项目更新。

`steamai update` 只更新本机安装，不扫描或打断项目。只退出 Commander 不会退出成员；看到「成员目录被占用或无法确认空闲」表示**这次整个项目都没升级**，可以继续用原版。要升级，等本项目成员保存断点、正常退出，仍停在成员目录的终端也先切出去，再从项目根运行 `steamai -c`。没有交互终端时不提问、不消费管道输入，也不更新项目。

选 `Y` 后更新这个项目的共享框架文件，沿用原来选定的包；项目说明只替换能对上旧模板的规则段。它不自动重开成员，也不重写成员原有的任务说明或项目模型表；需要时可对 Commander 说「按原分工重开刚才的成员，续原对话」。重开的成员能读取新版共享规则，原聊天不会被改写。业务代码、授权、交接和历史证据保留；旧证据不算新版验收。需要单独排查时，`steamai check` 只查当前项目框架是否完整；`steamai upgrade` 只预览文件清单，其末尾的 `--apply` 命令供需要手动应用时使用。若上次更新意外中断，请保留 `.steamai-vnext/.upgrade-pending` 中的原件，不要删除后重试。

**手里有个能用的旧版，怎么开口？** 可以直接说：「旧版从示例输入会得出这张清单，格式要保留，实现可以换。请把新版做成同事只拿交付包就能用，并用同一份输入试给我看。」旧版、演示或正确输出用一种就行；哪些程序能运行、哪些材料只能看，按你的授权来。普通离线工具和资料核对走普通项目入口，不需要挂游戏包。只要一份核对清单就直接说，交付的是带出处和适用范围的清单，不必另写程序。

**已经知道成品坏了呢？** 直接给失败记录和允许改的文件：「用这份记录定位，修好后拿新包在空目录再跑一次。」要的是单个脚本，就只带那一个文件验，不能用整个开发目录能跑来交差。窗口任务可以说「从同一状态再走一次，看实际到了哪一页」。负责人交修后的东西，你不必逐步指挥排错。如果明确说「只准写这些文件」，验收结果直接在回复里给，不另写项目记录。

**共用一个主程序，写代码也要排队吗？** 比如导入和导出都要接进同一个菜单。接口定了，两名执行成员可以各自实现、测试自己的模块，不用等菜单改完。只有菜单文件留给一人接线，合完再验整套。派工时把源码和测试路径都写清，如 `项目根 src/import.go`、`项目根 tests/import_test.go`，避免写进成员自己的目录。查数先看已有记录，版本或口径不对就优先找其他合适的人补查，不让写菜单的人反复停下来查。若导出早已派给别人，先确认原负责人交清这部分，再换人；说了打算拆，不等于两边已经开工。旧项目更新后，自定义章程仍保留；新版启动器会提示 Commander 派开发任务时查项目里更新过的 skill 正文，不靠旧聊天里的简介。

**项目做到一半，接下来谁做什么？** 你不需要先把目标拆成任务清单。Commander 应从你最终要拿到的成品找还缺什么，不只看最近回信的人。比如一份说明在审，另一人用同一份已定样例就能写测试，就先派测试；若测试真要用审完才定的接口，就等那个接口。有空位不用凑满。说不清对应哪个需求、拿什么做、交什么、怎么验，就不另派。你说「先等一下」或「停」，没指定范围时全队停工，草稿、审查和子任务也停；联系不上会说明谁还没确认。只叫停一条线不挡其它已获准的独立交付。问进度不算复工。插入的问题解决后仍回到原目标，除非你明确暂停或改目标。最后要说清楚拿哪份、怎么用、验证时看到了什么，不能把成员说做完了当作交付。

**接着上次聊**：回到原项目目录，在终端里选一条命令，不用先打开聊天窗口。

| 想做什么 | 输入 |
|---|---|
| 从历史列表里选一段对话 | `steamai -r`（`steamai --resume`） |
| 直接接着最近一次聊 | `steamai -c`（`steamai --continue`） |
| 忘了命令，看帮助 | `steamai -h` |

如果原 Commander 窗口还开着，直接回到那个窗口。历史列表由 Claude Code 提供，可能也有同目录的普通对话；它不是所有成员的聊天汇总。

**只给某个成员换个干净的上下文**：直接对 Commander 说 **「让这个成员换个新会话继续」** 就行。刚才在谈谁就指谁，也可以直接说名字。不用写交接词或重开 Commander：旧成员会先把断点存进自己有权写的文件并停笔，Commander 核对它发回的一次性回执和断点位置后，用一条换班命令在原窗口里关掉旧标签、打开新标签，你不用自己动手关。关旧前要确认新班能找到并有权读这份断点；位置若只在旧聊天里，不先关窗。正式换班的新标签会明确收到「这是原成员的接班，不是首次建员」和本项目的交接入口；比如旧班已经做出第一版、也证实一种方法行不通，新班就从第一版接着做，不在相同条件下再试一遍；审查席换班也不能把上一版的通过当成新版通过。只关闭旧标签不算接手，换班也不解除暂停。如果只关成了旧标签，换班还没完成。普通重开只续该成员最近一次聊天：新会话没建起来时，最近一次可能还是旧聊天。Commander 会把未完成的干净接班留在已有交接里；下次先核对，有接班者就找它，没有在运行或启动中的接班者、旧写者也已退出才显式开新，不用你记命令。普通关窗、关机后想接着聊，仍按普通恢复处理。

**想给 Commander 自己换个新上下文**：在旧聊天里说 **「交接到新会话」**。等 Commander 回复「交接已保存」并给出位置，再像平时一样关闭旧标签，在原项目目录运行 `steamai`。交的不只是最近一件事。例如，两份成品要一起验收，新班应接得上：第一份已交就不重做；第二份若只有人验、还没人做，就不能说只等验收。旧问题在相同条件下再出现，应沿用已定的验证办法，不用你提醒它重新翻结论。不需要 `/exit`、`/clear`，也不用把摘要复制给新会话。

前期得到一份后面还用得上的数据或结论，负责人在获准的项目文件里留下可用的原件，以及它在什么条件下成立。比如两版对照表只有一版签发，交接就注明「下次排版用哪一版、旧版为什么不能用」，不把两张表都抄进去。Commander 把这样的入口和未完工作放在 `.steamai-vnext/CLAUDE.md` 末尾的「Commander 交接」；旧任务结项，不等于删掉后来还要用的入口。新 Commander 据此给下一位负责人可读的版本，不要求翻早期聊天，也不会把项目资料自动写进共享经验包。

如果你说「交接好，等我回来」，交接也会留下哪些事暂停；新会话只问进度时不会发新单，说「继续」后才恢复这些工作。

**如果已经直接关了**：也能运行 `steamai`，但这是从已保存的项目状态恢复，不会自动带上旧聊天。交接段缺失或过时，就核对成员任务和实际文件，不能确认的事不猜、不重做。若确实需要只在旧聊天里的决定，且原生历史还在，可用 `steamai -r` 选回那段对话，再说「交接到新会话」。

**成员窗口关了，或电脑重启了**：如果只关了成员窗口，直接让仍在的 Commander 恢复该成员；如果电脑重启了，先在原项目根运行 `steamai -c` 接回 Commander。确认原成员已退出且还有未完任务后，Commander 从该成员的专属目录和原 Claude 配置域续最近的对话，不重新发送首次任务——新版里这样的普通重开默认就是恢复，不会再被当成首次启动。仍在线的成员不开第二份。历史没保存或不能确认是哪一段时，会说明缺口，不会因为打不开就自动另开新对话；从任务文件重新开工不等于找回聊天，也不自动重做关机前结果不明的操作。若这个成员目录里最近混进一段误开的新聊天，恢复时不会拿「接最近一次」硬猜；要接更早那段，就到该成员目录用 Claude 原生历史选择（`--resume`）自己选。还在旧框架上的固定项目想按这套流程处理首次创建或明确换新，可在该项目根运行 `steamai -c`，提示框架更新时选 `Y`，项目内指引随之更新到新版。

**成员看起来都在忙，其实有人在等**：有人交卷、开工条件有变化，或你问起全局进度时，Commander 也会从已有回报看其他未完的工作。一人报「准备好了，等你开工」，另一人已经做出东西，这两种情况不会按「两人都在做」汇报：确认自己漏了开工通知就补给前者，不催后者。已发但不知道送没送到，不再发一遍；确实只有一件能做，就说明其余在等什么。成员停在权限确认框或提问上时，Commander 能从 `claude agents --json` 的 `status: waiting` 看出来，会提醒你去那个标签处理，而不是把它算成没进度；所用版本不给出这一项时，它就定向问成员一次。

**同一个错误反复出现怎么办？** 新项目主档的「项目速查」只放全员可见的任务路由、易错事实和已证伪项。成员提出根因或修法、Commander 准备派修前，要对照相关原件；没核实就说明是谁的说法，不拿猜测加限制。旧项目确认更新后保留自定义内容，由 Commander 按需补入口。若需要在发信前再挡一次漏引出处，可以说「给本项目指定的成员启用事实核验，先给我看设置」。[启用与停用方法](common/policies/context-budget.md#可选成员核验)；默认不安装，不改项目根说明或任何人的 Claude 设置。

**一位成员报「大家都得等」**：先看别的工作是不是真用到那份缺料。如果只有发版缺许可，本地说明仍能写，就派人写说明，不让你裁决。普通进度按已有回报说。你给足了事实，只要一句能用的话，它就直接答，不因旁边列着附件而逐个打开。有疑点才查能分清它的材料。你明确要求比对两份原件，就两份都看；该验收、该交文件也不省。成员说「已交」不是收件人已验；主会话在自己的目录没找到，也不是对方没收到。

**成员没回消息**：成品已经合格，Commander 就接着集成；原成员已空闲、还有能安全继续的工作、也没说明遇到阻碍，就由 Commander 提醒原成员，不用你先去标签查报错。同一轮通知来两遍不发两遍。如果成员随后确实做出了新进展、又停在下一段，Commander 可以再提醒，不限整个任务的次数。只回「收到」而工作没推进，就不连着催。成员仍在重试或退避时不打断它。比如工具正在送审，另一名成员仍可按已定规格编写独立的使用示例，不必等审完再开工。需要登录或授权就停在受影响的那一步；你要求全队暂停就全队停。没有可靠通知或不知道消息是否送达，就说明哪些事还不知道，不承诺后台一定能发现故障。

**关掉哪个会话，就清理哪个会话的工具。** 新版用 Windows 进程组为 Commander 和每名正式成员分开收尾。在 Windows 10 上实际验证过：真实 Claude Code 用 Git Bash 的 `tail` 等候日志时，结束该 Claude，`tail` 也退出；另用两个临时项目、真实 Windows 伪终端和后台 CLI 替身验证：直接关闭第一个 Commander 的终端，无需 `/exit` 就能在原目录立即重开，独立成员和第二个项目仍在运行。会话里启动的常驻进程（保活、监听等）同样随会话结束：换班或关窗后它不会自己回来，需要的话让负责人把重挂命令写进任务文件的「断点」段。

STeamAI 不会关闭你原本开着的外部应用，也不接管由系统服务或其它宿主另行启动的程序。如果你关的是装着多个标签的整扇终端窗口，其中的标签仍会一起关闭。此修复只对新版入口启动的会话生效；旧工具若仍占锁，不要删项目文件或批量结束同名进程。

Fresh 来源是 setup 绑定的 canonical checkout 当前 working-tree bytes；stage-0 index 定义 current tracked path/mode，HEAD 只是历史 anchor。因此已经审查、用户确认并应用但尚未 commit 的本机经验，也能供后续新 case 使用。preview 绑定 case facts、source records、目标 pre-state 和全部 writes；只有 `CONFIRM STEAMAI FRESH <identity>` 才能 Apply。

Apply 在同卷 sibling staging 中生成并验证完整 state tree，先 no-replace 发布并重验 project-local skill，最后发布包含 marker 的 `.steamai-vnext/`。case 建立后固定读取自己的主 pack、可选辅助 pack + 完整 `common/**` snapshot，不随 mutable canonical checkout 漂移。

普通项目只运行 `claude` 时，不会加载或携带 STeamAI；另行明确启用的 user-scope MCP 属于 Claude Code 用户配置，会在同一配置域的其它项目可见。

### 终端、模型和桌面操作

- **终端**：成员优先开在主会话所在 WezTerm 窗口的新标签页，不另起一堆 console；不在 WezTerm 内但已安装它时开新 WezTerm 窗口，未安装才保留原生 console。启动失败如实报告，不向已有标签发输入、不重复启动。标签仍是独立、可输入和纠偏的正式成员。
- **模型**：在项目根运行 `steamai models` 查看 `.steamai-vnext/models.md`。Commander 和每位正式成员各有一行，只有「启动模型」「启动强度」用于下次启动。例如：

  | 成员名 | 启动模型 | 启动强度 | 推荐模型 / 强度 | 简要原因 |
  |---|---|---|---|---|
  | Commander | sonnet | default | sonnet / default | 统筹这一轮文档交付 |
  | reviewer | sonnet | medium | opus / high | 需独立核对两份相互矛盾的结论 |

  例中的 `reviewer` 即使收到更高的推荐，下次仍请求 `sonnet`、`medium`。你可以手改表，也可说「把本项目 reviewer 的启动模型改为 opus，强度改为 high」；若只说「重看推荐」，Commander 只改推荐和理由，不能替你升降档。第一次建项时还没有表，Commander 暂用 `sonnet/default` 帮你组队；它按任务列出每人的启动值、推荐和理由，你已指定的优先，随整个 Fresh 预览一次确认，不逐人提问。后来新增成员只补新人的一行。

  模型选 `haiku`、`sonnet` 或 `opus`；强度选 `default`、`low`、`medium`、`high`、`xhigh` 或 `max`。`default` 表示不传 `--effort`；其他值是否可用取决于 CLI、模型和环境/网关。这里写的是请求，不保证网关实际响应模型，也不是计费硬上限。已有会话不强切：你在会话里临时改模型或强度，STeamAI 不会改回，也不会写回项目表。下次打开、续聊或换班才重新读表，不为换档多开一个写者。

  **旧项目怎么继续？** 如果提示缺表，在项目根运行 `steamai models --init`。它只在缺表时为 Commander 和每名登记成员建立 `sonnet/default`，不覆盖已有表；这是建表，不是迁移。旧机器模型文件不会被读取、改写或删除。若固定的旧 skill 开成员时仍传已停用的参数，新版会拒绝；可在项目根运行 `steamai -c`，看过本机框架更新预览后按需选 `Y`。查看或更新框架都不代你建表，也不改表中选值；不影响其他项目或普通 Claude 会话。
- **子 agent**：Commander、执行成员和 Reviewer 都可以把本职内的繁琐整理、大文件筛选、短链路核对交给子 agent，先让它筛，再按证据位置核验，不必把整份材料读进主会话。每位负责人每批最多 3 个且不嵌套，简单问题直接做。旧项目确认框架更新后仍保留成员任务文件；即使里面留有旧的较宽上限，也按更新后的项目规则或你更严的限制执行。短期子 agent 不逐个入表，默认继承发起席位的模型和推理强度，不用再选一遍。只有你明确要求不同模型时才单独指定对应的 Claude 别名。这次让一个席位用 `opus`，不会把所有项目默认改为 Opus。自带固定模型或强度的第三方 agent、以及环境覆盖，不保证跟随。
- **桌面 MCP**：跨 pack 的基础入口在 [`common/tooling/windows-desktop-mcp.md`](common/tooling/windows-desktop-mcp.md)。固定 Windows-MCP 0.8.9，关闭遥测，只暴露截图、键鼠等 9 项必要工具；通过 Claude Code 原生 user scope 一次接入，而非为每个软件造脚本。首次下载/注册与前台测试分别需要具体批准；仅复制入口不代表已安装或可控。它不能保证操作所有游戏、提权窗口或 UAC 界面，也不取代大漠、Airtest、Playwright。

WezTerm 新标签继承 server 的环境，启动器会保留 Claude 配置域并清理嵌套会话标记，但不传递全部临时 shell 环境或把 token 放入命令行。启动别名仍由 Claude Code 按用户的 `ANTHROPIC_DEFAULT_*_MODEL` 等配置解析；STeamAI 不重映射这些变量，不写用户模型配置。会话级角色提示需要新版 `steamai.exe`：Commander（含 `-c` / `-r` 续聊）和成员启动时，都会收到各自的项目说明位置。聊天压缩后，Commander 回项目说明核对分工，成员回自己的正式任务和共享章程。已打开的进程不会热换提示；在原项目根目录用 `steamai -c` 继续原对话，无参才是开新对话。启动时的 `Y` 只更新项目内的框架文件，不替换本机程序。已打开的 Claude Code 会话不保证热发现新 MCP；需要时先正常退出，再从原目录 resume 同一会话，不在旧会话仍运行时另开同目录 writer。

本机已通过 WezTerm 同窗新标签的真实两轮交互，以及 Windows-MCP 对自建窗口的裁剪截图、一次点击和短文本键入；测试窗口均正常关闭。这些历史验收对应当时的固定 `opus`/`sonnet` 参数路径；旧两档映射也只做过后台检查，不据此宣称项目模型表已通过真实网关或前台验收。环境、首次失败原因及未验范围见[终端与桌面验收记录](docs/windows-desktop-results.md)，不代表任意游戏或所有 DPI 配置已通过。

### 游戏自动化怎么选工具

大漠与 Airtest 都保留，按任务选择，不是二选一淘汰：Airtest 适合沿用 Python 图像自动化与现有参考工程；明确选择大漠或已有大漠字库/脚本时，先评估复用，不要求重做成 Airtest。普通任务不默认两套工具同时操作同一窗口。

在独立项目的 Commander 对话中，可以直接说：

> 这个项目使用大漠＋C++/MFC，不再依赖按键精灵。从内置基础工程开始，先核对我的大漠版本和编译环境，再开发具体功能；不自动升级大漠或运行旧脚本。Airtest 继续保留。

大漠入口见 `packs/game-automation/tooling/integrations/dm.md`：

- **离线查接口**：`upstream/dm-7.2520/README.md` 收录 42 个常用接口和线程/字库限制，不需要安装 `dm-api`。
- **换新版文档**：`tooling/dm-docs-update.md` 提供可运行的 CHM 比较/导入命令；新旧版本分开存，变更页需检查，不会自动替换 DLL 或旧项目资料。
- **脱离按键精灵**：`tooling/examples/dm-cpp-mfc/README.md` 提供实际 C++/MFC 源码、CMake、开始/暂停/停止、日志、SDK 版本探针、注册码许可（密码框、private stdin）与自建目标测试，交付 `dm_console` / `dm_worker` / `dm_demo_target` 三个 Win32 EXE。真实链路（MFC 开始按钮 → `Ver` → `Reg` → 绑定 → 取色 → 点击/按键 → 解绑 → 目标关闭）已在非活动桌面的自建目标上实测通过，界面/执行进程正常退出，用户输入桌面不切换；准确边界见工程 README。具体游戏业务不在基础工程内，也不迁移既有游戏。

如果要迁移的是一个已有脚本，先给 Commander 一个能看出对错的小动作，而不只说「绑定成功就行」。例如：「保留打开背包再切到材料页的效果，等待方式可以改。先在自建窗口里对照；即使点击返回成功，页签没变也算失败。修后用同一动作再试。不要操作真实游戏。」不需要让模型参与每次点击。

排错工作台在游戏包的 `tooling/examples/windows-flow/`。有两次观察时，在该目录运行 `python -B workbench.py compare <参照.json> <候选.json>`，可以只读比较，不启动窗口。要生成观察，`run` 用无窗口合成目标，`observe` 对**自己启动的测试窗口**执行场景（会按场景发送输入，不是只读采集）；它要求核对已知构建的 EXE SHA-256，不接收真实游戏窗口。请把观察和报告输出到项目工作区，不要写进固定的 pack 快照。

以上相对路径均位于 `packs/game-automation/`。新 Fresh 会带上资料和源码，已有 case 不自动补装。接入不捆绑 DLL、不自动注册/安装；真实脚本、字库、凭据和绝对 case 路径不进入源码仓库。

## 研究方法与主辅 pack

当前源码路线同时深化两类方法：Binary RE 的低样本 final-effect/证据复核，以及 Web/API 的单一请求假设、有界验证、差异归因与修复证据。重要研究分岔点先选能改变判断的检查；反证出现后停止、收窄或改派，最终按用户问题说明已证明、被否定与未知。它们不新建成员记忆或调度系统。该方法与主辅包路线已完成四组、32 轮真实静态对照并独立复查，质量评分全部平局；方法已落地，但不能据此宣称研究更准或稳定更快。

Fresh 默认选一个主 pack，确需另一套独立维护的方法时，可在同次 preview 加入最多一个不同的辅助 pack。两个包分别固定、完整 common 只复制一次；成员按任务读取指定入口，不默认把两包全部加载。辅助不扩大授权或团队，不覆盖主 case 规则，经验仍只写回主 pack。主辅不是两个 case 合并，也不自动发现其他项目。

已有单包项目不自动补装辅助包；即使用 `steamai upgrade` 主动采用新版，也只更新原来选定的包、skill 和合同。新版原生入口沿同一 snapshot parser 接受无辅助字段的单包 case；旧 executable 不承诺读取新双包 snapshot。这轮方法与主辅能力的交付证据见 `docs/research-capability-roadmap.md`，不能用已发布 `v1.0.4` 的历史验收证明这些新行为。

## 专业实操与联合研究

`steamai-research-execution-v1` 路线在上述基础上交付三项相互配合的能力：A 将专业方法落实为实际取证步骤；B 核查处理步骤之间的连接，并用尚未查看的分支检验预测；C 在同一授权 case 内对应客户端字段、API 请求/业务结果与客户端处理，形成整体复核结论。已验事实与原对照未完成结论见 `docs/research-execution-roadmap.md`，不沿用旧平局对照证明新能力。该轮研究效果与 Reviewer 判别能力的验证结果见 `docs/research-validity-roadmap.md`；验证结果不自动授予 learning 晋级资格，也不证明当前自主协作优化的收益。

Binary 路径提供一个显式 IDAPython 定点导出工具，读取已打开的授权 Windows x64 稳定数据库副本，只写指定 case artifact；需要用户已有可用 IDA/IDAPython，不自动安装、不执行目标或修改 analysis DB，也不默认要求反编译器。Web 路径直接使用本机原生 curl，仍是具体确认后的单次 loopback GET，不新增 HTTP 执行器、POST、批量或 retry。Fresh 固定这些文件不会自动运行工具；脚本不进入 learningTargets。

跨步骤和联合方法只在相应问题上按需读取。综合 finding 直接引用全部支撑连接的 evidence，并整体审查；两个局部 accepted 不能自动合成联合 accepted。已有 case 不更新固定内容，真实 IDA/HTTP、可见协作和研究效果分别验收。

## 团队模型

- **Commander**：理解目标与授权、按需组队、解决冲突、组织审查、集成交付和发起经验回流。分工看要交付什么，不猜工期。已有团队时，报告、实现、修复等能独立交付的工作优先交给已有负责人，上一项任务结束的成员可以重新派工。例如，Commander 检查集成结果发现缺陷，会把失败现象和验收条件派给执行成员，而不是自己或让自己的子 agent 先改一版。没有团队时，简单问题可以自己解决，不为每个动作组队。
- **正式成员**：每名成员拥有 `.steamai-vnext/members/<name>/CLAUDE.md`，身份与当前任务属于该目录，不属于 session ID。Commander 通过原生 launcher 打开用户可见、可输入的普通 Claude Code 会话（WezTerm 同窗新标签优先），并以成员名设置原生 session 的可读寻址提示；发送前在同一 Claude Code 配置域中取得 `claude agents --json` 的 exact cwd→name 映射，并与 `ListAgents` 的当前可达 name 唯一相交，不能靠任一单独来源认定成员。
- **旧成员能换活，不用一开始就写「什么都做」。** 建人时写能跨阶段的专长，如「资料核对与交付」；本轮才写要交什么、准读写哪些文件。上一单交清，能力和授权合适，就在原目录改派下一单。任务和权限已说清，可以先接单，等约好的输入到手再制作，不必双方互等。没有后续单的，Commander 标完成或停用，目录保留但不占名额；以后有空位还能启用。关窗口本身不腾名额。
- **Reviewer**：不是第五名执行者。可以审一份已冻结的成品，同时让执行成员做不依赖审查结果的另一份；只写获准的 `reviews/` 或 exact evaluation attestation，不代写实现或代跑测试。只有一份能做就先做一份，不为坐满五席制造工作。
- **不用每次提醒「先找现成的」**：加功能前，负责人先看已有代码、原生功能、工具或插件能否满足要求。能直接用或稍加适配，就用它交付；不合适再写。普通小改动不需要先做一份选型报告。
- 正式成员容量由各 case 的 Case 边界声明为 `执行数+审查数`：新项目有效默认 `4+1`，Fresh 时可经用户明确同意用可选 `teamLimit` 字符串指定（如 `5+2`，两侧均为非负整数，不加前导零）；旧固定项目确认框架升级前仍按原有 `3+1` 执行，pack 建议不作为额度来源。想只把本项目调到例如 5 名执行、1 名审查，对 Commander 说清并经确认后只改 Case 边界那一行；`steamai check` 会显示当前上限。每个问题一名 owner、最多一名 verifier。
- Claude Code 原生 session 是工作记忆，`ListAgents` / `SendMessage` 是协作通道，原生 logs/attach/resume/respawn 只作观察与恢复。独立 Commander/成员启动会移除继承的 nested/child 会话标记，避免被 Claude Code 当成不保存 transcript 的嵌套会话；不改用户全局配置。Windows 原生跨会话消息 live 验收使用明确支持该能力的 Claude Code 2.1.248 或更高版本，并同时验证发送结果与接收记录。STeamAI 不自建 task/session/message registry、队列或 supervisor。
- 用户在成员窗口里的直接输入优先；跨会话消息不能冒充用户纠偏、改派正式任务或扩大 case 授权。
- 同一 case 同时只允许一个 Commander；重复启动会拒绝第二个。

## 研究产物

```text
.steamai-vnext/
  CLAUDE.md
  models.md
  pack-snapshot/
  contracts/
  members/<member>/CLAUDE.md
  archive/CLAUDE-交接归档-*.md
  artifacts/index.md
  evidence/E-*.md
  findings/F-*.md
  reviews/R-*.md
  reviews/R-L-*.md
  reviews/R-LB-*.md
  learnings/candidates/L-*.md
  learnings/patches/LB-*.patch
  evaluations/specs/*.md
  evaluations/specs/<suite-spec>.json
  evaluations/runs/<run-id>/manifest.json
  evaluations/runs/<suite-manifest>.json
  evaluations/attestations/*.md
  evaluations/outcomes/*.md
```

重要 finding 可按需升级为 proof-carrying replay；accepted review 只证明 V0。V1/V2/V3/V4 分别表示 mechanical、replay-backed、calibrated comparative 与 multiple field-observed 的已证明范围，不是自动状态机。

artifact index 记录 case-relative path、SHA-256、bytes、来源和授权范围；evidence 绑定 artifact；finding 引用 evidence；append-only review round 绑定 finding/evidence exact SHA。临时思考、聊天和长工具输出留在原生 session，不持久化为控制面状态。

## 经验批次回流

在现有 Commander 窗口说“整理并回流本 case 的经验”。需要比较 canonical checkout 时，用 Claude Code 原生 `/add-dir <CANONICAL_CHECKOUT>` 为同一 session 增加目录访问；用户不需要手工编辑 pack。

流程是：

1. 从 current accepted evidence chain 提炼任意多条 immutable candidate；每条只提出 selected pack 中一个 destination，并声明 `mechanical→V1`、`analysis-method→V2` 或 `behavioral→V3` 的最低 maturity。
2. Reviewer 逐条只做 eligibility，检查证据、通用性、反例、重复/冲突、脱敏与目标资格。
3. 将同主题 eligible candidates 组成一个或多个 batch；一个 batch 可修改同一 pack 中多个现有 Markdown targets。
4. Reviewer 独立绑定完整未截断 patch、candidate/review SHA、canonical HEAD、target pre/postimage；behavioral batch 还必须绑定经 native prepare→逐 slot run→finalize 闭合所有预注册独立 control patches 的 current `go` calibration、解盲前一次读取 immutable `blind-review.json` 后形成的 exact blind decision（packet path/SHA、preferred entry/output SHA）、`pass`/`improved`/`V3` promotion、matched runtime/contract run bundle，以及该 run 对应的 exact `reveal.json` path/SHA，且被评估的是最终完整 patch，才可给出 accepted batch review。
5. 原生 helper 生成零写入 exact preview；只有 `CONFIRM STEAMAI LEARNING BATCH <identity>` 才会 Apply。如果提示「工作树前像」不同，是制作补丁时的文件和现在不同，不是缺权限。不要清掉现有修改；由 Commander 核对完整文件后重新出补丁、送审。
6. Apply 只改变 canonical working-tree targets；HEAD、index、当前 case snapshot 不变；失败只恢复本 batch targets；不自动 `git add`、commit 或 push。

未确认 candidate 留在来源 case，不扫描或汇总其它 case。verified-learning 引入前创建的项目，满足上述启动条件后仍可继续原任务。显式更新框架文件不会迁移旧记录，也不补造评测工作目录；缺少完整合同或所需目录时仍拒绝新版 learning preview/apply，不猜测旧字段。后续 field outcome 只由对应 case 用户逐份 opt-in，negative/inconclusive 也永久保留；单个 case 不足以 V4，也不建立 Hub、inbox 或经验数据库。已确认并应用的 working-tree bytes 可立即供本机后续 Fresh 使用；Git history 最终自然汇聚用户另行授权 commit/push 的通用经验。

## 更新与卸载

普通 `steamai` 不联网。显式更新到 GitHub 上的最新正式 release：

```text
steamai update
```

update 从 latest release manifest 取得 exact version/revision。请从 canonical checkout 之外的目录运行该命令；Windows 会阻止替换被当前终端占用的 source 目录。切换前要求 canonical checkout 无 staged、unstaged、untracked 或 ignored 本机内容，拒绝 release 未包含的任何本地 branch/stash commit，校验 exe SHA 与 `--version`，并验证 exact tag/revision 和 canonical identity。最终切换前再次绑定 HEAD、working tree 与本地 refs；任一漂移都停止。source 发生替换后，旧 checkout 以 sibling backup 保留并输出路径，不自动递归删除。它不自动 merge/rebase/stash/reset/restore/clean。需要保留的本地经验先做 local commit；若该 commit 尚未进入 release，则 update 会保守停止，push 仍不是本机消费经验的前提。

保守卸载：

```text
steamai uninstall
```

只删除已安装入口、setup 自己添加的 PATH 项和最小安装定位信息；默认保留 canonical Git checkout、未 push commits 和所有 case。当前 exe 先原子重命名，再由同字节的窄职责临时原生 helper 等待卸载命令退出后删除；helper 不执行其它产品职责，普通用户不依赖管理员权限或重启。Windows 锁语义会让该 helper 自身留在原安装目录，命令会显示其精确路径，进程退出后可手工删除。

v1 不支持 active case 跨电脑迁移、case import/export、云同步或 session 迁移器。新电脑只从 Release/Git 获取产品和已经 commit/push 的通用经验，用于新的 case。

## 维护与验收

- 产品入口：`cmd/steamai`、`internal/steamai/**`
- canonical/project-local skill：`.claude/skills/steamai/SKILL.md`
- case/研究模板与合同：`vnext/**`
- pack/common：`packs/<pack>/**`、`common/**`
- 文档路由：`docs/context-routing.md`
- 三线交付验收与未解决问题：`docs/professional-delivery-results.md`
- 历史路线与学习待验项：按文档路由定向读取，不作为日常使用前置
- 自动与人工验收分层：`vnext/acceptance.md`

维护验证：

```text
python -m unittest discover -s tests/pack_tooling -p "test_*.py"
go test -count=1 -p=2 -timeout=30m ./...
go vet ./...
git diff --check
```

fake process、synthetic fixture、cross-compile 或 workflow definition 都不能冒充真实 Windows setup/PATH、可见成员窗口、用户纠偏、跨会话消息、evaluator calibration/comparative result、field outcomes、learning apply 或 formal release 验收。Windows native test binary 可证明 suspended→Job→resume 的普通执行路径；原生 helper 的真实 timeout/process-tree 测试与 Commander/成员会话 Job 的无窗口进程链测试都只证明受控 Windows 父子进程清理。真实 Claude Code 会话退出后工具进程被收走、成员会话保留，须按 `vnext/acceptance.md` 的 live gate 另行验收，不等于 Claude 整体行为验收。真实模型调用的 token smoke 也不能替代 Reviewer calibration；维护/live 测试默认显式选当前配置的 Sonnet 档（`--model sonnet`）；仅极简探针或 headless 且 Sonnet 缺命令工具时降级 Haiku，不继承高档主模型；未经本次明确批准不用 Opus/顶级模型，不限定模型供应商；主会话实际消息模型须与冻结选择一致，不能把总用量中的额外模型直接视为主模型漂移。live 运行方式见 `vnext/acceptance.md`，结果按文档路由读取对应验收记录。默认测试不调用模型、不占前台；窗口/真实鼠标验收先取得用户同意的时间窗。

旧 Go control plane、mega CLI、project-local runtime、PowerShell façade、adapter host、legacy `/rekit` 与旧项目 importer 均已删除。STeamAI 不是自动逆向/漏洞挖掘或渗透引擎；危险动作仍受明确 case 授权、具体用户确认与 Claude Code 工具权限约束，`CLAUDE.md` 只提供上下文，不授予权限。
