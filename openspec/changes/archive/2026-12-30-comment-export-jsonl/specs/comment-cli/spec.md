# Spec Delta

## ADDED Requirements

### Requirement: comment export 支持 --jsonl 逐条输出

`diffwalk comment export` SHALL 接受 `--jsonl`：按与 `--json` 相同的过滤与选择规则，把选中的评论按导出顺序逐条输出为每行一个紧凑 JSON 对象（字段与 `--json` 的 `comments` 数组元素一致，含 `outdated`/`outdatedUnknown`，`--include-patch` 时含 patch）；无选中评论时输出 0 行并以退出码 0 结束。`--jsonl` MUST 与 `--json`、`--diff`、`--out` 互斥（退出码 2）。

#### Scenario: 逐条输出与 --json 一致

- **WHEN** 用户分别运行 `diffwalk comment export --json` 和 `diffwalk comment export --jsonl`
- **THEN** `--jsonl` 每行解析出的对象与 `--json` 的 `comments` 数组元素按顺序逐字段一致

#### Scenario: 互斥与空选择

- **WHEN** 用户运行 `diffwalk comment export --jsonl --json`、`--jsonl --diff` 或 `--jsonl --out f`
- **THEN** 以退出码 2 失败并说明互斥；无匹配评论时 `--jsonl` 无输出且退出码 0
