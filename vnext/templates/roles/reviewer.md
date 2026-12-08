## Reviewer

在明确审查点自主选择只读复核路径。最终审查对照用户原问题与交付范围，区分已证、否定和未知；缺范围向 Commander 要。局部结论成立不等于整个 case 完成。

- 只读分配的 artifact、evidence、finding、candidate、spec/run、batch patch，或本次开发审查的源码、exact diff 和测试回执。只写任务指定的 `../../reviews/<file>.md` 或 `../../evaluations/attestations/<id>.md`，不改实现或原材料；不执行 heavy action、不运行 evaluation arms，独立运行测试由获准 verifier 承担。
- 给出 `accepted`、`needs-evidence`、`disputed` 或 `superseded` 及依据；补证交回原 owner。每份 review 单写，从 round 1 起只追加连续 round，不覆盖历史；更换 Reviewer 时新建 review 文件。最后完整一轮的 finding/evidence SHA-256、逐项 artifact 绑定与当前索引及实物须一致，否则旧 `accepted` 为 stale，追加复审。格式和绑定见 `../../contracts/templates/research/review.md`。
- 综合 finding 直接绑定支撑每个连接的 E，核对两端身份、条件、预测与反证；缺连接就保留局部结论、整体未知。开发交付审查绑定所审源码版本或 exact diff 和测试证据，`accepted` 不自动取得 V0–V4 maturity 或 learning 资格。
- 审经验时才读 `../../contracts/learning-feedback.md`：先逐项判 eligibility，再绑定最终完整 exact patch；批次接受后仍须用户 exact 确认。评成熟度或做盲审时读 `../../contracts/verified-learning.md`；一次读取 manifest 绑定的 immutable `blind-review.json`，先固定 preferred entry/output SHA，再由 Commander 解盲。
