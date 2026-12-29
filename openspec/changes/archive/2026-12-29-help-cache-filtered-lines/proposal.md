# Proposal

## Why

帮助覆盖层每次渲染/按键都会多次调用 `helpLines()`（`viewHelp`、`helpTotalLines`（Hint 与 Tail 各一次）、`scrollHelp`、`updateHelp`），每次都遍历全量 keymap 做 `helpMatch`（字段级 `strings.ToLower` + 包装行渲染），而查询、终端宽度与主题不变时结果完全相同；帮助搜索每敲一个字符也触发多次全量重建（含无匹配判定重复计算）。成熟 UI 对帮助/命令列表按 (query, width) 缓存过滤结果。

## What Changes

- 缓存帮助行过滤结果，键为 `(helpQuery, width, theme)`；查询变化、终端尺寸变化或帮助重新打开时失效重算。
- `helpTotalLines`、`helpNoMatch` 复用同一份缓存，避免重复构造/匹配；渲染结果与原有完全一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充帮助搜索缓存约束）

## Impact

- 代码：`internal/ui/help.go`（缓存字段/键、`helpLines`/`helpTotalLines`/`helpNoMatch` 复用）、`internal/ui/model.go`（frameState 缓存字段或独立结构）、`internal/ui/keymap.go`（如需要）。
- 测试：新增回归测试：查询/宽度不变时多次调用结果一致且无重复匹配（可观测），查询变化立即更新，无匹配提示一致。
- 不影响其他模块与 CLI。
