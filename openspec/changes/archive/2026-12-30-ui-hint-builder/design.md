# Design

## 现状

```go
func (m model) hintFor(id string) string { return m.keyHint(hintKey(id), hintDesc(id)) }
func hintGroup(groups ...string) string { return strings.Join(groups, "  ") }
```

`pageSpec.Hint` 与 diff 状态/帮助/编辑器的提示把 `hintGroup(m.hintFor(a), m.hintFor(b), ...)` 作为表达式求值：每个 `hintFor` 分配一个 `strings.Builder`、能力增长后的字符串，`hintGroup` 再分配 `[]string` 与最终拼接串。对 tree 页默认提示（6 组），每帧约 13 个临时对象。

## 改动

在 `layout.go` 新增：

```go
type hintItem struct {
    id      string
    desc    string
    hasDesc bool // desc overrides the keymap's Short even when empty
    raw     bool // text is pre-styled text written verbatim
    text    string
}

func hint(id string) hintItem                 // keymap Short 描述
func hintWithDesc(id, desc string) hintItem   // 状态覆盖描述（空 desc 渲染裸 keycap）
func hintRawText(text string) hintItem        // 已着色文本原样写入（空串也按 raw）
func (m model) hintGroupItems(items ...hintItem) string
func writeHintPair(b *strings.Builder, bodyOpen, dimOpen, keys, desc string)
```

- `hintGroupItems` 用单个 `strings.Builder`（按项估算容量）写全部提示：项间 `"  "`；`raw` 项直接写 `text`；否则写 bold-open + `sgrFgOpen(Body)` + keys + `\033[39m` + `\033[22m`，desc 非空再写 `' '` + `sgrFgOpen(Dim)` + desc + `\033[39m`。
- 旧 `m.hintFor`/`m.hintDescFor`/`m.keyHint`/`hintGroup` 保留并作为测试的逐字节参考实现（`TestHintGroupItemsMatchesReference`、`TestPageHintsByteStable` 直接调用它们构造期望值）。
- `pagespec.go` 的全部页面与模态 `Hint` 改为 `m.hintGroupItems(hint(...), hintWithDesc(...), hintRawText(...), ...)`。
