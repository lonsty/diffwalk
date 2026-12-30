# Spec Delta

## ADDED Requirements

### Requirement: comment export 支持 --include-resolved 导出已解决线程

`diffwalk comment export` SHALL 接受布尔标志 `--include-resolved`：未同时给出 `--status` 时，导出集合与 Markdown 正文默认从 open 扩展为非 outdated 的全部评论（open + resolved）；给出 `--status` 时仍按原有状态分类过滤。加该标志时 Markdown 正文 MUST 包含 resolved 线程（沿用同一排序与线程渲染格式，范围头 `comments:` 计数包含它们），`--json` 的 `comments`/`ids`/`count` MUST 与该集合一致且 `text` 等于同条件 Markdown，`--out` 写入相同内容；不加该标志时输出 MUST 与旧行为逐字节一致（默认跳过 resolved，resolved 线程不出现在正文）。TUI `y` 导出保持不变。

#### Scenario: 默认与包含已解决线程
- **WHEN** 范围中有 1 条 open 与 1 条 resolved 评论，用户分别运行 `diffwalk comment export` 与 `diffwalk comment export --include-resolved`
- **THEN** 前者正文只有 open 评论、范围头与旧输出一致；后者正文同时包含 resolved 线程且范围头 `comments: 2`，退出码均为 0

#### Scenario: JSON 与 --out 一致
- **WHEN** 用户运行 `diffwalk comment export --json --include-resolved` 或 `--include-resolved --out FILE`
- **THEN** JSON 的 `comments`/`ids`/`count` 包含 open 与 resolved 评论、`text` 等于同条件 Markdown；文件内容相同

#### Scenario: 状态筛选组合
- **WHEN** 用户运行 `diffwalk comment export --status open --include-resolved`
- **THEN** 只包含 open 评论，正文无 resolved 线程

### Requirement: export --status resolved 空正文时给出 stderr 提示

`diffwalk comment export` 未加 `--include-resolved`、且用户只筛选 resolved 类（`--status resolved`）、过滤结果非空而正文渲染条目数为 0 时，SHALL 在标准错误输出一行说明（文本模式含 `resolved threads are skipped by the Markdown export (use --json or --include-resolved to see them)`；`--json` 模式含 `the Markdown text field skips resolved threads (add --include-resolved to render them)`），标准输出内容、`--out` 文件内容与退出码 0 保持不变；判断 MUST 基于实际渲染的条目数而非扫描 Markdown 文本（评论正文含 `### [` 不得抑制提示）；加了 `--include-resolved`、未选 resolved、结果为空或正文含其它状态评论时 MUST NOT 输出该说明。

#### Scenario: resolved 筛选提示
- **WHEN** 范围中有 1 条 resolved 评论，用户运行 `diffwalk comment export --status resolved`
- **THEN** 退出码 0，标准输出只有范围头且无正文段，标准错误含跳过说明

#### Scenario: 加标志后不提示
- **WHEN** 用户运行 `diffwalk comment export --status resolved --include-resolved`
- **THEN** 标准输出包含该 resolved 线程正文，标准错误无跳过说明，退出码 0
