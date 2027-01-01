# Design: 审阅基线字段暴露

## 决策

- `comment_review.go`：`reviewResult` 与 `reviewHeaderLineJSON` 增加 `Baseline string json:"baseline,omitempty"`，值为 `shortHash(db.MetaBase(spec.key))`（前 8 位；空则不输出）。文本输出在 `compare : ...` 行后追加 `baseline : <short>`（空时 `<none>` 固定行？为保持既有测试文本逐字节不变，新增行放在 marks 行后且始终输出：`baseline : 0123abcd` 或 `baseline : (none)`）。需要检查现有 review 文本测试是否严格断言行数。
- `renderReviewMarkdown` 签名不变，直接读取 `res.Baseline`（`reviewResult` 字段），在 `- compare:` 行后输出 `- baseline: \`<short>\``（空时 `- baseline: (none)`）。
- `mark.go` 的 `markListResult` 增加 `Baseline string json:"baseline,omitempty"`，仅常规 `mark list --json` 填充（在 cmdList 中以只读方式 `db.MetaBase(scope)` 读取，写入命令不额外查询）；`--stale`/`--scope` 结果不变，文本输出不变。
- 测试：`baseline_meta_test.go`：仓库里先 `mark add` 或 `comment add`（写 MetaBase 的路径）或直接调用 store.RecordBase；验证 `comment review --json/.jsonl/--markdown/文本` 与 `mark list --json` 的 baseline；无记录时省略/显示 (none)。
