# Pack authoring guide

## 读取指南

本文件用于新增或维护 `packs/<pack>`。普通 case 先读 selected pack snapshot 中的 `references/<pack>/README.md`；只有需要改变 pack 结构、团队建议、工具边界或 learning 目标时才读本文件。manifest 是声明式索引，不是 runtime schema。

## 原则

- 一个 pack 只保存可跨 case 复用、已脱敏的领域方法与边界。
- 不保存真实样本、trace/dump/capture、payload、flag、凭据、客户信息、绝对 case 路径或 case 进度。
- pack 只能建议职责；durable member 由 Commander 按需创建，active team 容量以各 case `CLAUDE.md` Case 边界声明的正式成员上限（执行+审查）为准（新项目有效默认 `4+1`），pack 不作为额度来源。
- heavy action 不由 manifest 自动授权。必须同时落在明确 case scope、获得针对具体动作的用户确认，并通过 Claude Code 工具权限；范围、预算或副作用漂移时停止。
- learning 只从 current accepted finding/review chain 提炼；Reviewer 先判断 candidate eligibility，再绑定最终 exact patch identity，用户只确认完整 exact tuple。candidate exact SHA 在创建后由 review/confirmation 外部记录，不写入 candidate 自身。
- selected pack 与完整 `common/**` 以同一 HEAD revision 为 provenance anchor，从 current stage-0 tracked working-tree bytes 物化到 case-local 只读 snapshot；payload digest 覆盖排序后的 path、Git mode/blob、bytes 与 SHA-256，case 日常不读取 mutable source clone。

## 最小结构

```text
packs/<pack>/
  manifest.yml
  CLAUDE.local.snippet.md
  references/<pack>/
    README.md
    agent-team.md
    workflow-template.md
    toolchain-router.md
    task-handoff.template.md
  policies/
    README.md
  tooling/
    README.md
    catalog.yml
    recipes/*.md
```

上面是有专业工具或独立流程模板时的常用布局。纯方法包（如 `general-delivery`）只保留实际使用的 router、references 和 manifest，允许 `templates: []`、`tooling: []`；不为凑目录复制 common 的成品验证规则。

`README.md` 是按需路由入口，不是长必读清单。`agent-team.md` 只描述领域职责、owner/verifier/Reviewer 分工和产出；`workflow-template.md` 描述研究阶段与停止条件；`toolchain-router.md` 描述工具选择、风险与证据要求；tooling recipe 不执行动作，只给出可审查步骤。

## 定点工具脚本

`binary-re/tooling/scripts/export_function_evidence.py` 是显式批准的窄工具：仅在已打开的授权 IDA 数据库副本中读取指定函数/调用点，按范围、条目和输出预算生成 exact case artifact；不执行目标、不写 analysis DB、不自动安装宿主。操作 recipe 只引用这一份生产实现，测试直接调用它，不复制 exporter。

脚本随同主辅 pack 的其余 tracked regular files 固定进 Fresh snapshot，但不会因初始化或读取 catalog 而运行。`tooling` 的 string list 显式列出脚本及对应输出 schema；JSON schema 是数据合同，不是执行许可。`vnext/**` 仍只保存 Markdown，禁止旧 runtime/adapter host 和 `packs/binary-re/scripts/` 旧入口。

该许可不推广成所有 pack 均可任意加入脚本。新增工具必须证明真实操作需要，限定输入输出和副作用，给出实际工具验收；不复制 case 私有脚本，不加通用调度器或自动发现。IDAPython/fake API unit tests 只证明机械边界，不代表 IDA live。脚本和 schema 不进入 learningTargets；经验仍只回主 pack 现有 Markdown。

## Manifest

`packs/_template/manifest.yml` 是 schema v2 的唯一 shape source。新增 pack 直接复制它，不在本指南维护第二份完整 YAML 样例，也不在 `policies/` 下建立平行 manifest。

要求：

- `references`、`templates`、`policies`、`tooling` 都是 YAML string list；不允许 map/registry 方言。
- 所有路径相对、存在且位于 pack root；`policies` 可显式引用 `../../common/policies/*.md`，其它字段不能逃逸 pack root。
- `entrypoints` 指向可读的按需入口。
- `teamHints` 使用 `suggestedMembers`、`reviewer`、`ownerPerQuestion`、`verifierPerQuestion` 和 `durableTeamLimit: case-local`，它是建议而非 task/owner database，也不作为团队容量来源。
- `heavyActions` 必须有唯一 `id`、具体标题、风险、授权条件、`requiredToolPermission: true` 和非空停止条件；它不创建 gate、receipt、lease 或 durable autonomy 状态。
- `learningTargets` 只展开到 selected pack 内已有、tracked、regular、非 symlink 的 Markdown；不允许 YAML/JSON、目标外路径或新文件。
- 唯一允许的脱敏字段是非空 `denyPatterns`；不得再引入 `learningDenyPatterns` 方言。
- 顶层 pack manifest 是 policy/common closure 的唯一声明；不建立 `policies/manifest.yml` 平行 registry。
- `_template` 只用于 authoring，不能作为真实 case 的 selected pack。

## 实施步骤

1. 判断该能力是否确实需要独立领域 pack；单个方法优先更新现有 reference 或 tooling recipe。
2. 从 `packs/_template/` 复制最小结构并替换名称、路径和领域边界。
3. 先写 router、workflow、team 与 tooling 入口，再补最少必要 recipe。
4. 为每个 heavy action 写明 exact scope、具体用户确认、工具权限和停止条件。
5. 检查所有示例只有 synthetic placeholder，不含真实 case 数据。
6. 运行 focused repository contract、完整 Go suite、`go vet ./...` 与 `git diff --check`。
7. 经验回流遵循 `vnext/learning-feedback.md`；不直接从 case 整文覆盖 pack，不自动 commit/push。

## 验证

```text
python -m unittest discover -s tests/pack_tooling -p "test_*.py"
go test -count=1 -run 'TestPackManifestV2Semantics|TestPackAndCommonSourcesDoNotExposeLegacyCommands' ./internal/steamai/vnextcontract
go test -count=1 -p=2 -timeout=30m ./...
go vet ./...
git diff --check
```

还应人工确认：

- manifest 声明路径完整且没有旧 runtime、lane、ledger 或命令入口；
- pack/common snapshot 来自同一 revision；
- team 文档没有让成员自行创建 durable member 或改变 case 授权；
- Reviewer 不修改原 evidence/finding；
- heavy action 不能由模板、消息或 `CLAUDE.md` 自动授权；
- 每条 learning candidate 已脱敏并保持单 destination；thematic batch 可含多个 candidate/target，完整 patch 与每个 target pre/postimage 均可复核。
