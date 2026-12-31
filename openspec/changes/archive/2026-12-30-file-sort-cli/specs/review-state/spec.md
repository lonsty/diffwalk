# Spec Delta

## ADDED Requirements

### Requirement: mark list 支持 --sort 与 --reverse 文件排序

`diffwalk mark list` SHALL 接受 `--sort KEY` 与 `--reverse`：KEY 为 `path`（默认）、`size`（added+deleted 降序）、`added`、`deleted` 或 `status`（状态字母按 A < D < M < R < ? 排序（未跟踪 `?` 最后），平手按路径升序）；`--reverse` 翻转最终顺序。排序 MUST 作用于文本文件行与 `--json` 的 `files` 数组；默认输出 MUST 逐字节不变；未知 `--sort` 值 MUST 以退出码 2 失败；`--sort`/`--reverse` 与 `--stale` 或 `--scope` 组合 MUST 以退出码 2 拒绝。

#### Scenario: 按大小排序与反向
- **WHEN** 当前范围有 a.txt（+1 -1）、b.txt（+1 -0）、pkg/x_test.go（+1 -0），用户运行 `diffwalk mark list --sort size` 与 `--sort status`
- **THEN** size 排序第一个为 a.txt（2 行改动）随后 b.txt、pkg/x_test.go；status 排序按状态字母升序

#### Scenario: stale 与 scope 拒绝排序
- **WHEN** 用户运行 `diffwalk mark list --stale --sort size` 或 `diffwalk mark list --scope x --reverse`
- **THEN** 退出码 2 并写 stderr
