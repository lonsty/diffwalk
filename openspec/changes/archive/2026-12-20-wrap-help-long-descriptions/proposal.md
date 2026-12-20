# Proposal

## Why

帮助页的键位说明是单行文本，在 80-100 列的窄终端里长说明（如 `tree-esc`、`diff-fold`、`outdated` 模式、`tree-quick` 备注）在右边缘被直接切掉，用户看不到前半段之外的说明内容，只能盲目依赖 `--help` 或 README。帮助页本身是可以滚动的，说明文本应完整可读。

## What Changes

- 帮助页的键位说明与备注行按当前终端宽度在键列右侧的可用宽度内按词软换行，续行与说明列左对齐；分区标题与空行不变。
- `--help` 的键位块与 README 生成的键位表保持单行完整说明（非交互输出不做终端宽度折行）。
- 帮助页搜索过滤仍按原始完整说明匹配，命中行显示完整换行后的文本。
- 帮助页尾部行数统计与滚动范围按换行后的实际显示行计算。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 帮助页键位搜索与对齐要求扩展为长说明按终端宽度软换行。

## Impact

- `internal/ui/keymap.go`：`helpKeymapLinesFor` / `helpRow` 增加宽度感知的换行渲染。
- `internal/ui/help.go`：帮助行数统计沿用换行后的行列表。
- 相关测试：帮助页对齐、搜索、窄宽度渲染测试。
