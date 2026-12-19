# Proposal

## Why

同一个键位的文案目前散落在四处：`internal/ui/pagespec.go` 的页脚 hint、`internal/ui/help.go` 的 `helpLines()`、`cmd/diffwalk/main.go` 的 `usage` 常量，以及 `README.md` 的 `## Keys` 表格。四处都由手写维护，已经出现漂移：例如 `m` 键在页脚写 `outdated`，帮助页写 `outdated mode: move/click pre-attach…`，`--help` 写 `outdated mode: reattach, skip, resolve (stays) or delete outdated comments`，README 又写另一套措辞。新增或调整一个键位要改四处，且没有测试能发现漏改。

## What Changes

- 在 `internal/ui` 新增单一键位表（键位、页脚短说明、帮助长说明、所属分区），作为所有键位文案的数据源。
- `pagespec.go` 的页脚 idle / 上下文 hint 改为按 ID 从键位表取键帽与短说明。
- 帮助页 `helpLines()` 从键位表生成，保留现有分区与键位说明。
- `--help` 的键位段落由 `internal/ui` 提供生成函数，`cmd/diffwalk` 的 usage 文本不再手写键位清单；统一 `m` 键称谓为 `outdated`。
- 新增测试守卫：键位表 ID 唯一、帮助/`--help`/README 的键位称谓一致（`m` 不再出现 `reattach`）。
- 不改变任何按键的实际行为。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 新增「键位文案单一来源」要求，规定页脚键帽提示、帮助页、`--help` 与 README 的键位文案由同一张键位表派生并保持称谓一致。

## Impact

- `internal/ui/keymap.go`（新增）
- `internal/ui/pagespec.go`、`internal/ui/help.go`、`internal/ui/layout.go`
- `cmd/diffwalk/main.go`
- `README.md`（`m` 键称谓对齐）
- 测试：`internal/ui/keymap_single_source_test.go`（新增），既有 hint/help 断言保持不变。
