# Proposal: comment list --sort unresolved/open/outdated 对齐 TUI 概览三态排序

## 目标

`diffwalk comment list --sort` 增加 `unresolved`、`open`、`outdated` 三个排序键，语义与 TUI comments overview 的 `o` 排序循环一致（`unresolved` 把 open 与 outdated 排在 resolved 前；`open` 把 open 排最前；`outdated` 把 outdated 排最前；同类按默认路径顺序 path → line → created → id 作为 tie-break），`--reverse` 反转最终顺序。

## 背景

TUI 概览已支持 path/status/updated/unresolved/open/outdated/replies 七种排序，CLI `list --sort` 只有 path/line/created/updated/status/replies，脚本无法按「未解决优先」「仅 open 优先」「outdated 优先」输出与 TUI 一致的顺序；`unresolved`/`open`/`outdated` 也是 `--status` 过滤值，键名一致可降低记忆成本。

## 范围

- `cliSortKeys` 增加 `unresolved`、`open`、`outdated`；`sortCommentEntriesBy` 增加对应分支（`unresolved` 只看 resolved 状态；`open`/`outdated` 需 outdated 已知，与 `status` 相同，显式 `--scope` 无法推导时退出 1）。
- completion 的 `--sort(path|line|created|updated|status|replies)` 提示更新为包含 `unresolved|open|outdated`。
- usage 与 README 的 list --sort 说明同步。

## 非目标

- 不改 TUI 概览排序与既有 `status`/`replies` 排序语义。
