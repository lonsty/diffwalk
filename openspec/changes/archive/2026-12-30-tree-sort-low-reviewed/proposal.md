# Proposal: 文件树排序循环新增 low / reviewed / unreviewed

## 背景

CLI 的 `mark list --sort` 与 `comment review --sort` 已支持 `low`、`reviewed`、`unreviewed` 等分诊排序键（第 233 轮），但 TUI 文件树页的 `o` 排序循环只有 `name` / `changes` / `status` 三种，无法在界面里把低关注文件、已审阅/未审阅文件排到前面。审核大量文件时最常用的正是"未审阅优先"。

## 目标

将 `internal/diff.SortOrder` 循环扩展为 `name / changes / status / low / reviewed / unreviewed`，与 CLI 的 `low`/`reviewed`/`unreviewed` 语义一致（匹配文件置前，其余按 name 升序，ties by name），目录仍排在文件前、目录同级保持 name 顺序。`o` 正向循环、`O` 反向循环（与评论概览页 `o`/`O` 一致），页脚 hint 显示 `sort: <label>`，帮助页/README 键位表与 README 说明同步，光标仍保持在同一节点，排序与现有过滤/隐藏低关注/重载保持行为一致。

## 非目标

- 不改 CLI 的 `--sort` 取值
- 不引入按 CLI `comments` 计数的树排序（树页不展示逐文件评论数排序，仅 UI 已渲染的数据）
