# Spec Delta

## ADDED Requirements

### Requirement: usage 文本按输出宽度换行
所有 CLI `--help`/usage 输出（顶层 `diffwalk --help` 与 `comment`/`ignore`/`mark`/`completion`/`doctor`/`stats`/`config` 各命令组的 usage，含错误信息中附带的 usage）SHALL 按输出宽度换行：宽度取 `COLUMNS` 环境变量（正整数），缺省 100，夹在 60–120 列。超宽的命令行摘要 MUST 在顶层 `[...]` 选项组之间断行并续以 4 个空格缩进，MUST NOT 拆开选项组（单个选项组超宽时硬断）；超宽的说明行 MUST 按词断行，定义行的续行 MUST 对齐说明起始列。任何输出行的显示宽度 MUST NOT 超过该宽度。顶层 `--help` 的键位块 MUST 使用同一宽度计算且续行对齐说明起始列，不截断任何说明文本。

#### Scenario: 顶层 --help 键位说明换行
- **WHEN** 在 `COLUMNS=80` 下运行 `diffwalk --help`
- **THEN** 输出中无显示宽度超过 80 的行，长键位说明按词折行且续行对齐说明起始列，完整说明文本保留

#### Scenario: 子命令 usage 摘要按选项组换行
- **WHEN** 在 `COLUMNS=80` 下运行 `diffwalk stats --help`
- **THEN** `diffwalk stats ...` 摘要行在 `[...]` 选项组之间断行，续行以 4 个空格缩进，`[--path PATTERN]...` 等选项组不被拆开

#### Scenario: COLUMNS 夹紧与缺省
- **WHEN** `COLUMNS` 未设置、为 40 或为 200 时生成 usage
- **THEN** 宽度分别取缺省 100、夹紧下限 60、夹紧上限 120
