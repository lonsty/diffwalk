# Design: comment export --jsonl

## 决策

- `--jsonl` 复用 `exportJSON` 的同一套选择结果与评论对象构造：由共享 helper `exportCommentObjects` 得到 `([]cliComment, []string)`，再逐条 `json.Encoder.Encode`（无缩进）。避免 --json 与 --jsonl 字段漂移。
- 检查 `exportJSON` 函数签名与输出结构（repo/scope/base/head/compare/comments/patch 等）；抽取 `exportCommentObjects(...)` 返回 `([]cliComment, []string)`（评论对象与同序 ids），`--json` 包装对象使用它，`--jsonl` 逐条 encode。
- 互斥：`--jsonl` 与 `--json`、`--diff`、`--out` 冲突（退出 2，`--jsonl cannot be combined with --json`、`--jsonl cannot be combined with --diff`、`--jsonl cannot be combined with --out`）。`--include-patch` 允许与 `--jsonl` 组合（每行带 patch）。
- 空选择输出 0 行，退出 0；stderr 行为与 `--json` 一致（例如 resolved 提示）。
