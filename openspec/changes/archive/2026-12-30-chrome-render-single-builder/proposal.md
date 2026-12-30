# Proposal: 页眉/标题/页脚提示拼接单 Builder 且页脚键帽描边不重复构造

## Why

`BenchmarkTreeView` 每帧约 160 次分配，其中头部与页脚 chrome 占相当比例：`renderHeaderWithTitle` 调用 `headerChips()`（`fg`/`bold`/`underline` 多层字符串拼接，每次 10+ 临时串）、`pageTitle`/`fitPageTitle` 逐段 `+=` 拼接、`keyHint` 每次 `bold(fg(Body,keys))+" "+fg(Dim,desc)` 三四个临时串（树页 8 个提示每帧一次）。这些字符串长度固定、内容由主题缓存前缀决定，可改为单个预分配 `strings.Builder` 写入，同时保持输出逐字节一致。

## What Changes

- `keyHint`/`modeBadge`：改为在单个 builder 中依次写入键帽（`\033[1m` + fg 前缀 + keys + `\033[39m` + `\033[22m`）、空格、描述（fg 前缀 + desc + `\033[39m`）与模式徽章；`hintGroup` 保持原 `strings.Join` 不变；输出与旧实现逐字节一致。
- `pageTitle`/`fitPageTitle`/`segsTitle`：标题段与分隔符写入单个 builder，避免多次 `+=` 分配；保留段裁剪语义（预算、固定段截断、徽章保留）不变。
- `chipSpanParts`/`headerChips`（通过新 helper `writeFg`/`writeChipInsideStyled`/`writeChipSuffix`）：在单个 builder 中写入 keycap、‹›、下划线、身份、视图/工作树后缀；`chipRenderedSpans` 缩名逻辑不变，输出字节不变；移除不再被生产代码调用的 `chipInsideStyled`/`chipSuffix`/`chipKeycap`。
- 新增对照测试：以旧拼接实现为参考逐字节比较 `keyHint`、`pageTitle`、`fitPageTitle`、`headerChips`（多宽度/主题/图标/悬浮/编辑状态）；新增 `BenchmarkRenderHeader`（或复用 `BenchmarkTreeView`）验证分配下降且输出不变。

## Assumptions

- 所有改动只优化字符串构造，不改变渲染结果与布局；以现有 `header_layout_test.go`、`hover_test.go`、`picker_focus_mouse_test.go`、`footer_layout_test.go` 与新参考测试验证。
- 主题前缀通过 `sgrFgOpen` 缓存读取，空颜色（mono/NO_COLOR）路径保持原样（不写开始/重置序列）。
