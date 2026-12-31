# Spec Delta

## ADDED Requirements

### Requirement: comment review 支持 --sort 与 --reverse 文件排序

`diffwalk comment review` SHALL 接受 `--sort KEY` 与 `--reverse`：KEY 为 `path`（默认，路径升序）、`size`（added+deleted 降序）、`added`（added 降序）、`deleted`（deleted 降序）或 `status`（状态字母按 A < D < M < R < ? 排序（未跟踪 `?` 最后），平手按路径升序）；平手一律按路径升序，`--reverse` 翻转最终顺序。排序 MUST 作用于文本文件行、`--json` 的 `files` 数组与 `--markdown` 的 `## Files` 清单；`## Comments` 小节仍按路径与行号排序。未知 `--sort` 值 MUST 以退出码 2 失败并列出可用值；默认（不带 `--sort`/`--reverse`）输出 MUST 逐字节不变。

#### Scenario: 按改动量排序
- **WHEN** 当前范围有 a.txt（+1 -1）、b.txt（+5 -0）、pkg/x_test.go（+1 -0），用户运行 `diffwalk comment review --sort size`
- **THEN** 文件行顺序为 b.txt、a.txt、pkg/x_test.go（平手按路径），`--json` 的 `files` 顺序相同

#### Scenario: 反向与状态排序
- **WHEN** 用户运行 `diffwalk comment review --sort path --reverse` 或 `--sort status`
- **THEN** 前者路径倒序；后者按状态字母升序排序且平手按路径

#### Scenario: 未知排序值
- **WHEN** 用户运行 `diffwalk comment review --sort bogus`
- **THEN** 退出码 2，stderr 列出可用 sort 值
