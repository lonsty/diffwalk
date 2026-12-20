# Design

## Context

`cmdList` 已经加载 `comments` 与 `outdated, known := outdatedMap(spec, comments)`，随后按 path/line/创建时间排序并输出。三类型定义在 `comment.Count` / `comment.Counts`（见 `internal/comment/comment.go`）：outdated 优先，其次 resolved，其余为 open。

## Goals / Non-Goals

- 目标：`--status` 过滤，口径与三类型计数一致。
- 非目标：不改变 `show`；不新增排序选项。

## Decisions

- `parseFlags` 的 bool flags 不能带值，`--status` 需要可重复值。扩展现有 `parsedFlags` 增加 `multi map[string][]string`（`list` 级，通用支持）：遇到 `--key value` 且 key 在 multi 集合时 append。为最小改动，在 `parseFlags` 增加一个 variant `parseFlagsMulti(args, valueFlags, boolFlags, multiFlags []string)`；或简单在 value flag 遇到重复时保留最后一个，并支持逗号分隔（`--status open,outdated`）——规范允许两者。实现选择：支持重复 `--status` 与逗号分隔，`values["status"]` 改存逗号拼接？更简洁：在 `parsedFlags` 加 `multi map[string][]string`，`isMulti` 集合处理重复 key 时 append；`--status=a,b` 拆分。
- 过滤直接使用内联的 `commentStatusType(resolved, outdated)` 与 `filterSet` 判断（三类型互斥）；`known == false` 且 filters 非空时调用方报错退出 1。`parseFlagsMulti` 对多值标志记录 `__seen_<key>`，使 `--status=` / 空白值不以"未传"处理而是以退出码 2 失败。
- 过滤发生在排序前或后均可；在构建 items 后、输出前过滤。人读状态字符串与三类型保持一致。

## Risks / Trade-offs

- 显式 `--scope` 但无法推导当前范围时 `known=false`；带 `--status` 直接失败退出 1，避免静默返回错误结果。
