# Spec Delta

## ADDED Requirements

### Requirement: mark list / --stale / --scope 的 --jsonl 流式输出

`diffwalk mark list --jsonl` SHALL 每行输出一个紧凑 `markFileJSON` 对象（`path/status/added/deleted/lowAttention/reviewed`），顺序与 `--json` 的 `files` 一致（含 `--sort`/`--reverse` 与 `--reviewed`/`--unreviewed`/`--low-attention` 过滤）；无匹配时输出为空（不打印 `no files`）。`mark list --stale --jsonl` MUST 对每个失效路径输出一行 `{"path":..., "stale":true}`，`mark list --scope KEY --jsonl` MUST 对每个存储路径输出一行 `{"path":..., "stored":true}`；无路径时输出为空。`--jsonl` 与 `--json` 互斥（退出码 2；对 `--stale`/`--scope` 同样互斥）。

#### Scenario: 文件逐行输出与排序
- **WHEN** 变更含 a.txt 与 b.txt，运行 `diffwalk mark list --jsonl --sort path`
- **THEN** stdout 每行一个可解析 JSON 对象，首行 path 为 a.txt、次行 b.txt，每行含 reviewed 字段，退出 0

#### Scenario: 无匹配与互斥
- **WHEN** 运行 `diffwalk mark list --jsonl --reviewed`（尚无标记）或 `diffwalk mark list --json --jsonl`
- **THEN** 前者输出为空退出 0，后者 stderr 报互斥退出 2

#### Scenario: stale 与 scope 行
- **WHEN** 运行 `diffwalk mark list --stale --jsonl` 与 `diffwalk mark list --scope KEY --jsonl`
- **THEN** 前者每行 `{"path":..., "stale":true}`，后者每行 `{"path":..., "stored":true}`，无路径时输出为空
