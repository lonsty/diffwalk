# Design

## Context

`internal/ui/diff.go` 的 `deltaArgs(width, themeName)` 固定传 `--paging=never --no-gitconfig --width ... --file-style=omit --hunk-header-style=raw --file-decoration-style=omit --hunk-header-decoration-style=omit --line-numbers --line-fill-method=ansi`，并按主题传 `--dark`/`--light`、宽度 ≥150 加 `--side-by-side`。未传 `--tabs`，delta 默认 `--tabs 8`，导致 Go 等 tab 缩进源码渲染为 8 空格一级缩进。`internal/ui/hover_test.go` 的 delta 参数测试覆盖了 `--no-gitconfig`、主题标志、`--side-by-side` 与 true-color 相关断言。

## Goals / Non-Goals

**Goals:**
- delta 渲染时所有制表符统一展开为 4 空格，diff 页缩进宽度稳定。
- 不改变 delta 行号格式、并排布局、主题标志与评论锚点解析。

**Non-Goals:**
- 不按语言/仓库自动探测缩进宽度（delta 只接受单一 `--tabs` 值）。
- 不改写 raw diff 中的 tab 为空格（由 delta 处理即可）。
- 不引入环境变量配置（固定 4；如以后需要可再扩展）。

## Decisions

- 在 `deltaArgs` 的固定参数列表中加入 `"--tabs", "4"`。该参数在所有宽度、主题、并排/统一布局路径下都生效。
- 备选 `--tabs 0`（原始 tab 透传）：终端 tab stop 通常也是 8，且 delta 的宽度计算假设 tab 占 1 列，会破坏并排对齐与评论行的宽度裁剪；不采用。
- 备选 `--tabs 2`：不符合多数 Go 项目与用户预期；不采用。

## Risks / Trade-offs

- 依赖 tab 缩进 8 空格视觉的项目缩进会变窄 → 这是本次预期改动（4 空格是通用观感）；delta 仍按 4 空格正确计算行宽，不会导致溢出或错位。
- `--tabs` 只影响 delta 输出文本，行号前缀 `⋮`/`│` 与 `parseDiffMeta` 依赖的分隔位置不变（行号列在 tab 之前）。

## Migration Plan

无持久化迁移；实现后重启/重渲染即可看到新缩进。
