# Proposal: 新增 diffwalk comment review --markdown 审阅报告（可交给外部审阅者）

## Why

`diffwalk comment review`（第 204 轮）提供了文本/JSON 联合视图，`comment export` 提供了给 Claude 的 Markdown 评论清单，但没有一份**面向人类审阅者/PR 描述的复核报告**：一次查看"这个范围改了什么、哪些还没读、哪些评论未解决"，并能作为文件保存/贴到 MR。成熟工具（如 `gh pr view`、IDE 的 review summary、`git diff --stat` + checklist）都有这样的 summary。

## What Changes

- 新增 `diffwalk comment review --markdown`（与 `--json` 互斥，退出 2）：
  - 输出一份稳定的 Markdown 报告，内容顺序：
    1. 标题 `# Review: <repo> <scope> (<mr|range>)`
    2. 范围信息列表：`- base: \`<label>\``、`- head: \`<label>\``、`- compare: <mode>`、`- marks: R/O reviewed (P%)`、`- comments: T (open O, resolved R, outdated X)`
    3. `## Files`：每个变更文件一行 `- [x] \`path\` (+A -D) — 2 open, 1 resolved`（已读 `[x]`，未读 `[ ]`；无评论时省略 `—` 部分；低关注文件附加 ` (low)`；status 为 A/M/D/R 时附加在路径后）。
    4. `## Comments`：可选（仅当过滤后有评论）：每条评论按 `### path:line` 标题 + 状态/作者 + 根消息体（多行正文缩进为引用块）；带 reply 的缩进列表。
  - 遵循 `review` 的过滤参数（只影响评论区块与 comments 计数；文件清单始终全部变更文件）；`--markdown` 与 `--json` 互斥。
  - 纯只读（同 review 的只读约束）。
  - `--out FILE`：与 `comment export --out` 相同的原子写入（自动建父目录、临时文件+rename），stdout 打确认行 `exported review to <path>`；否则写 stdout。
- README：`## Comment CLI` 增加 `review --markdown` 说明与用法行；`commentUsage` 增加 `--markdown`/`--out`。
- 测试：`comment_review_test.go` 增 `--markdown` 文本结构/互斥/`--out`/只读/过滤用例。

## Assumptions

- Markdown 输出不依赖 TUI 的主题/颜色（纯文本）；不修改 `comment.Format`（保持给 Claude 的 export 格式不变）。
- `--out` 仅对 `--markdown` 生效，其他模式（文本/JSON）不实现 `--out`（保持现有输出直接写 stdout 不变）。若实现成本低也允许 `--out` 对文本/JSON 生效？—— 不：保持简单，`--out` 仅 `--markdown` 允许，否则退出 2。
