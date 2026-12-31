# Proposal: comment review --check 审阅完成度门禁（CI 友好退出码）

## Why

`diffwalk comment review` 已能输出文本/JSON/Markdown 复核面板，但它是"看"的工具：脚本/CI 想知道"这个范围是否已经审阅完成（全部文件已读、没有未解决评论）"仍要解析 JSON 或文本。成熟工具（`gh pr checks`、`git diff --check`、`eslint`）用退出码表达门禁：0 = 通过，非 0 = 未通过。

## What Changes

- `diffwalk comment review --check`：
  - 在正常输出（文本或 `--json`，也兼容 `--markdown`）之后按完成度决定退出码：当且仅当未读文件数为 0 **且** 未解决评论数（open + outdated，过滤后）为 0 时退出 0，否则退出 1；
  - 文本模式追加一行 `check   : ok` 或 `check   : pending (N unreviewed, M open, K outdated)`；
  - `--json` 输出增加 `"check": {"ok": bool, "unreviewed": N, "open": M, "outdated": K}`；
  - `--markdown` 模式仍输出完整报告并按同一规则给出退出码（不追加报告内容）；
  - 过滤参数只影响评论计数（open/outdated），未读文件数永远覆盖全部变更文件；`--check` 不写任何数据（沿用 review 的只读约束）。
  - `--check` 不需要值；未知值/空值仍是用法错误。
- README：`## Comment CLI` 增加 `--check` 说明与用法行；`commentUsage` 增加 `--check`。
- 测试：`comment_review_check_test.go`（通过/未通过退出码、文本 check 行、JSON check 字段、markdown 退出码、过滤交互、只读不建库、无变更范围退出 0）。

## Assumptions

- "未解决评论" = open + outdated（resolved 不算）；outdated 也是仍需处理的线程（可用 `resolve`/`delete` 清理）。
- `--check` 与 `--json`/`--markdown` 兼容，不引入新输出模式；不带 `--check` 时文本/JSON/Markdown 输出逐字节不变。
- 退出码约定：检查未通过 1；参数/用法错误 2；仓库/存储/范围解析错误 1（与现有 review 一致）。
