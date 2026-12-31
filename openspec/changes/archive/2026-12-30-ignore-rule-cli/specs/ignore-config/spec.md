# Spec Delta

## ADDED Requirements

### Requirement: diffwalk ignore check 支持标准输入、--quiet 与 --jsonl

`diffwalk ignore check` SHALL 额外接受布尔标志 `--stdin`（从标准输入逐行读取路径，`--null` 时以 NUL 分隔且路径按原样保留不裁剪空白；空项忽略；换行模式去除首尾空白并跳过空行）、`--quiet`（不输出任何内容，仅以退出码 0/1/2 表示有命中/无命中/错误）、`--jsonl`（每个路径一行 JSON 对象，字段与 `--json` 数组元素一致）与 `--null`（同时作用于 `--stdin` 输入分隔与文本/`--jsonl` 输出记录终止符，用 NUL 代替换行；与 `--json` 互斥）；位置参数与 `--stdin` 可以同时给出并按“位置参数在前、标准输入在后”的顺序判定，两者都未提供 MUST 以退出码 2 失败；`--quiet` 与 `--json`/`--jsonl`/`--null`、`--json` 与 `--jsonl`/`--null` MUST 互斥并以退出码 2 失败；其余判定规则、退出码与只读约束与不带这些标志时一致。

#### Scenario: 从标准输入读取路径
- **WHEN** 用户运行 `printf 'go.sum\n\ninternal/a.go\n' | diffwalk ignore check --stdin`
- **THEN** 输出两行（空行被忽略）：go.sum 为 low-attention，internal/a.go 为 normal，退出码 0

#### Scenario: NUL 分隔与 quiet
- **WHEN** 用户运行 `printf 'go.sum\0internal/a.go\0' | diffwalk ignore check --stdin --null --quiet`
- **THEN** 无任何输出，退出码 0；仅含 internal/a.go 时退出码 1

#### Scenario: JSONL 与互斥错误
- **WHEN** 用户运行 `diffwalk ignore check --jsonl go.sum` 或 `diffwalk ignore check --quiet --json go.sum`
- **THEN** 前者输出一行含 path/lowAttention/matched/source 的 JSON 对象；后者以退出码 2 失败说明互斥

#### Scenario: 缺少路径
- **WHEN** 用户运行 `diffwalk ignore check --stdin` 且标准输入为空且无位置参数
- **THEN** 以退出码 2 失败并提示需要路径
