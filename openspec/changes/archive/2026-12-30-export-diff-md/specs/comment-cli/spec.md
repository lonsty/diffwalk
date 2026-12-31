# Spec Delta

## ADDED Requirements

### Requirement: comment export --include-patch 附带 diff hunk 上下文

`diffwalk comment export --include-patch` SHALL 在每条评论的引用行与消息之后附带其锚点所在 hunk 的 unified diff 片段（fenced ```diff 代码块）；片段取自当前派生范围的 `FileDiffOpts`（与 TUI 同源）：先在全部 hunk 中找覆盖 new 锚点的 hunk，再找覆盖 old 锚点的 hunk；都找不到时取该文件前至多 3 个 hunk，若还有更多 hunk 则追加 `... (N more hunks)` 行；文件不在当前变更列表或读取 diff 失败时跳过片段。片段 MUST 截断到 60 行，超出时追加 `... (truncated)` 行（恰好 60 行不截断）；`--json` 时每条评论对象增加 `patch` 字段（同片段文本，未开启或无片段时省略）。不带 `--include-patch` 时 Markdown 与 JSON 输出 MUST 逐字节不变；显式 `--scope` 范围无法推导 diff 时 MUST 在 stderr 警告并跳过片段；命令 MUST 只读。

#### Scenario: Markdown 附带 hunk
- **WHEN** 当前范围 a.txt 第 2 行有评论，用户运行 `diffwalk comment export --include-patch`
- **THEN** 输出在该评论消息之后含 ```diff 代码块，块内含 `@@` hunk 头与 `+TWO` 行，退出码 0

#### Scenario: JSON patch 字段
- **WHEN** 用户运行 `diffwalk comment export --json --include-patch`
- **THEN** 评论对象含非空 `patch` 字段；不带 `--include-patch` 时对象无 `patch` 字段且输出与之前一致

#### Scenario: 截断与缺失跳过
- **WHEN** 文件的 diff 超过 60 行或评论所在文件已不在变更列表
- **THEN** 超出部分截断并追加 `... (truncated)`；缺失文件的评论不输出代码块且导出仍然成功

#### Scenario: 显式 scope 无法推导
- **WHEN** 用户运行 `diffwalk comment export --scope master...feature/x --include-patch`
- **THEN** stderr 含警告且输出不含 diff 代码块，退出码 0
