# Proposal: comment review 与 mark list 支持 --baseline（对比已存基线）与 review --markdown 百分比进度

## 背景

CI 或 agent 审阅时常需要“自上次审阅基线以来尚未处理的评论”；数据库已经为每个 scope 记录了 baseline commit（`MetaBase`），`--debug-diff` 也显示 base/head，但没有 CLI 暴露它。同时 `comment review --markdown` 的 marks 行只有 `N/M reviewed (P%)`，缺少 base 记录信息与 pending 摘要行，人工阅读后续状态不直观。

## 目标

- 新增只读子命令 `diffwalk review-baseline`（或给 `comment review`/`mark list` 加 `--baseline`？选前者不改现有 flag 语义）？——改为给 `comment review` 新增 `--json` 字段 `baseline`（当前 scope 已记录的 baseline commit，短哈希）并在文本输出追加 `baseline: <short> (recorded)` 或 `baseline: (none)` 行；`--markdown` 头部的 marks 行后追加 `- baseline: <short>` 行；`--jsonl` header 行同样带 `baseline`（omitempty）。
- `mark list` 的 `--json` 结果同样新增 `baseline`（omitempty）字段；文本行尾部不追加新行以保持现有输出不变？——文本输出在 JSON 之外不动，避免破坏逐字节契约；README 说明 `--json` 新增字段。
- `comment review --check` 文本输出在 `check   : pending (...)` 行后新增一行 `baseline: <short>`？（不需要重复）→ 改为 markdown 报告新增 `## Summary`？保持：markdown 报告在 header 添加 baseline 行即可。
- 文档/测试：README comment review / mark list 的 JSON 说明更新；新增 `cmd/diffwalk/baseline_meta_test.go` 覆盖：无基线时 `baseline` 省略、有基线（创建评论/标记后 store 写入 MetaBase）时输出短哈希、markdown 头部 baseline 行、mark list --json baseline、--scope 显式 scope 的 baseline 查询（MetaBase 按 scope 记录）。
- spec：`comment-cli` 新增“comment review 与 mark list 暴露审阅基线”要求；`review-state` 如有 MetaBase 要求补充。

## 非目标

- 不改 scope key 规则与基线写入逻辑。
- 不改文本行布局（仅 JSON 字段与 markdown 头部新增行）。
