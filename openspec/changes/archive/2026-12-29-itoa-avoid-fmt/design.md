# Design

## Context

`itoa(n int) string { return fmt.Sprint(n) }` 被 `renderRow`、`fileStatusZone`、`repo_picker`、`layout`、`comment_outdated`、`model` 等约 25 处调用。`fmt.Sprint` 对 int 经过 `fmt` 的格式化与 buffer 分配。

## Goals / Non-Goals

**Goals:** `itoa` 用 `strconv.Itoa`，结果逐值一致，减少格式化开销与分配。

**Non-Goals:** 不改其它 `fmt.Sprintf` 调用，不改任何显示文本。

## Decisions

- 直接 `func itoa(n int) string { return strconv.Itoa(n) }`。`strconv` 已在 render.go 导入。

## Risks / Trade-offs

- 无行为差异；`strconv.Itoa` 对负数/MinInt 输出与 `fmt.Sprint` 相同（校验测试覆盖）。
