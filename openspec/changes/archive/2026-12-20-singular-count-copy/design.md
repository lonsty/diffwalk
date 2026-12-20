# Design

## Context

`pagespec.go` 的 tree/repo/claude 标题直接用 `fmt.Sprintf("%d files ...")` 等；`comment_export.go` 与 `claude_sessions.go` 的提示用 `exported %d comments`、`sent %d comments to %s`。已有 `comment.FormatCounts` 内做了 `comment`/`comments` 单复数。

## Goals / Non-Goals

- 目标：统一单复数文案。
- 非目标：不改变计数数字与配色；`skipSummary` 的 `N resolved` / `N outdated` 保持为名词计数形式（不是复数名词）。

## Decisions

- 新增小工具 `plural(n int, singular, plural string) string`（或 `countNoun(n, "file")`）放在 `render.go` 或 `layout.go`，返回 `"1 file"` / `"N files"`。
- 替换四个位置：tree title `%d files · %d reviewed` → `countNoun(files, "file") + " · " + fmt.Sprintf("%d reviewed", reviewed)`；repo title `countNoun(total, "repo")` 与过滤 `%d/%d repos`（分母为 total 用复数，`"1/1 repo"` 读作 1/1 repos？规范要求数量为 1 时单数，`1/1 repo` 合理：以 total 为准）；claude `countNoun(len, "session")`；导出/发送 `1 comment` / `N comments`。

## Risks / Trade-offs

- 测试断言 `1 comments` 改为 `1 comment`；`pagespec_test.go` 宽标题断言检查 `files ·` 使用约 2 个文件，不受影响。
