# Spec Delta

## ADDED Requirements

### Requirement: doctor 帮助结构化分区
`diffwalk doctor --help`（含 `diffwalk help doctor`）SHALL 使用结构化布局：标题行 `diffwalk doctor — check the runtime environment (read-only)`、`USAGE`、`OPTIONS`、`CHECKS` 与 `NOTES` 分区。`OPTIONS` SHALL 以对齐定义行列出 `--json` 与 `--jsonl`；`CHECKS` SHALL 按固定顺序列出 version、git、delta、repo、ignore、store、bookmarks、claude、env、config、history 全部 11 项及各自一行说明；`NOTES` SHALL 保留输出格式、退出码（0/1/2）、只读保证与 `--json` 形状说明。输出 MUST 按打印时的 `COLUMNS` 换行且不超宽，`diffwalk help doctor` MUST 与 `diffwalk doctor --help` 一致，doctor 检查行为与退出码 MUST 不变。

#### Scenario: doctor --help 分区
- **WHEN** 用户运行 `diffwalk doctor --help` 或 `diffwalk help doctor`
- **THEN** 输出含标题行、`USAGE`、`OPTIONS`、`CHECKS`、`NOTES`；`OPTIONS` 列出 `--json` 与 `--jsonl`，`CHECKS` 按序列出 11 个检查项，`NOTES` 不再混排选项与检查项列表

#### Scenario: 换行与一致输出
- **WHEN** 在 `COLUMNS=60`、`80` 或 `120` 下运行 `diffwalk doctor --help`
- **THEN** 所有行显示宽度不超过该宽度，分区标题与定义键列沿用既有配色，去除 ANSI 后与纯文本一致

#### Scenario: doctor 行为不变
- **WHEN** 用户运行 `diffwalk doctor`、`diffwalk doctor --json` 或 `diffwalk doctor --jsonl`
- **THEN** 输出与退出码不变
