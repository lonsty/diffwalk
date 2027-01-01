# Proposal: comments overview 状态过滤与 CLI 对齐（f 键循环）、export --exclude-outdated

## 背景

comments overview 已有 `s`/`S` 循环状态过滤（all/open/resolved/outdated/unresolved），
但状态过滤与文本过滤组合后没有快捷"只保留未处理评论"的一键入口；同时
`comment export` 无 `--status` 时跳过 outdated 评论，却缺少显式"排除 outdated"的
过滤选项来导出 resolved/outdated 混合视图（`--include-resolved` 只控制 resolved）。

## 目标

- comments overview 新增 `f` 键：一步切换"只看未处理"（stateFilter=unresolved）
  与"全部"（stateFilter=all），按当前状态过滤开关；`s`/`S` 循环保持不变；
  keymap/help/README 同步。
- `comment export` 新增 `--exclude-outdated`：从导出选择中排除 outdated 评论
  （与 `--include-resolved`、`--status` 可组合；`--status outdated` 与
  `--exclude-outdated` 互斥 exit 2）；文本/JSON/JSONL/--diff 导出均生效；
  有 `--status` 时 `--exclude-outdated` 仍从已选集合排除 outdated。
- README comment CLI / overview 段落、usage、completion 更新；新增
  `internal/ui/comments_filter_key_test.go` 与
  `cmd/diffwalk/comment_export_exclude_outdated_test.go`。

## 非目标

- 不改变 `s`/`S` 循环顺序与既有过滤语义。
