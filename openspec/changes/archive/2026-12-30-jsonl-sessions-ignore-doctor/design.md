# Design: 诊断命令 --jsonl

- `comment sessions --jsonl`：与 `--json` 相同的 `cliSession` 字段，按现有会话顺序逐行输出；无会话时输出为空（不打印 `no running Claude sessions`）。
- `ignore rules --jsonl`：每行编码一个 `diff.IgnoreRuleInfo`（有效规则列表 `infos` 的顺序）；`--jsonl` 与 `--json` 互斥；错误（如本地配置是目录）仍退出 1。
- `ignore path --jsonl`：一行编码 `ignorePathResult`，与 `--json` 对象逐字段一致。
- `doctor --jsonl`：每行编码一个 `doctorCheck`，顺序同固定检查顺序；外层 `ok` 不输出；退出码规则不变（0/1/2）；`--jsonl` 与 `--json` 互斥。
- completion 表/doctor 硬编码行补 `--jsonl`；usage 与 README 说明新选项。
