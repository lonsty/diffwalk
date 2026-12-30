# Design

## 共享空格/字符串

```go
const sharedRepeatMax = 512
var sharedSpaces = strings.Repeat(" ", sharedRepeatMax)
var sharedRule = strings.Repeat("─", sharedRepeatMax)
var sharedDash = strings.Repeat("┄", sharedRepeatMax)

func spaceString(n int) string {
    if n <= 0 {
        return ""
    }
    if n <= sharedRepeatMax {
        return sharedSpaces[:n]
    }
    return strings.Repeat(" ", n)
}

func repeatRule(n int) string  // 共享 sharedRule[:n*len("─")] 或 strings.Repeat("─", n)
func repeatDash(n int) string  // 共享 sharedDash[:n*len("┄")] 或 strings.Repeat("┄", n)
```

包级变量在 `init` 前由 `strings.Repeat` 构造一次，切片是只读的（Go 字符串不可变，切片共享底层数组零分配）；n 超过池长时回退原函数。`─`/`┄` 是多字节 rune，规则线切片按字节长度 `n*len("─")` 截取（`spaceString` 单字节可直接 `[:n]`）；负数/0 返回 ""。基准：`spaceString(120)` 1.4 ns/0 allocs vs `strings.Repeat` 9.6 ns（bench sink 消费结果，编译器保留）；`BenchmarkViewDiff` 26→25 allocs、`BenchmarkTreeView` 94→93 allocs。

## 替换点

- `layout.go`：`rule()` 用 `repeatRule(m.width)`；`footerLineMode` 两处 `strings.Repeat(" ", pad/n)` 改 `spaceString`；`centerLines` 前导缩进改用 `spaceString(pad)+ln`。
- `style.go`：`fill`/`fitWidthW`/`fillClip` 的 `strings.Repeat(" ", width-w)` → `spaceString(width-w)`；`lineBuilder.padTo`/`addColoredPadded` 同。
- `picker.go`：两列空白行 `strings.Repeat(" ", leftW/rightW)` → `spaceString(leftW/rightW)`。
- `quickpick.go`：`gap := spaceString(quickGap)`（或直接常量 `"   "`）。
- `comment_editor.go` `editorCursorRow` 尾部 pad → `spaceString(pad)`。
- `comment_card.go` 的 `─`/`┄` 重复 → `repeatRule/repeatDash`。
- `keymap.go` `helpWrappedRows` 的 `strings.Repeat(" ", lead)` → `spaceString(lead)`。

## 测试

`space_string_test.go`：覆盖 `spaceString`/`repeatRule`/`repeatDash` 对 -2..1200 全部长度与 `strings.Repeat` 逐个比对；负数返回 ""；`AllocsPerRun` 断言常见宽度 0 分配；bench 对比 `spaceString(120)` 与 `strings.Repeat`（结果用 sink 保持）。
