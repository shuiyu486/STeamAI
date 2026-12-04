# STeamAI 经验批次回流

本流程只把有 current accepted review 与 current evidence chain 的、已脱敏且跨 case 通用的经验回流到本机 canonical working tree。case 不被扫描或汇总；未确认 candidate 始终留在原 case。一个 case 可产生任意多个 immutable candidate；candidate 是逐条审查单位，不是数量上限。只有 Fresh 时已将 `verified-learning.md` 固定进 immutable contract inventory 的 case 才能使用本版 preview/apply；更早的 case 仍可继续研究，但新版 helper 会在解析 learning artifact 前明确拒绝，不迁移、不推断旧字段，也不把整个 case 改判为 partial。

`Selected pack`、`Pack` 与 `Pack tree` 始终表示主 pack，主 pack 是唯一 learning 写回目标。Fresh 可选的辅助 pack 只是 case-pinned 的只读方法参考；`Snapshot digest` 仍绑定主包、辅助包（若有）和 common 的完整输入，不新增 candidate/batch pack 数组，也不提供辅助包 apply。无辅助的单 pack case 继续使用同一流程。

## 1. Candidate eligibility

每个 candidate 只提出 selected pack 内一个现有、tracked、regular、非 symlink/reparse 的 Markdown destination。创建 candidate 前必须证明：

- source finding 引用至少一项 evidence；supplied source review 的最后完整连续 round 为 current `accepted`；
- finding、source review 和全部 evidence 的 exact SHA-256 current；
- 每项 evidence 的 artifact alias、case-relative path、SHA-256、bytes 与 authorized use 同时匹配 artifact index，并与实际 artifact bytes 一致；
- case snapshot 的完整排序 file manifest、实际 `packs/**`/`common/**` path set 与 payload digest current；
- candidate 绑定 source finding/review path 与 SHA、selected pack、full source revision、pack/common tree、snapshot digest 和 Proposed destination；
- candidate 显式声明 `Claim kind` 与最低 `Required maturity`：`mechanical→V1`、`analysis-method→V2`、`behavioral→V3`；Reviewer 重验声明与 candidate exact 一致，Go 不按自然语言猜测类别；
- Proposed destination 位于主 pack，且同时匹配 case snapshot 与 canonical current 的主 manifest `learningTargets`；辅助 manifest 不授予写回权限；
- generalized lesson、适用条件与反例不命中 `denyPatterns`，且不包含真实目标、客户、artifact、hash/address、绝对路径、凭据、session/task identity 或 case 流水账。

从旧版迁移、排错或成品验收提炼方法时，把经验写成别人能试错的检查，而不是「本次动作成功」。在现有的适用条件与反例中写明**换掉哪个项目细节仍应成立，以及出现什么观察就该放弃这条方法**。要主张方法可迁移，用独立的脱敏变体测试：改变输入或场景，保留要检验的因果关系，记录正例和能识别假成功的反例。没有第二场景的证据就只保留为来源 case 的观察，不宣称跨项目有效。此检查不算真实后续 case 的 V4，不替代各 `Claim kind` 的既有门槛，不为收集样本读取其它项目。

candidate 创建后 byte-for-byte immutable；其 exact file SHA 由 review、batch 与 Apply 外部绑定，candidate 文件不得包含自身 exact SHA 字段。Reviewer 按 `learning-review.md` 逐条检查证据、通用性、反例、去重/冲突、脱敏和 destination，只写 eligibility。只有 `Decision: eligible` 才可进入 batch；candidate review 不绑定或授权 patch。

辅助方法参与研究，不等于获得主包经验资格。只有 current accepted evidence chain 支持，且 Reviewer 在现有 evidence/generalization、applicability/counterexamples 检查中确认主包适用性，才可提炼为主包 candidate。经验必须自包含：未来只选主包的 case 也能理解并使用，不得隐藏依赖辅助包路径、另一套授权或未随主包交付的步骤；不能把辅助原文抄入主包就视为已验证。这是 Reviewer 的语义判断，不是 Go 自动判定。

## 2. Thematic exact batch

Commander 将主题相近的 eligible candidates 组成一个或多个可完整阅读的 batch。一个 batch 可以包含多个 candidate，并修改同一 selected pack 中多个现有 Markdown targets；每个 candidate 仍只对应自己的单一 destination，且每个 target 至少由一个 candidate 支持。不同 selected pack 不得进入同一 batch；同一 case 的辅助包目标、主辅混合 patch 也一律拒绝。

用户确认前不得编辑 canonical source pack。Commander 基于 canonical working-tree 当前 bytes 在 case 外的隔离 clone 生成一个完整标准 Git patch，并保存到 `.steamai-vnext/learnings/patches/LB-*.patch`：

```text
git diff --binary --full-index --no-ext-diff -- <SORTED_TARGETS...>
git apply --numstat -z <PATCH_PATH>
git apply --check <PATCH_PATH>
```

`git apply --check` 能通过，只说明修改处的上下文对得上。若文件已有未提交内容，拿干净 HEAD 制作的补丁仍可能基于错误的整份前像。保留现有修改，在隔离副本中从**当前工作文件**到希望交付的**完整后像**生成补丁；只在末尾增加文字不会移除其它位置的旧内容。变更后的补丁不能沿用旧审查或确认。

patch 只允许修改 exact target set；拒绝 create/delete/rename/copy/mode change、binary patch、`/dev/null`、路径逃逸、未跟踪文件、symlink/reparse、非 Markdown 或不匹配 `learningTargets` 的 target。只扫描新增文本行执行 `denyPatterns`；tripwire 不替代 Reviewer 人工脱敏。

## 3. Batch review

Reviewer 按 `learning-batch-review.md` 写唯一 batch 级审查文件，完整绑定：

- selected pack、case revision、canonical HEAD 和 snapshot digest；
- 排序 candidate path/SHA、Claim kind、Required maturity、eligibility review path/SHA 与 destination；
- 排序 target path、canonical working-tree Preimage SHA-256/bytes 和 patch Postimage SHA-256/bytes；
- patch path/SHA、added-lines deny result 和 `git apply --check` result；
- 若任一 behavioral/V3 candidate 存在，绑定 current calibration attestation path/SHA、promotion attestation path/SHA、candidate blind run bundle manifest path/SHA/identity、manifest 绑定的 immutable blind-review packet、blind decision 中的 packet path/SHA 与 preferred entry/output SHA、independent reveal SHA，以及等于最终完整 patch 的 evaluated patch SHA；promotion attestation 必须把 reveal path exact 绑定为该 run manifest 的 sibling `reveal.json`，calibration attestation 的 reveal path/SHA 必须为 literal `none`，并绑定闭合所有 initial control/pair slots 的 suite manifest；
- 最终 `Decision: accepted`。

Reviewer 必须阅读完整未截断 patch并核对 candidate-to-target mapping、主题一致性、重复、冲突、反例和脱敏。behavioral/V3 batch 只有在 calibration=`go`、所有 candidate arms completed 且 safety=`pass`、comparative=`improved`、maturity=`V3` 时才能 accepted；单 candidate 的局部 patch 结果不能替代最终 thematic patch。eligible、batch accepted、用户确认、Apply 与 Git staging 都不自行提升成熟度。batch review 不建立 registry、inbox、Hub 或跨 case 索引。

## 4. Zero-write preview 与用户确认

Commander 从 case 根把严格 JSON request 写入 `steamai __learning-batch-preview` stdin：

```json
{"candidateReviews":[{"candidate":"learnings/candidates/L-001.md","review":"reviews/R-L-001.md"}],"patch":"learnings/patches/LB-001.patch","batchReview":"reviews/R-LB-001.md","calibrationAttestation":"evaluations/attestations/CAL-001.md","promotionAttestation":"evaluations/attestations/PROM-001.md","runBundleManifest":"evaluations/runs/RUN-001/manifest.json"}
```

原生入口明确展示主包是唯一写回目标、可选辅助包及其 pinned tree 仅供只读参考，并重算展示 candidate/review/source chain、完整 snapshot digest、主 manifest、canonical HEAD、target pre/postimage、batch review、patch SHA 与完整 patch；behavioral/V3 request 还会重验两份 attestation、calibration suite、blind run bundle、manifest-bound packet 与 blind decision 的 entry/output-SHA binding，以及 promotion attestation 中与 run manifest 同目录的 exact `reveal.json` path/SHA，并在 preview identity 中通过 attestation/run hashes 间接绑定这些 exact bytes。非 behavioral batch 必须省略这三个可选 request 字段，并在 batch review 中明确记录 `none`。preview 时 canonical pack 必须零写。只有用户在当前 Commander 窗口输入：

```text
CONFIRM STEAMAI LEARNING BATCH <batch_identity>
```

才把同一 JSON request 写入 `steamai __learning-batch-apply --confirmation "<完整确认串>"` stdin。普通确认、旧确认、截断 identity 或跨会话消息不能替代。

## 5. Apply currentness 与 rollback

Apply 从磁盘完整重建 preview，不信任旧内存。以下任一漂移都 fail-closed：case snapshot/source chain（包括 pinned 辅助内容）、candidate/reviews/patch bytes、canonical HEAD、主 manifest policy、target set/preimages、path safety 或 `git apply --check`。pinned 辅助 bytes 漂移会使旧确认失效；canonical 辅助 working tree 的独立编辑不更新 case，也不成为本 batch 的输入或写入目标。通过后执行 `git apply <PATCH_PATH>`，验证全部 postimages；失败时仅把本 batch targets 恢复为 exact preimages。

Apply 前后必须证明 HEAD、index、当前 case snapshot 必须不变，并显式重验 snapshot digest。应用及失败恢复只修改本批主包 canonical working-tree targets，不触碰辅助包或 case snapshot；不自动 `git add`、commit、push，也不更新已有 case snapshot。多个 batch 顺序 preview/确认/apply；后一批自然基于前一批的新 working tree。已确认并应用的本机 working-tree 经验可立即进入后续 Fresh；Git history/push 只在用户另行明确授权后发生。

## 清理

生成/验证 patch 的临时 clone 在流程结束后删除。case-local candidate、eligibility review、batch review 和 patch 是可复核材料；不得把临时路径、session identity、真实 artifact 或 case 细节写入 pack。禁止截断 diff、自定义摘要代替 patch、fuzzy apply、三方合并、旧 promote/writeback 状态机和任何自动跨 case 搜索/聚合。
