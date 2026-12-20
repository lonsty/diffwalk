# Design

## Context

本轮为纯文档更新，不需要设计决策；逐条核对 README 措辞与当前代码/规格一致（`internal/ui/pagespec.go` 的 `treePage.Hint` / `repoPickerPage.Hint` / `diffPage.Hint`，`internal/ui/model.go` 的 `rebuild()` 与 `diffErr`）。

## Goals / Non-Goals

- 目标：README 准确反映当前用户可见行为。
- 非目标：不改代码与键位表生成块（`keymap:start` 之间的内容由 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 校验，保持自动生成）。

## Decisions

- 在 README 手写说明段落中补充行为描述，不触碰自动生成的键位表块。

## Risks / Trade-offs

- 无。
