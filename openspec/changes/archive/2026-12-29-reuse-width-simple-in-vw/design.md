# Design

`statOf` 的输入只可能是 `statKindOf` 判定的 `statCounts` 分支，即 `f.Added > 0 || f.Deleted > 0`。原实现：

- `parts := []string{}`；`s := "+" + itoa(f.Added)`（一次分配）；`fg(th.Added, s)`（open + s + reset 拼接，一次分配）；`append`（切片扩容一次）；删除段同理，并在两段之间 append 一个 `" "`；最终 `strings.Join(parts, "")`（一次分配）。

改为：

- 直接查 `sgrFgOpen(th.Added)` / `sgrFgOpen(th.Deleted)`，用 `strings.Builder`（`Grow(40)`）按顺序写入 `open`、文本、`"\033[39m"`；颜色无法解析（`open == ""`）时仅写文本，等价于 `fg` 返回 `s`。
- `plain` 宽度仍按原逻辑累加（含中间空格）。
- 只有 `statCounts` 分支会走到 builder，其余分支保持常量式返回。

验证：`stat_of_test.go` 保留旧 `refStatOf`，覆盖 nil、各 statKind、零值、两位数大数、空颜色、mono、256 色、#rrggbb，断言 `(text, width)` 与原实现完全一致。
