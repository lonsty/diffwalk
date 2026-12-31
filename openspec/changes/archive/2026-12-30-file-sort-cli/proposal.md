# Proposal: mark list / comment review 支持 --sort 与 --reverse 文件排序

## Why

TUI 的文件树可按改动量、状态等排序（`tree-sort-cycles`），但 CLI 的 `mark list` 与 `comment review` 永远按路径升序输出文件行，脚本按"最大改动优先"或"未读/状态优先"分诊时无法直接得到顺序；成熟工具（`git diff --stat` 配合 `sort`、`gh pr view --json files`、`jj diff --summary`）通常支持按大小/状态排序。给两个只读列表命令增加统一的 `--sort`（path/size/added/deleted/status）与 `--reverse`，排序语义与 TUI 的改动量优先一致（size = added+deleted 降序）。

## What Changes

- `diffwalk mark list` 与 `diffwalk comment review` 新增 `--sort KEY` 与 `--reverse`：
  - KEY：`path`（默认，路径升序）、`size`（added+deleted 降序，平手按路径）、`added`（added 降序）、`deleted`（deleted 降序）、`status`（状态字母升序 `A < D < M < R < ?`，平手按路径）；
  - `--reverse` 翻转最终顺序（包括 path 的倒序）；
  - 未知 `--sort` 值退出 2（错误信息列出可用值）；空值由既有 flag 解析拒绝；
  - 作用于文件行顺序：`mark list` 的文本与 `--json` files 数组、`comment review` 的文本文件行、`--json` files 数组、`--markdown` 的 `## Files` 清单顺序；`comments` 小节仍按 path/line 排序（评论锚点顺序不随文件排序改变）；
  - `--sort`/`--reverse` 在 `mark list --stale` 与 `--scope` 下无意义 → 退出 2 拒绝。
- README：`## Mark CLI` 与 `## Comment CLI` 的 `review` 段落更新；`markUsage`/`commentUsage` 用法行同步；completion 表补 `--sort`/`--reverse`（mark list 与 comment review）。
- 测试：`cmd/diffwalk/file_sort_test.go`：各 sort key 顺序、reverse、未知值退出 2、stale/scope 拒绝、markdown 顺序、JSON 顺序、默认顺序不变。

## Assumptions

- 默认（不带 `--sort`/`--reverse`）输出逐字节不变（path 升序）。
- `size/added/deleted` 使用 FileEntry 的增删行数（与 `+A -D` 一致）；二进制文件两者为 0。
- 排序稳定，平手一律按路径升序（`--reverse` 时整体翻转，包括平手）。
